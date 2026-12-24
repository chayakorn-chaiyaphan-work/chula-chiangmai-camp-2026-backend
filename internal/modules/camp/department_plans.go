package camp

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"github.com/jackc/pgx/v5"
	"io"
	"strings"
)

type departmentPlan struct {
	Detail  string `json:"detail,omitempty"`
	Note    string `json:"note,omitempty"`
	Welfare string `json:"welfare,omitempty"`
	Supply  string `json:"supply,omitempty"`
	Color   string `json:"color,omitempty"`
	Main    bool   `json:"main,omitempty"`
}

type planUpdate struct {
	apRow
	Old   string
	Plans map[string]departmentPlan
}

// The reviewed workbook export includes the original name for matching parallel slots.
func readPlans(src io.Reader) ([]planUpdate, error) {
	var file struct {
		Events []struct {
			Date, Start, End, Title, Old, Target, Detail, Note, Owner, Support string
			Tasks                                                              map[string]departmentPlan
		}
	}
	dec := json.NewDecoder(src)
	if dec.Decode(&file) != nil || dec.Decode(new(any)) != io.EOF || len(file.Events) != 73 {
		return nil, invalid("AP events")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Write([]string{"วันที่", "", "", "", "", "กิจกรรม", "", "", "", ""})
	for _, e := range file.Events {
		if len(e.Date) != 10 || e.Date[:8] != "2026-12-" || strings.TrimSpace(e.Old) == "" {
			return nil, invalid("AP date or title")
		}
		w.Write([]string{e.Date[8:] + " ธันวาคม 2569", e.Start, e.End, e.Target, "", e.Title, e.Detail, e.Owner, e.Support, e.Note})
	}
	w.Flush()
	rows, err := readAP(&buf)
	if err != nil {
		return nil, err
	}
	updates := make([]planUpdate, len(rows))
	seen := map[string]bool{}
	for i, r := range rows {
		e := file.Events[i]
		old := r
		old.Name = e.Old
		r.SourceKey = old.key()
		if seen[r.SourceKey] {
			return nil, invalid("duplicate AP key")
		}
		seen[r.SourceKey] = true
		plans := map[string]departmentPlan{}
		for _, code := range []string{"GROUP", "ACTIVITY", "AV", "CREATIVE", "FUNDRAISING", "RECREATION", "VENUE", "CEREMONY", "ACADEMIC", "WELFARE", "REGISTRATION"} {
			p, ok := e.Tasks[code]
			if !ok || p.Main {
				return nil, invalid("AP department " + code)
			}
			if p.Color != "" && (len(p.Color) != 6 || strings.Trim(p.Color, "0123456789ABCDEFabcdef") != "") {
				return nil, invalid("AP color")
			}
			for _, stage := range []string{p.Welfare, p.Supply} {
				if stage != "" && (code != "WELFARE" || (stage != "เตรียมงาน" && stage != "ทำงาน")) {
					return nil, invalid("AP stage")
				}
			}
			plans[code] = p
		}
		for _, code := range []string{"PR", "PRODUCTION", "NURSE"} {
			plans[code] = departmentPlan{Main: true}
		}
		updates[i] = planUpdate{r, e.Old, plans}
	}
	return updates, nil
}

// Update existing imported activities only. Keep IDs, original import keys,
// publication state, map links and manually added activities intact.
func importDepartmentPlans(r *request, src io.Reader, apply bool) (any, error) {
	return SyncDepartmentPlans(r.ctx, r.tx, src, apply)
}

// SyncDepartmentPlans runs within the caller's transaction for coordinated imports.
func SyncDepartmentPlans(ctx context.Context, tx pgx.Tx, src io.Reader, apply bool) (any, error) {
	rows, err := readPlans(src)
	if err != nil {
		return nil, err
	}
	if apply {
		if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(260025)"); err != nil {
			return nil, err
		}
	}
	payload, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	var matched, changed int
	err = tx.QueryRow(ctx, `
 WITH incoming AS (
 SELECT * FROM jsonb_to_recordset($1::jsonb) i("SourceKey" text,"Old" text,"Name" text,"Start" timestamptz,"End" timestamptz,
 "Plans" jsonb,"Departments" text[],"Notes" text,"TargetEnd" text,"Support" text,"OpenEnd" boolean)
 ), matched AS MATERIALIZED (
 SELECT a.id,i.*, (a.name,d.department_plans,d.departments,d.notes,d.target_end,d.support)
 IS DISTINCT FROM (i."Name",i."Plans",i."Departments",i."Notes",i."TargetEnd",i."Support") AS changed
 FROM incoming i JOIN schedule_details d ON d.source_key=i."SourceKey" JOIN activities a ON a.id=d.activity_id
 WHERE a.starts_at=i."Start" AND a.ends_at=i."End" AND d.open_end=i."OpenEnd" AND a.name IN (i."Old",i."Name")
 AND NOT EXISTS (SELECT FROM activities other WHERE other.starts_at=i."Start" AND other.name=i."Name" AND other.id<>a.id)
 FOR UPDATE OF a,d
 ), ready AS (
 SELECT * FROM matched WHERE changed AND $2 AND (SELECT count(*) FROM matched)=$3
 ), titles AS (
 UPDATE activities a SET name=m."Name" FROM ready m WHERE a.id=m.id AND a.name<>m."Name"
 ), details AS (
 UPDATE schedule_details d SET department_plans=m."Plans",departments=m."Departments",notes=m."Notes",target_end=m."TargetEnd",support=m."Support"
 FROM ready m WHERE d.activity_id=m.id
 )
 SELECT count(*),count(*) FILTER(WHERE changed) FROM matched`, payload, apply, len(rows)).Scan(&matched, &changed)
	if err != nil {
		return nil, err
	}
	if matched != len(rows) {
		return nil, invalid(fmt.Sprintf("AP matched %d/%d", matched, len(rows)))
	}
	preview := make([]apRow, len(rows))
	for i, row := range rows {
		preview[i] = row.apRow
	}
	return object{"total": matched, "skipped": matched - changed, "applied": apply, "rows": preview}, nil
}

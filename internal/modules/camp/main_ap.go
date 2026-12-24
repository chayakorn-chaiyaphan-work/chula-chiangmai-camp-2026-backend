package camp

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

var apDepartments = map[string]string{
	"สถานที่": "VENUE",
	"MC กลาง": "MC", "สวัสดิการ": "WELFARE", "พิธีการ": "CEREMONY", "อำนวยการ": "ORGANIZER",
	"วิชาการ": "ACADEMIC", "พี่กลุ่ม": "GROUP", "ทะเบียน": "REGISTRATION", "กิจกรรม": "ACTIVITY", "สันทนาการ": "RECREATION", "แสงเสียง": "AV",
}
var bangkokAP = time.FixedZone("ICT", 7*3600)

type apRow struct {
	Name, TargetEnd, Support, Notes, SourceKey string
	Day                                        int
	Start, End                                 time.Time
	OpenEnd                                    bool
	Departments                                []string
}

func readAP(src io.Reader) ([]apRow, error) {
	reader := csv.NewReader(src)
	reader.FieldsPerRecord = 10
	header, err := reader.Read()
	if err != nil || strings.TrimPrefix(header[0], "\ufeff") != "วันที่" || header[5] != "กิจกรรม" {
		return nil, invalid("CSV header")
	}
	var rows []apRow
	var day int
	seen := map[string]bool{}
	for n := 2; ; n++ {
		x, err := reader.Read()
		if err == io.EOF {
			break
		}
		problem := func() error { return invalid(fmt.Sprintf("Main AP row %d", n)) }
		if err != nil || n > 501 {
			return nil, problem()
		}
		for i := range x {
			x[i] = strings.TrimSpace(x[i])
		}
		if strings.Join(x, "") == "" {
			continue
		}
		if x[0] != "" && !strings.HasPrefix(x[0], "(") {
			if _, err := fmt.Sscanf(x[0], "%d", &day); err != nil || day < 25 || day > 28 || x[0] != fmt.Sprintf("%d ธันวาคม 2569", day) {
				return nil, problem()
			}
		}
		if day == 0 || x[5] == "" {
			return nil, problem()
		}
		clock := func(s string) (time.Time, error) {
			layout := "15:04"
			if strings.Count(s, ":") == 2 {
				layout += ":05"
			}
			t, e := time.Parse(layout, s)
			return time.Date(2026, 12, day, t.Hour(), t.Minute(), t.Second(), 0, bangkokAP), e
		}
		row := apRow{Name: x[5], Day: day - 25, TargetEnd: x[3], Support: x[8], Notes: strings.TrimSpace(x[6] + "\n" + x[9]), Departments: []string{}}
		row.Start, err = clock(x[1])
		if err != nil {
			return nil, problem()
		}
		row.OpenEnd = x[2] == "-" || x[2] == ""
		if row.OpenEnd {
			// Bound internal live queries at local midnight without presenting it as a promised end.
			row.End = time.Date(2026, 12, day+1, 0, 0, 0, 0, bangkokAP)
		} else {
			row.End, err = clock(x[2])
			if err != nil || !row.End.After(row.Start) {
				return nil, problem()
			}
		}
		for _, label := range x[7:9] {
			if label == "" {
				continue
			}
			if label == "ALL STAFF" {
				row.Support = label
				continue
			}
			code, ok := apDepartments[label]
			if !ok {
				return nil, problem()
			}
			row.Departments = append(row.Departments, code)
		}
		row.SourceKey = row.key()
		if seen[row.SourceKey] {
			return nil, problem()
		}
		seen[row.SourceKey] = true
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, invalid("empty CSV")
	}
	return rows, nil
}
func (a apRow) key() string { return "main26/" + a.Start.Format(time.RFC3339) + "/" + a.Name }

func importMainAP(r *request) (any, error) {
	f, err := r.FormFile("file")
	if err != nil || f.Size > 1<<20 {
		return nil, invalid("file")
	}
	stream, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	if strings.HasSuffix(strings.ToLower(f.Filename), ".json") {
		return importDepartmentPlans(r, stream, r.Query("apply") == "true")
	}
	rows, err := readAP(stream)
	if err != nil {
		return nil, err
	}
	apply := r.Query("apply") == "true"
	if apply {
		if err = r.exec("SELECT pg_advisory_xact_lock(260025)"); err != nil {
			return nil, err
		}
	}
	// Classify all rows in one round trip, including existing manually created activities.
	payload, err := json.Marshal(rows)
	if err != nil {
		return nil, err
	}
	var skipped int
	err = r.tx.QueryRow(r.ctx, `
 WITH incoming AS (
   SELECT gen_random_uuid() AS id, x.*
   FROM jsonb_to_recordset($1::jsonb) AS x("Name" text,"Start" timestamptz,"End" timestamptz,
     "Day" int,"Departments" text[],"Notes" text,"SourceKey" text,"OpenEnd" bool,"TargetEnd" text,"Support" text)
 ), fresh AS (
   SELECT * FROM incoming i WHERE NOT EXISTS (
     SELECT FROM activities a LEFT JOIN schedule_details d ON a.id=d.activity_id
     WHERE d.source_key=i."SourceKey" OR (a.starts_at=i."Start" AND a.name=i."Name"))
 ), added AS (
   INSERT INTO activities(id,name,starts_at,ends_at,created_by,status)
   SELECT id,"Name","Start","End",$2,'draft' FROM fresh WHERE $3 RETURNING id
 ), details AS (
   INSERT INTO schedule_details(activity_id,camp_day,departments,notes,source_key,open_end,target_end,support)
   SELECT id,"Day","Departments","Notes","SourceKey","OpenEnd","TargetEnd","Support"
   FROM fresh JOIN added USING(id)
 )
 SELECT (SELECT count(*) FROM incoming) - (SELECT count(*) FROM fresh)`, payload, r.UserID, apply).Scan(&skipped)
	if err != nil {
		return nil, err
	}
	return object{"total": len(rows), "skipped": skipped, "applied": apply, "rows": rows}, nil
}

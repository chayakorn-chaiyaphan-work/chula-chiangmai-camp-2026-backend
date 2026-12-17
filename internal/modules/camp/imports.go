package camp

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"
)

var codePattern = regexp.MustCompile("^[NP]([1-9][0-9]{2}|0[1-9][0-9]|00[1-9])$")
var departments = []string{"GROUP", "ACTIVITY", "ACADEMIC", "WELFARE", "REGISTRATION", "CREATIVE", "RECREATION", "FUNDRAISING", "PR", "PRODUCTION", "NURSE", "CEREMONY", "VENUE", "AV", "CHAIR", "MC", "SECRETARY", "TREASURER", "ORGANIZER"}

// Remove only transient payloads. Retain import metadata and the live roster.
func (api *API) clearExpiredPreviews(ctx context.Context) error {
	_, err := api.Pool.Exec(ctx, `WITH expired_links AS (
 DELETE FROM link_previews WHERE viewed_at<=now()-interval '15 minutes'
 ) UPDATE camp_imports SET rows='[]' WHERE committed_at IS NULL
 AND created_at<=now()-interval '1 day' AND rows<>'[]'::jsonb`)
	return err
}

func (api *API) RunPreviewCleanup(ctx context.Context, onError func(error)) {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for {
		if err := api.clearExpiredPreviews(ctx); err != nil && ctx.Err() == nil {
			onError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (r *request) newCode(staff bool, reserved []string) (string, error) {
	prefix := "N"
	if staff {
		prefix = "P"
	}
	if err := r.lock("roster:" + prefix); err != nil {
		return "", err
	}
	var code string
	err := r.tx.QueryRow(r.ctx, `SELECT candidate FROM (
 SELECT n,$1::text||lpad(n::text,3,'0') AS candidate FROM generate_series(1,999) n
) candidates WHERE NOT EXISTS(SELECT FROM camp_people WHERE code=candidate)
AND NOT EXISTS(SELECT FROM retired_roster_codes WHERE code=candidate)
AND candidate<>ALL(coalesce($2::text[],'{}')) ORDER BY n LIMIT 1`, prefix, reserved).Scan(&code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", response.Conflict("CODE_LIMIT", "all 999 codes are assigned", nil)
	}
	return code, err
}

func columns(kind string) []string {
	fields := strings.Fields("code firstName lastName nickname phone emergencyContactName emergencyContactPhone religion dietType foodAllergies medicalConditions drugAllergies groupCode")
	switch kind {
	case "groups":
		return []string{"code", "name", "color"}
	case "participants":
		return append(fields, "school", "grade")
	case "staff":
		return append(fields, "faculty", "academicYear", "departments")
	case "faculty_results":
		return []string{"code", "faculty1", "faculty2", "faculty3"}
	}
	return nil
}
func workbook(r *request, name string, headers []string, rows [][]any) (any, error) {
	file := excelize.NewFile()
	defer file.Close()
	if err := file.SetSheetRow("Sheet1", "A1", &headers); err != nil {
		return nil, err
	}
	for i, row := range rows {
		if err := file.SetSheetRow("Sheet1", "A"+strconv.Itoa(i+2), &row); err != nil {
			return nil, err
		}
	}
	data, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	r.Attachment(name + ".xlsx")
	r.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	return nil, r.Send(data.Bytes())
}
func template(r *request) (any, error) {
	kind := r.Query("type")
	fields := columns(kind)
	if fields == nil {
		return nil, invalid("type")
	}
	return workbook(r, kind, fields, nil)
}

type importRow struct {
	ID, Code, Group, Version string
	Departments              []string
	Profile                  object
}

func parseRow(kind string, values []string) (importRow, string) {
	fields := columns(kind)
	item := importRow{Profile: object{}, Departments: []string{}}
	if len(values) > len(fields) {
		return item, "columns"
	}
	if kind == "groups" {
		if len(values) < 1 || strings.TrimSpace(values[0]) == "" {
			return item, "code"
		}
		item.Code = strings.TrimSpace(values[0])
		if len(values) < 2 || strings.TrimSpace(values[1]) == "" {
			return item, "name"
		}
		item.Profile["name"] = strings.TrimSpace(values[1])
		if len(values) == 3 {
			item.Profile["color"] = strings.TrimSpace(values[2])
		}
		return item, ""
	}
	for i, key := range fields {
		value := ""
		if i < len(values) {
			value = strings.TrimSpace(values[i])
		}
		switch key {
		case "code":
			item.Code = strings.ToUpper(value)
			if value != "" && (!codePattern.MatchString(item.Code) || strings.HasPrefix(item.Code, "P") != (kind == "staff")) {
				return item, key
			}
			if kind == "faculty_results" && value == "" {
				return item, key
			}
		case "groupCode":
			item.Group = value
		case "departments":
			for _, d := range strings.Split(value, ",") {
				d = strings.TrimSpace(d)
				if !slices.Contains(departments, d) {
					return item, key
				}
				item.Departments = append(item.Departments, d)
			}
		case "academicYear":
			if value == graduateYear {
				item.Profile[key] = graduateYear
				continue
			}
			year, err := strconv.Atoi(value)
			if err != nil || year < 1 || year > 10 {
				return item, key
			}
			item.Profile[key] = year
		default:
			switch key {
			case "phone", "emergencyContactName", "emergencyContactPhone":
				if value == "" || value == "-" {
					// Keep any existing contact details when importing an incomplete roster.
					continue
				}
			case "firstName", "lastName", "nickname", "school", "grade":
				if value == "" {
					return item, key
				}
			case "dietType":
				if !slices.Contains([]string{"none", "halal", "vegetarian", "jay"}, value) {
					return item, key
				}
			}
			item.Profile[key] = value
		}
	}
	if kind == "staff" && item.Group != "" && !slices.Contains(item.Departments, "GROUP") {
		return item, "groupCode"
	}
	return item, ""
}
func readImportRows(stream io.Reader, filename string) ([][]string, error) {
	if strings.HasSuffix(strings.ToLower(filename), ".csv") {
		reader := csv.NewReader(stream)
		rows, err := reader.ReadAll()
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			for _, cell := range row {
				if !utf8.ValidString(cell) || strings.ContainsRune(cell, 0) {
					return nil, errors.New("invalid CSV encoding")
				}
			}
		}
		if len(rows) > 0 {
			rows[0][0] = strings.TrimPrefix(rows[0][0], "\ufeff")
		}
		return rows, nil
	}
	book, err := excelize.OpenReader(stream, excelize.Options{UnzipSizeLimit: 32 << 20, UnzipXMLSizeLimit: 8 << 20})
	if err != nil {
		return nil, err
	}
	defer book.Close()
	return book.GetRows(book.GetSheetName(0))
}

func preview(r *request) (any, error) {
	kind := r.FormValue("type")
	fields := columns(kind)
	if fields == nil {
		return nil, invalid("type")
	}
	header, err := r.FormFile("file")
	if err != nil {
		return nil, invalid("file")
	}
	stream, err := header.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	rows, err := readImportRows(stream, header.Filename)
	if err != nil {
		return nil, invalid("file")
	}
	if len(rows) < 2 || !slices.Equal(rows[0], fields) {
		return nil, invalid("headers")
	}
	valid := []importRow{}
	problems := []object{}
	updates := 0
	seen := map[string]bool{}
	mentors := map[string]int{}
	for i, values := range rows[1:] {
		item, bad := parseRow(kind, values)
		if bad == "" && item.Group != "" {
			err = r.tx.QueryRow(r.ctx, "SELECT id::text FROM groups WHERE code=$1", item.Group).Scan(&item.Group)
			if errors.Is(err, pgx.ErrNoRows) {
				bad = "groupCode"
			} else if err != nil {
				return nil, err
			}
		}
		if bad == "" && kind == "groups" {
			var exists bool
			if err := r.tx.QueryRow(r.ctx, "SELECT EXISTS(SELECT FROM groups WHERE code=$1)", item.Code).Scan(&exists); err != nil {
				return nil, err
			}
			if exists || seen[item.Code] {
				bad = "code"
			}
			seen[item.Code] = true
		} else if bad == "" {
			personType := "participant"
			if kind == "staff" {
				personType = "staff"
			}
			var count int
			var retired bool
			err = r.tx.QueryRow(r.ctx, `SELECT count(*),coalesce(min(id::text),''),coalesce(min(xmin::text),''),EXISTS(SELECT FROM retired_roster_codes WHERE code=$2) FROM camp_people WHERE kind=$1 AND
 (($2::text<>'' AND code=$2) OR ($2='' AND profile->>'firstName'=$3 AND profile->>'lastName'=$4 AND coalesce(profile->>'school','')=coalesce($5::text,'')))`, personType, item.Code, item.Profile["firstName"], item.Profile["lastName"], item.Profile["school"]).Scan(&count, &item.ID, &item.Version, &retired)
			if err != nil {
				return nil, err
			}
			key := item.ID
			if key == "" {
				key = item.Code
			}
			if key == "" {
				key = strings.Join([]string{item.Profile["firstName"].(string), item.Profile["lastName"].(string), text(item.Profile, "school")}, "/")
			}
			if retired || count > 1 || seen[key] || kind == "faculty_results" && count == 0 {
				bad = "code"
			}
			if bad == "" && kind == "staff" {
				var occupied int
				var assigned, missingDepartment bool
				err = r.tx.QueryRow(r.ctx, `SELECT
 (SELECT count(*) FROM camp_people WHERE kind='staff' AND group_id=nullif($1,'')::uuid),
 EXISTS(SELECT FROM camp_people WHERE id::text=$2 AND group_id=nullif($1,'')::uuid),
 EXISTS(SELECT FROM camp_people WHERE id::text=$2 AND group_id IS NOT NULL AND NOT $3::boolean)`,
					item.Group, item.ID, slices.Contains(item.Departments, "GROUP")).Scan(&occupied, &assigned, &missingDepartment)
				if err != nil {
					return nil, err
				}
				if !assigned && occupied+mentors[item.Group] >= 3 {
					bad = "groupCode"
				} else if missingDepartment {
					bad = "departments"
				} else if item.Group != "" && !assigned {
					mentors[item.Group]++
				}
			}
			if bad == "" {
				seen[key] = true
			}
		}
		if bad != "" {
			problems = append(problems, object{"row": i + 2, "field": bad, "message": "invalid, duplicate or ambiguous value"})
			continue
		}
		if item.ID != "" {
			updates++
		}
		valid = append(valid, item)
	}
	var id string
	err = r.tx.QueryRow(r.ctx, `INSERT INTO camp_imports(actor,kind,rows) VALUES($1,$2,$3::jsonb) RETURNING id::text`, r.UserID, kind, valid).Scan(&id)
	return object{"type": kind, "importId": id, "total": len(rows) - 1, "toCreate": len(valid) - updates, "toUpdate": updates, "errors": problems}, err
}
func text(o object, key string) string { v, _ := o[key].(string); return strings.TrimSpace(v) }
func commitImport(r *request) (any, error) {
	opts := struct{ GenerateCodes bool }{true}
	if len(r.Body()) > 0 {
		if err := response.DecodeJSON(r, &opts); err != nil {
			return nil, err
		}
	}
	var rows []importRow
	var kind string
	err := r.tx.QueryRow(r.ctx, `UPDATE camp_imports SET committed_at=now() WHERE id=$1 AND actor=$2 AND committed_at IS NULL AND created_at>now()-interval '1 day' RETURNING kind,rows`, r.id(), r.UserID).Scan(&kind, &rows)
	if err != nil {
		return nil, err
	}
	var reserved []string
	if kind != "faculty_results" && kind != "groups" {
		prefix := "N"
		if kind == "staff" {
			prefix = "P"
		}
		if err := r.lock("roster:" + prefix); err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.Code != "" {
				reserved = append(reserved, row.Code)
			}
		}
	}
	for _, row := range rows {
		if kind == "groups" {
			var created string
			err := r.tx.QueryRow(r.ctx, "INSERT INTO groups(code,name,color,created_by) VALUES($1,$2,$3,$4) ON CONFLICT(code) DO NOTHING RETURNING id::text", row.Code, text(row.Profile, "name"), text(row.Profile, "color"), r.UserID).Scan(&created)
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, response.Conflict("STALE_IMPORT", "group exists; preview again", nil)
			}
			if err != nil {
				return nil, err
			}
			continue
		}
		if row.ID != "" {
			var version string
			err = r.tx.QueryRow(r.ctx, "SELECT xmin::text FROM camp_people WHERE id=$1 AND purged_at IS NULL FOR UPDATE", row.ID).Scan(&version)
			if errors.Is(err, pgx.ErrNoRows) || err == nil && version != row.Version {
				return nil, response.Conflict("STALE_IMPORT", "roster changed; preview again", nil)
			}
			if err != nil {
				return nil, err
			}
		}
		if kind == "faculty_results" {
			err = r.exec(`INSERT INTO faculty_results(person_id,results) VALUES($1,$2::jsonb) ON CONFLICT(person_id) DO UPDATE SET results=excluded.results`, row.ID, row.Profile)
		} else if row.ID != "" {
			// Blank optional cells preserve existing data. Explicit clearing belongs in profile edits.
			for key, value := range row.Profile {
				if value == "" {
					delete(row.Profile, key)
				}
			}
			err = r.exec(`UPDATE camp_people SET profile=profile||$2::jsonb, departments=$3::text[], group_id=coalesce(nullif($4,'')::uuid,group_id) WHERE id=$1 AND purged_at IS NULL`, row.ID, row.Profile, row.Departments, row.Group)
		} else {
			if row.Code == "" && opts.GenerateCodes {
				row.Code, err = r.newCode(kind == "staff", reserved)
				if err != nil {
					return nil, err
				}
			}
			err = r.exec(`INSERT INTO camp_people(kind,code,profile,departments,group_id) VALUES($1,nullif($2,''),$3::jsonb,$4::text[],nullif($5,'')::uuid)`, strings.TrimSuffix(kind, "s"), row.Code, row.Profile, row.Departments, row.Group)
		}
		if err != nil {
			return nil, err
		}
	}
	if err = r.exec("UPDATE camp_imports SET rows='[]' WHERE id=$1", r.id()); err != nil {
		return nil, err
	}
	return object{"imported": len(rows)}, nil
}

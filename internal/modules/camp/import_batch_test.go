package camp

import (
	"fmt"
	"testing"
	"time"
)

func TestStaffImportBatch(t *testing.T) {
	f := setup(t)
	rows := make([][]string, 100)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("P%03d", i+500), "First", "Last", "Test", "", "", "", "", "none", "", "", "", "", "Science", "2", "ACTIVITY"}
	}
	started := time.Now()
	p := f.upload(f.admin, "/admin/imports/preview", 200, rows...)
	t.Logf("preview 100 staff: %v", time.Since(started))
	if p["toCreate"] != float64(len(rows)) || len(p["errors"].([]any)) != 0 {
		t.Fatalf("unexpected creates: %v", p["toCreate"])
	}
	started = time.Now()
	f.call(f.admin, "POST", "/admin/imports/"+p["importId"].(string)+"/commit", "", 200)
	t.Logf("commit 100 staff: %v", time.Since(started))
	var total int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM camp_people WHERE kind='staff'").Scan(&total); err != nil || total != 100 {
		t.Fatal(total, err)
	}
}

func TestImportIdentityMatching(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_people(kind,code,profile) VALUES
 ('participant','N801','{"firstName":"A","lastName":"B","school":"X"}'),
 ('participant','N802','{"firstName":"A","lastName":"B","school":"X"}'),
 ('participant','N803','{"firstName":"A","lastName":"B","school":"Y"}')`)
	f.exec("INSERT INTO retired_roster_codes(code) VALUES ('N804')")
	tx, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context())
	r := request{tx: tx, ctx: t.Context()}
	items := []importRow{
		{Profile: object{"firstName": "A", "lastName": "B", "school": "X"}},
		{Code: "N802"},
		{Profile: object{"firstName": "A", "lastName": "B", "school": "Y"}},
		{Code: "N803"},
		{Code: "N804"},
		{Code: "N805", Group: "missing"},
	}
	l, err := r.importLookup("participants", items, make([]string, len(items)))
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"code", "", "", "code", "code", "groupCode"} {
		got := l.validate("participants", &items[i])
		if got != want {
			t.Errorf("row %d: got %q, want %q", i, got, want)
		}
		if want == "" && (items[i].ID == "" || items[i].Version == "") {
			t.Errorf("missing match or version on row %d", i)
		}
	}
}

func TestFacultyBatchChecksRosterVersion(t *testing.T) {
	f := setup(t)
	preview := func() string {
		var id string
		err := f.pool.QueryRow(t.Context(), `INSERT INTO camp_imports(actor,kind,rows)
 SELECT $1,'faculty_results',jsonb_agg(jsonb_build_object('ID',id,'Version',xmin::text,'Profile',jsonb_build_object('faculty1','Test')))
 FROM camp_people WHERE code='N010' RETURNING id::text`, f.admin).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return "/admin/imports/" + id + "/commit"
	}
	stale := preview()
	f.exec(`UPDATE camp_people SET profile=profile WHERE code='N010'`)
	f.call(f.admin, "POST", stale, "", 409)
	f.call(f.admin, "POST", preview(), "", 200)
	var name string
	if err := f.pool.QueryRow(t.Context(), "SELECT results->>'faculty1' FROM faculty_results").Scan(&name); err != nil || name != "Test" {
		t.Fatal(name, err)
	}
}

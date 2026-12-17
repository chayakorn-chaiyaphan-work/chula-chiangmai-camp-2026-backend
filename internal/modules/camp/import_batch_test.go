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

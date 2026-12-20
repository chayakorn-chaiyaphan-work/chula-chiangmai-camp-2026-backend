package camp

import (
	"strings"
	"testing"
)

func TestPreviewCleanup(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_imports(actor,kind,rows,created_at) VALUES
 ($1,'participants','[{"phone":"private"}]',now()-interval '25 hours'),
 ($1,'staff','[{"phone":"active"}]',now())`, f.admin)
	f.call(f.participant, "POST", "/link/preview", `{"code":"N010"}`, 200)
	f.exec("UPDATE link_previews SET viewed_at=now()-interval '16 minutes'")
	api := API{Pool: f.pool}
	if err := api.clearExpiredPreviews(t.Context()); err != nil {
		t.Fatal(err)
	}
	var ok bool
	err := f.pool.QueryRow(t.Context(), `SELECT NOT EXISTS(SELECT FROM link_previews)
 AND (SELECT rows='[]'::jsonb FROM camp_imports WHERE kind='participants')
 AND (SELECT rows->0->>'phone'='active' FROM camp_imports WHERE kind='staff')
 AND EXISTS(SELECT FROM camp_people WHERE code='N010')`).Scan(&ok)
	if err != nil || !ok {
		t.Fatal(err, ok)
	}
}

func TestCampCodes(t *testing.T) {
	for _, code := range []string{"N001", "N010", "N100", "P001", "P010", "P100", "P999"} {
		if !codePattern.MatchString(code) {
			t.Error(code)
		}
	}
	for _, code := range []string{"N000", "P000", "N01", "N1000", "CC-AAAAA", "ST-AAAAA", "P001"} {
		if _, field := parseRow("faculty_results", []string{code}); field != "code" {
			t.Error(code)
		}
	}
}
func TestNumberedCodes(t *testing.T) {
	f := setup(t)
	var id string
	if err := f.pool.QueryRow(t.Context(), "SELECT id::text FROM camp_people WHERE code='N010'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := "/admin/participants/" + id + "/regenerate-code"
	old := `{"code":"N010"}`
	f.call(f.participant, "POST", "/link/preview", old, 200)
	f.exec("UPDATE camp_people SET profile=profile||'{\"nickname\":\"Changed\"}'")
	f.call(f.participant, "POST", "/link/confirm", old, 409)
	if f.call(f.admin, "POST", path, "", 200).(object)["camperCode"] != "N001" {
		t.Fatal("expected N001")
	}
	f.call(f.participant, "POST", "/link/confirm", old, 404)
	f.exec(`INSERT INTO camp_people(kind,code,profile) SELECT 'participant','N'||lpad(n::text,3,'0'),'{}' FROM generate_series(2,999) n WHERE n<>10`)
	f.call(f.admin, "POST", path, "", 409)
}

func TestRosterDepartments(t *testing.T) {
	for _, department := range strings.Fields("GROUP ACTIVITY ACADEMIC WELFARE REGISTRATION CREATIVE RECREATION FUNDRAISING PR PRODUCTION NURSE CEREMONY VENUE AV CHAIR MC SECRETARY TREASURER GROUP,ACTIVITY") {
		values := []string{"P123", "A", "B", "C", "0812345678", "D", "021234567", "", "none", "", "", "", "", "Faculty", "2", department}
		row, bad := parseRow("staff", values)
		if bad != "" || strings.Join(row.Departments, ",") != department {
			t.Fatalf("department %s: %s", department, bad)
		}
	}
}

func TestOptionalRosterContactsAndGraduate(t *testing.T) {
	for _, kind := range []string{"staff", "participants"} {
		cells := []string{"P111", "First", "Last", "Nick", "", "-", "", "", "none", "", "", "", "", "Faculty", "บัณฑิต", "GROUP"}
		if kind == "participants" {
			cells = append(cells[:13], "School", "5")
			cells[0] = "N111"
		}
		row, bad := parseRow(kind, cells)
		if bad != "" || text(row.Profile, "phone") != "" || text(row.Profile, "emergencyContactName") != "" || text(row.Profile, "emergencyContactPhone") != "" {
			t.Fatalf("%s: %s", kind, bad)
		}
		if kind == "staff" {
			if row.Profile["academicYear"] != "บัณฑิต" || !validAcademicYear(row.Profile["academicYear"]) {
				t.Fatal("graduate missing")
			}
			cells[14] = "11"
			if _, bad = parseRow(kind, cells); bad != "academicYear" {
				t.Fatal("invalid year accepted")
			}
		}
	}
}

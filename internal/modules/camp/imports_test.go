package camp

import "testing"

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

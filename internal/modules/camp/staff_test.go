package camp

import "testing"

func TestGeneralStaffList(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.participant)
	f.exec("INSERT INTO camp_people(kind,user_id,profile,departments) VALUES('staff',$1,'{}','{WELFARE}')", f.participant)
	f.call(f.participant, "GET", "/staff/my-group/participants", "", 403)
	f.exec(`UPDATE camp_people SET profile=profile||'{"medicalConditions":"test"}' WHERE kind='participant'`)
	row := f.call(f.participant, "GET", "/directory?type=participant&tags=medical_condition", "", 200).(object)["items"].([]any)[0].(object)
	if row["phone"] != nil || row["tags"] == nil {
		t.Fatal(row)
	}
	id := row["id"].(string)
	detail := f.call(f.participant, "GET", "/directory/participants/"+id, "", 200).(object)
	if detail["phone"] != "private" || detail["medicalConditions"] != "test" || detail["camperCode"] != nil {
		t.Fatal("incorrect participant detail scope")
	}
	f.call(f.participant, "PATCH", "/admin/participants/"+id, `{"nickname":"changed"}`, 403)
	f.exec(`INSERT INTO camp_people(kind,profile) VALUES('staff','{"nickname":"Other","drugAllergies":"test"}')`)
	other := f.call(f.participant, "GET", "/directory?type=staff&q=Other", "", 200).(object)["items"].([]any)[0].(object)
	if f.call(f.participant, "GET", "/directory/staff/"+other["id"].(string), "", 200).(object)["drugAllergies"] != "test" {
		t.Fatal("missing staff detail")
	}
	var views int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM camp_audit WHERE actor=$1 AND category='health'", f.participant).Scan(&views); err != nil || views != 2 {
		t.Fatal(views, err)
	}
}

func TestDirectory(t *testing.T) {
	f := setup(t)
	f.call(f.participant, "GET", "/directory", "", 403)
	f.call(f.admin, "GET", "/staff/home", "", 200)
	f.call(f.admin, "GET", "/schedule", "", 200)
	person := f.call(f.admin, "GET", "/directory", "", 200).(object)["items"].([]any)[0].(object)
	if person["phone"] != nil {
		t.Fatal("private field in list")
	}
	f.call(f.admin, "GET", "/directory/participants/"+person["id"].(string), "", 200)
}

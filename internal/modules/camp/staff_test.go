package camp

import "testing"

func TestGeneralStaffList(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.participant)
	f.exec("INSERT INTO camp_people(kind,user_id,profile,departments) VALUES('staff',$1,'{}','{WELFARE}')", f.participant)
	f.call(f.participant, "GET", "/staff/my-group/participants", "", 403)
	row := f.call(f.participant, "GET", "/directory?type=participant", "", 200).(object)["items"].([]any)[0].(object)
	if row["phone"] != nil || row["tags"] != nil {
		t.Fatal(row)
	}
	f.call(f.participant, "GET", "/directory/participants/"+row["id"].(string), "", 403)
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

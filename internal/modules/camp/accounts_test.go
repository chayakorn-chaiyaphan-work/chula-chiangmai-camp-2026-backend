package camp

import "testing"

func TestAccount(t *testing.T) {
	f := setup(t)
	obj := f.call(f.admin, "POST", "/admin/users", `{"firstName":"Mentor","departments":["GROUP"]}`, 201).(object)
	if obj["staffCode"] != "P001" {
		t.Fatal(obj)
	}
	id := obj["id"].(string)
	path := "/admin/staff/" + id
	f.call(f.admin, "PATCH", path, `{"nickname":"Mentor A","academicYear":2,"faculty":"Science"}`, 200)
	f.call(f.admin, "PATCH", path, `{"phone":"abc"}`, 422)
	f.call(f.admin, "PATCH", path, `{"emergencyContactPhone":"123"}`, 422)
	f.call(f.admin, "PATCH", path, `{"phone":"","emergencyContactPhone":"+66 81 234 5678"}`, 200)
	f.call(f.admin, "PATCH", path, `{"dietType":"unknown"}`, 422)
	f.call(f.admin, "PATCH", path, `{"departments":["ACTIVITY"]}`, 422)
	if got := f.call(f.admin, "GET", path, "", 200).(object); got["nickname"] != "Mentor A" || got["academicYear"] != float64(2) {
		t.Fatal(got)
	}
	f.call(f.admin, "PUT", "/admin/groups/"+f.group+"/mentor", `{"userId":"`+id+`"}`, 200)
	f.call(f.admin, "GET", "/admin/groups/"+f.group, "", 200)
	f.call(f.admin, "PATCH", "/admin/users/"+id, `{"suspended":true}`, 200)
	f.call(f.admin, "GET", "/admin/users?filter=suspended", "", 200)
}

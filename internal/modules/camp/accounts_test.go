package camp

import "testing"

func TestAccount(t *testing.T) {
	f := setup(t)
	obj := f.call(f.admin, "POST", "/admin/users", `{"firstName":"Mentor","departments":["GROUP"]}`, 201).(object)
	if obj["staffCode"] != "P001" {
		t.Fatal(obj)
	}
	id := obj["id"].(string)
	f.call(f.admin, "PUT", "/admin/groups/"+f.group+"/mentor", `{"userId":"`+id+`"}`, 200)
	f.call(f.admin, "GET", "/admin/groups/"+f.group, "", 200)
	f.call(f.admin, "PATCH", "/admin/users/"+id, `{"suspended":true}`, 200)
	f.call(f.admin, "GET", "/admin/users?filter=suspended", "", 200)
}

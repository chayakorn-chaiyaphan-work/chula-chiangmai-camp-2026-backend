package camp

import "testing"

func TestStaffLinkRequest(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_people(kind,code,profile,departments,account_role) VALUES('staff','P080','{"nickname":"Staff","phone":"private","firstName":"private"}','{REGISTRATION}','admin')`)
	const body = `{"code":"p080"}`
	f.call(f.participant, "POST", "/link/confirm", body, 409)
	p := f.call(f.participant, "POST", "/link/preview", body, 200).(object)
	if len(p) != 2 || p["maskedCode"] != "P**0" || p["nickname"] != "Staff" {
		t.Fatal(p)
	}
	me := f.call(f.participant, "POST", "/link/confirm", body, 200).(object)
	if me["linked"] != false || me["pendingStaffCode"] != "P080" || me["user"].(object)["role"] != "participant" {
		t.Fatal(me)
	}
	f.call(f.participant, "GET", "/admin/groups", "", 403)
	f.call(f.participant, "POST", "/link/confirm", body, 409)
	f.exec("UPDATE camp_people SET suspended=true WHERE code='P080'")
	f.call(f.participant, "POST", "/link/preview", body, 404)
	if f.call(f.participant, "GET", "/me", "", 200).(object)["pendingStaffCode"] != nil {
		t.Fatal("stale request")
	}
}

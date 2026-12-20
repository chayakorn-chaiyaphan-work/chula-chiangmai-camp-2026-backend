package camp

import "testing"

func TestHomeSummaries(t *testing.T) {
	f := setup(t)
	f.exec("INSERT INTO camp_people(kind,code,profile,group_id,user_id,departments) VALUES('staff','P001','{}',$1,$2,'{GROUP}')", f.group, f.admin)
	f.exec(`INSERT INTO special_activities(owner_id,content,opened_at,closes_at) VALUES($1,'{"title":"Open"}',now(),now()+interval '1 hour')`, f.admin)
	f.call(f.admin, "POST", "/admin/checkin-rounds", `{"campDay":1,"label":"Morning"}`, 201)
	d := f.call(f.admin, "GET", "/admin/dashboard", "", 200).(object)
	h := f.call(f.admin, "GET", "/staff/home", "", 200).(object)
	for _, p := range []object{d["presence"].(object), h["presenceSummary"].(object)} {
		if p["participantsTotal"] != float64(1) || p["staffTotal"] != float64(1) || p["participantsInCamp"] != float64(0) || p["staffInCamp"] != float64(0) || p["temporarilyOut"] != float64(0) {
			t.Fatal(p)
		}
	}
	if d["missingByGroup"].([]any)[0].(object)["group"].(object)["name"] != "Test" {
		t.Fatal(d)
	}
	f.call(f.admin, "PATCH", "/admin/settings", `{"features":{"specialActivities":false}}`, 200)
	disabled := f.call(f.admin, "GET", "/staff/home", "", 200).(object)
	if len(disabled["openActivities"].([]any)) != 0 {
		t.Fatal("hidden activities")
	}
	if len(h["openActivities"].([]any)) != 1 {
		t.Fatal(h)
	}
}

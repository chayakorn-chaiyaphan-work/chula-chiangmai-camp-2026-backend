package camp

import "testing"

func TestAttendance(t *testing.T) {
	f := setup(t)
	f.call(f.admin, "POST", "/admin/checkin-rounds", `{"campDay":1,"label":"AM"}`, 201)
	path := "/admin/checkins"
	body := `{"code":"N010"}`
	row := f.call(f.admin, "POST", path, body, 201).(object)
	f.call(f.admin, "POST", path, body, 409)
	if f.call(f.admin, "GET", "/presence?type=participant", "", 200).(object)["summary"].(object)["in_camp"] != float64(1) {
		t.Fatal("checkin missing")
	}
	f.call(f.admin, "DELETE", path+"/"+row["id"].(string), "", 204)
	f.call(f.admin, "POST", path, body, 201)
}

func TestRoundLifecycle(t *testing.T) {
	f := setup(t)
	const path = "/admin/checkin-rounds"
	const body = `{"campDay":1,"label":"Morning"}`
	f.exec("INSERT INTO rounds(camp_day,label,starts_at) VALUES(100,'old',now()-interval '2 days')")
	first := f.call(f.admin, "POST", path, body, 201).(object)["id"].(string)
	f.call(f.admin, "POST", path, body, 409)
	f.call(f.admin, "POST", path+"/"+first+"/close", "{}", 204)
	second := f.call(f.admin, "POST", path, body, 201).(object)["id"].(string)
	f.call(f.admin, "POST", "/admin/checkins", `{"code":"N010","roundId":"`+first+`"}`, 409)
	f.call(f.admin, "POST", path+"/"+second+"/close", "{}", 204)
	f.call(f.admin, "POST", path, body, 409)
	if len(f.call(f.admin, "GET", path+"/current", "", 200).(object)) != 0 {
		t.Fatal("reopened previous round")
	}
}

func TestPendingStaffPresence(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_people(kind,code,profile) VALUES ('staff','P099','{}')`)
	data := f.call(f.admin, "GET", "/presence?type=staff&status=not_arrived", "", 200).(object)
	if data["summary"].(object)["not_arrived"] != float64(1) {
		t.Fatal(data)
	}
	f.exec(`INSERT INTO groups(code,name,created_by) VALUES ('G10','Group 10',$1),('G2','Group 2',$1),('G1','Group 1',$1)`, f.admin)
	rows := f.call(f.admin, "GET", "/admin/groups", "", 200).([]any)
	for i, name := range []string{"Group 1", "Group 2", "Group 10"} {
		if rows[i].(object)["group"].(object)["name"] != name {
			t.Fatal(rows)
		}
	}
}

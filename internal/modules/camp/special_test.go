package camp

import "testing"

func TestStaffDraftAndEvidenceScope(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.participant)
	f.exec("INSERT INTO camp_people(kind,user_id,code,profile,departments) VALUES('staff',$1,'P001','{}','{ACTIVITY}')", f.participant)
	const path = "/staff/special-activities"
	f.call(f.participant, "POST", path, `{"title":"Photo","points":0,"durationMinutes":60,"evidenceTypes":["IMAGE"]}`, 422)
	a := f.call(f.participant, "POST", path, `{"title":"Photo","points":15,"durationMinutes":60,"evidenceTypes":["IMAGE"]}`, 201).(object)
	f.call(f.participant, "PATCH", path+"/"+a["id"].(string), `{"points":50}`, 200)
	f.call(f.participant, "POST", "/admin/groups/"+f.group+"/score-adjustments", `{"points":50}`, 403)
	f.call(f.participant, "GET", "/staff/submissions", "", 200)
	f.call(f.participant, "POST", "/admin/submissions/"+f.group+"/approve", "", 403)
	id := "/" + a["id"].(string)
	f.call(f.participant, "GET", "/special-activities"+id, "", 200)
	f.exec("UPDATE camp_people SET departments='{GROUP}' WHERE kind='staff'")
	f.call(f.participant, "GET", "/staff/submissions", "", 403)
	f.call(f.participant, "GET", "/special-activities"+id, "", 404)
	if len(f.call(f.participant, "GET", "/special-activities", "", 200).([]any)) != 0 {
		t.Fatal("draft visible")
	}
	f.exec("UPDATE camp_people SET departments='{ACTIVITY}' WHERE kind='staff'")
	f.call(f.participant, "POST", path+id+"/open", "", 200)
	f.call(f.participant, "PATCH", path+id, `{"evidenceTypes":["TEXT"]}`, 403)
	f.call(f.participant, "PATCH", path+id, `{"points":60}`, 403)
	f.call(f.participant, "PATCH", path+id, `{"title":"New title"}`, 200)
}

func TestSpecial(t *testing.T) {
	f := setup(t)
	f.call(f.participant, "POST", "/link/preview", `{"code":"N010"}`, 200)
	f.call(f.participant, "POST", "/link/confirm", `{"code":"N010"}`, 200)
	a := f.call(f.admin, "POST", "/staff/special-activities", `{"title":"Photo","points":15,"durationMinutes":60,"evidenceTypes":["IMAGE"]}`, 201).(object)
	id := a["id"].(string)
	f.call(f.participant, "GET", "/special-activities/"+id, "", 404)
	f.call(f.admin, "POST", "/staff/special-activities/"+id+"/open", "", 200)
	f.call(f.participant, "GET", "/special-activities/"+id, "", 200)
	f.upload(f.participant, "/special-activities/"+id+"/submissions", 201)
	sub := f.call(f.admin, "GET", "/admin/submissions", "", 200).([]any)[0].(object)
	f.call(f.admin, "POST", "/staff/special-activities/"+id+"/close", "", 200)
	f.call(f.admin, "POST", "/staff/special-activities/"+id+"/open", "", 200)
	path := "/admin/submissions/" + sub["id"].(string) + "/approve"
	f.exec(`UPDATE camp_settings SET settings=settings||'{"scoresLocked":true}'`)
	f.call(f.admin, "POST", path, "", 423)
	f.exec(`UPDATE camp_settings SET settings=settings||'{"scoresLocked":false}'`)
	f.call(f.admin, "POST", path, "", 200)
	f.call(f.admin, "POST", path, "", 409)
}

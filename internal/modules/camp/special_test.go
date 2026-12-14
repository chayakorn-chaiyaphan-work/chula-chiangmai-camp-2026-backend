package camp

import "testing"

func TestSpecial(t *testing.T) {
	f := setup(t)
	a := f.call(f.admin, "POST", "/staff/special-activities", `{"title":"Photo","points":15,"durationMinutes":60,"evidenceTypes":["IMAGE"]}`, 201).(object)
	id := a["id"].(string)
	f.call(f.participant, "GET", "/special-activities/"+id, "", 404)
	f.call(f.admin, "POST", "/staff/special-activities/"+id+"/open", "", 200)
	f.call(f.participant, "GET", "/special-activities/"+id, "", 200)
	f.exec("INSERT INTO submissions(activity_id,group_id,author,answer) VALUES($1,$2,$3,'test')", id, f.group, f.participant)
	sub := f.call(f.admin, "GET", "/admin/submissions", "", 200).([]any)[0].(object)
	path := "/admin/submissions/" + sub["id"].(string) + "/approve"
	f.call(f.admin, "POST", path, "", 200)
	f.call(f.admin, "POST", path, "", 409)
}

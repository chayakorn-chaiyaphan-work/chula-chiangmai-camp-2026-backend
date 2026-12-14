package camp

import "testing"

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
	path := "/admin/submissions/" + sub["id"].(string) + "/approve"
	f.call(f.admin, "POST", path, "", 200)
	f.call(f.admin, "POST", path, "", 409)
}

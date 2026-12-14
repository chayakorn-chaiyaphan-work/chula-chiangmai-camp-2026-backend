package camp

import "testing"

func TestSchedule(t *testing.T) {
	f := setup(t)
	a := f.call(f.admin, "POST", "/admin/activities", `{"name":"A","campDay":1,"startsAt":"2026-12-14T00:00:00Z","endsAt":"2026-12-14T01:00:00Z"}`, 201).(object)
	path := "/admin/activities/" + a["id"].(string)
	f.call(f.admin, "PATCH", path, `{"status":"published"}`, 200)
	if len(f.call(f.admin, "GET", "/schedule?day=1", "", 200).([]any)) != 1 {
		t.Fatal("missing schedule")
	}
	f.call(f.admin, "DELETE", path, "", 204)
	f.call(f.participant, "GET", "/schedule", "", 403)
}

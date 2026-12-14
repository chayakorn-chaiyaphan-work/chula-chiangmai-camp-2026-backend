package camp

import "testing"

func TestCloseCamp(t *testing.T) {
	f := setup(t)
	f.call(f.admin, "PATCH", "/admin/settings", `{"features":{"friendProfiles":false},"scoresLocked":true}`, 200)
	f.call(f.admin, "POST", "/admin/camp/close", `{"confirm":"no"}`, 422)
	f.call(f.participant, "GET", "/me", "", 200)
	f.call(f.admin, "POST", "/admin/camp/close", `{"confirm":"ปิดค่าย26"}`, 200)
	f.call(f.participant, "GET", "/me", "", 403)
	f.call(f.admin, "GET", "/admin/settings", "", 200)
}

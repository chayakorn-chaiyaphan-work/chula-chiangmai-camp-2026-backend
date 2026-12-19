package camp

import (
	"testing"

	"github.com/google/uuid"
)

func TestUnlinkFromParticipantDetail(t *testing.T) {
	f := setup(t)
	var person string
	if err := f.pool.QueryRow(t.Context(), "SELECT id::text FROM camp_people WHERE code='N010'").Scan(&person); err != nil {
		t.Fatal(err)
	}
	detail := func() object {
		return f.call(f.admin, "GET", "/admin/participants/"+person, "", 200).(object)
	}
	link := func(user string) {
		for _, step := range []string{"preview", "confirm"} {
			f.call(user, "POST", "/link/"+step, `{"code":"N010"}`, 200)
		}
	}
	link(f.participant)
	p := detail()
	if p["id"] != person || p["linkedUserId"] != f.participant || p["lineLinkedAt"] == nil {
		t.Fatal("missing account identifier")
	}
	path := "/admin/users/" + p["linkedUserId"].(string) + "/unlink-line"
	f.call(f.participant, "POST", path, "", 403)
	f.call(f.admin, "POST", path, "", 200)
	f.call(f.participant, "GET", "/me", "", 401)
	if p = detail(); p["linkedUserId"] != nil || p["lineLinkedAt"] != nil || p["camperCode"] != "N010" {
		t.Fatal("incorrect state after unlink")
	}
	second := uuid.NewString()
	f.exec("INSERT INTO users(id,line_user_id,role) VALUES($1,'second-line','participant')", second)
	link(second)
	f.call(f.admin, "POST", path, "", 404)
	if detail()["linkedUserId"] != second {
		t.Fatal("stale request affected the new account")
	}
}

package camp

import "testing"

func TestParticipantScope(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	f.exec(`UPDATE camp_settings SET settings=settings||'{"scoreboardVisible":false}'`)
	if f.call(f.participant, "GET", "/groups/me", "", 200).(object)["rank"] != nil {
		t.Fatal("rank visible")
	}
	if f.call(f.participant, "GET", "/scoreboard", "", 200).(object)["visible"] != false {
		t.Fatal("expected hidden")
	}
	f.call(f.participant, "GET", "/announcements", "", 200)
	f.call(f.participant, "GET", "/groups/me/members/"+f.admin, "", 404)
}

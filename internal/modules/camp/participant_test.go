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

func TestEmergencyAndDirectory(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE camp_people SET user_id=$1", f.participant)
	f.exec("UPDATE users SET picture_url='https://example.com/avatar' WHERE id=$1", f.participant)
	f.call(f.admin, "PATCH", "/admin/settings", `{"emergencyPhone":"0100000001","emergencyPhone2":"0100000002","features":{"emergencyButton":true}}`, 200)
	numbers := f.call(f.participant, "GET", "/groups/me", "", 200).(object)["emergencyPhones"].([]any)
	if len(numbers) != 2 || numbers[1] != "0100000002" {
		t.Fatal(numbers)
	}
	f.call(f.admin, "PATCH", "/admin/settings", `{"features":{"emergencyButton":false}}`, 200)
	if f.call(f.participant, "GET", "/groups/me", "", 200).(object)["emergencyPhones"] != nil {
		t.Fatal("disabled numbers exposed")
	}
	var id string
	if err := f.pool.QueryRow(t.Context(), "select id from camp_people where user_id=$1", f.participant).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if f.call(f.admin, "GET", "/directory/participants/"+id, "", 200).(object)["pictureUrl"] != "https://example.com/avatar" {
		t.Fatal("missing picture")
	}
	if len(f.call(f.admin, "GET", "/admin/audit?category=contact", "", 200).([]any)) != 1 {
		t.Fatal("missing contact log")
	}
}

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
	f.exec(`INSERT INTO camp_people(kind,code,profile,departments) VALUES
	 ('staff','P076','{"nickname":"A","phone":"0800000001"}','{NURSE}'),
	 ('staff','P077','{"nickname":"B","phone":"0800000002"}','{NURSE}'),
	 ('staff','P078','{"nickname":"C","phone":"0800000003"}','{NURSE}')`)
	group := f.call(f.participant, "GET", "/groups/me", "", 200).(object)
	nurses := group["emergencyNurses"].([]any)
	if len(nurses) != 2 || nurses[0].(object)["phone"] != "0800000001" || nurses[1].(object)["phone"] != "0800000003" {
		t.Fatal("wrong emergency nurses")
	}
	numbers := group["emergencyPhones"].([]any)
	if len(numbers) != 2 || numbers[1] != "0100000002" {
		t.Fatal(numbers)
	}
	f.call(f.admin, "PATCH", "/admin/settings", `{"features":{"emergencyButton":false}}`, 200)
	group = f.call(f.participant, "GET", "/groups/me", "", 200).(object)
	if group["emergencyPhones"] != nil || group["emergencyNurses"] != nil {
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

func TestStaffEmergencyWithoutGroup(t *testing.T) {
	f := setup(t)
	f.call(f.participant, "GET", "/staff/emergency", "", 403)
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.participant)
	f.exec(`INSERT INTO camp_people(kind,code,user_id,profile,departments) VALUES
 ('staff','P012',$1,'{}','{PRODUCTION}'),
 ('staff','P076',NULL,'{"nickname":"A","phone":"0800000001"}','{NURSE}'),
 ('staff','P078',NULL,'{"nickname":"C","phone":"0800000003"}','{NURSE}')`, f.participant)
	f.call(f.admin, "PATCH", "/admin/settings", `{"emergencyPhone":"0100000001","emergencyPhone2":"0100000002","features":{"emergencyButton":true}}`, 200)
	for _, id := range []string{f.participant, f.admin} {
		data := f.call(id, "GET", "/staff/emergency", "", 200).(object)
		if len(data) != 2 || len(data["emergencyPhones"].([]any)) != 2 || len(data["emergencyNurses"].([]any)) != 2 {
			t.Fatal("unexpected emergency contacts")
		}
	}
	f.call(f.admin, "PATCH", "/admin/settings", `{"features":{"emergencyButton":false}}`, 200)
	data := f.call(f.participant, "GET", "/staff/emergency", "", 200).(object)
	if data["emergencyPhones"] != nil || data["emergencyNurses"] != nil {
		t.Fatal("disabled contacts exposed")
	}
}

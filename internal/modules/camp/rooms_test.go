package camp

import "testing"

func TestRoomFollowsRosterPerson(t *testing.T) {
	f := setup(t)
	f.exec("UPDATE camp_people SET user_id=$1 WHERE code='N010'", f.participant)
	f.exec("UPDATE room_beds SET person_id=(SELECT id FROM camp_people WHERE code='N010') WHERE dorm='ดาหลา' AND room=301 AND bed=1")
	me := func(user string) any { return f.call(user, "GET", "/me", "", 200).(object)["room"] }
	room := me(f.participant).(object)
	if room["dorm"] != "ดาหลา" || room["number"] != float64(301) || room["floor"] != float64(3) || len(room) != 3 {
		t.Fatal(room)
	}
	if me(f.admin) != nil {
		t.Fatal("unexpected room visible")
	}
	f.exec("UPDATE camp_people SET user_id=NULL WHERE code='N010'")
	if me(f.participant) != nil {
		t.Fatal("room leaked after unlink")
	}
}

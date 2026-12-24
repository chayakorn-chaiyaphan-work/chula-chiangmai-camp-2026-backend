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

func TestRoomInPersonDetails(t *testing.T) {
	f := setup(t)
	f.exec(`INSERT INTO camp_people(kind,code,profile) VALUES('staff','P033','{}')`)
	for _, item := range []struct {
		kind, code, dorm string
		number           int
	}{{"participants", "N010", "ดาหลา", 301}, {"staff", "P033", "ปทุมมา", 201}} {
		var id string
		if err := f.pool.QueryRow(t.Context(), "SELECT id::text FROM camp_people WHERE code=$1", item.code).Scan(&id); err != nil {
			t.Fatal(err)
		}
		path := "/" + item.kind + "/" + id
		f.call(f.participant, "GET", "/directory"+path, "", 403)
		if f.call(f.admin, "GET", "/admin"+path, "", 200).(object)["room"] != nil {
			t.Fatal("unexpected room")
		}
		f.exec("UPDATE room_beds SET person_id=$1 WHERE dorm=$2 AND room=$3 AND bed=1", id, item.dorm, item.number)
		for _, prefix := range []string{"/directory", "/admin"} {
			room := f.call(f.admin, "GET", prefix+path, "", 200).(object)["room"].(object)
			if room["dorm"] != item.dorm || room["floor"] != float64(item.number/100) || room["number"] != float64(item.number) || len(room) != 3 {
				t.Fatal(room)
			}
		}
	}
}

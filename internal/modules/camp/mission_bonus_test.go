package camp

import (
	"github.com/google/uuid"
	"testing"
)

func TestSpeedBonus(t *testing.T) {
	f := setup(t)
	a := f.call(f.admin, "POST", "/staff/special-activities", `{"title":"Mission","points":150,"durationMinutes":30,"evidenceTypes":["TEXT"]}`, 201).(object)
	var paths []string
	for _, code := range []string{"ONE", "TWO", "THREE", "FOUR", "FIVE", "SIX", "SEVEN", "EIGHT", "NINE", "TEN", "ELEVEN"} {
		id := uuid.NewString()
		f.exec(`WITH g AS (INSERT INTO groups(code,name,created_by)VALUES($1,$1,$2) RETURNING id)
   INSERT INTO submissions(id,activity_id,group_id,author,answer) SELECT $3,$4,id,$2,'test' FROM g`, code, f.admin, id, a["id"])
		paths = append(paths, "/admin/submissions/"+id)
	}
	f.call(f.admin, "POST", paths[1]+"/approve", "", 409)
	f.call(f.admin, "POST", paths[0]+"/reject", `{"reason":"retry"}`, 200)
	f.call(f.admin, "POST", paths[0]+"/allow-resubmit", "", 200)
	retry := uuid.NewString()
	f.exec(`INSERT INTO submissions(id,activity_id,group_id,author,answer) SELECT $1,activity_id,group_id,author,'new' FROM submissions WHERE activity_id=$2 AND retry`, retry, a["id"])
	for i, path := range append(paths[1:], "/admin/submissions/"+retry) {
		if i == 9 {
			f.call(f.admin, "POST", "/admin/submissions/"+retry+"/approve", "", 409)
		}
		result := f.call(f.admin, "POST", path+"/approve", "", 200).(object)
		bonus := []float64{15, 15, 15, 12, 12, 12, 8, 8, 8, 8, 0}[i]
		var rank any
		if i < 10 {
			rank = float64(i + 1)
		}
		if result["speedRank"] != rank {
			t.Fatalf("position %d: %v", i+1, result)
		}
		if result["bonusPoints"] != bonus || result["awardedPoints"] != 150+bonus {
			t.Fatalf("rank %d: %v", i+1, result)
		}
		f.call(f.admin, "POST", path+"/approve", "", 409)
	}
	var n, total int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*),sum(points) FROM score_events").Scan(&n, &total); err != nil || n != 11 || total != 1763 {
		t.Fatalf("awards %d total %d error %v", n, total, err)
	}
	// A second mission starts its own ranking, even with the same group.
	second := f.call(f.admin, "POST", "/staff/special-activities", `{"title":"Second","points":1000000,"durationMinutes":30,"evidenceTypes":["TEXT"]}`, 201).(object)
	id := uuid.NewString()
	f.exec(`INSERT INTO submissions(id,activity_id,group_id,author,answer)
		SELECT $1,$2,group_id,author,'test' FROM submissions WHERE id=$3`, id, second["id"], retry)
	path := "/admin/submissions/" + id
	f.call(f.admin, "POST", path+"/approve", "", 200)
	f.call(f.admin, "DELETE", "/admin/special-activities/"+second["id"].(string), "", 204)
	history := f.call(f.admin, "GET", path, "", 200).(object)
	if history["speedRank"] != float64(1) || history["awardedPoints"] != float64(1100000) {
		t.Fatalf("missing historical award: %v", history)
	}
}

func TestActivityTeamManage(t *testing.T) {
	f := setup(t)
	const path = "/staff/special-activities"
	const body = `{"title":"Draft","points":100,"durationMinutes":30,"evidenceTypes":["TEXT"]}`
	admin := f.call(f.admin, "POST", path, body, 201).(object)
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.participant)
	f.exec("INSERT INTO camp_people(kind,user_id,code,profile,departments) VALUES('staff',$1,'P001','{}','{ACTIVITY}')", f.participant)
	f.call(f.participant, "DELETE", path+"/"+admin["id"].(string), "", 403)
	item := f.call(f.participant, "POST", path, body, 201).(object)
	url := path + "/" + item["id"].(string)
	peer := uuid.NewString()
	f.exec("INSERT INTO users(id,line_user_id,role) VALUES($1,'peer','staff')", peer)
	f.exec("INSERT INTO camp_people(kind,user_id,code,profile,departments) VALUES('staff',$1,'P002','{}','{GROUP}')", peer)
	f.call(peer, "DELETE", url, "", 403)
	f.exec("UPDATE camp_people SET departments='{ACTIVITY}' WHERE user_id=$1", peer)
	f.call(peer, "GET", "/scoreboard", "", 200)
	f.call(peer, "PATCH", url, `{"title":"Edited"}`, 200)
	f.call(peer, "DELETE", url, "", 204)
	f.call(f.admin, "GET", "/special-activities/"+item["id"].(string), "", 404)
}

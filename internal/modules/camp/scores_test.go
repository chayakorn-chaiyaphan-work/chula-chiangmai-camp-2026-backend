package camp

import (
	"fmt"
	"testing"
)

func TestScoreFlow(t *testing.T) {
	f := setup(t)
	path := "/admin/groups/" + f.group + "/score-adjustments"
	body := `{"reason":"test","expectedTotal":0,"delta":5}`
	f.call(f.participant, "POST", path, body, 403)
	row := f.call(f.admin, "POST", path, body, 201).(object)
	f.call(f.admin, "POST", path, body, 409)
	rev := "/admin/scores/" + row["id"].(string) + "/reverse"
	f.call(f.admin, "POST", rev, "", 201)
	f.call(f.admin, "POST", rev, "", 409)
	f.exec(`UPDATE camp_settings SET settings=settings||'{"scoresLocked":true}'`)
	f.call(f.admin, "POST", path, body, 423)
}

func TestScoreBatchOrderAndRollback(t *testing.T) {
	f := setup(t)
	const path = "/admin/score-batches"
	body := fmt.Sprintf(`{"entries":[{"groupId":"%s","points":7},{"groupId":"%s","points":-2}]}`, f.group, f.group)
	f.call(f.admin, "POST", path, body, 422)
	var activity string
	if err := f.pool.QueryRow(t.Context(), "INSERT INTO activities(name,starts_at,ends_at,created_by,status) VALUES('Test',now(),now()+interval '1 hour',$1,'published') RETURNING id::text", f.admin).Scan(&activity); err != nil {
		t.Fatal(err)
	}
	withActivity := func(data string) string { return `{"activityId":"` + activity + `",` + data[1:] }
	body = withActivity(body)
	scores := f.call(f.admin, "POST", path, body, 201).([]any)
	if len(scores) != 2 {
		t.Fatal(scores)
	}
	first, second := scores[0].(object), scores[1].(object)
	if first["points"] != float64(7) || second["points"] != float64(-2) || first["batchId"] == nil || first["batchId"] != second["batchId"] || first["source"] != "manual" {
		t.Fatal(scores)
	}
	invalid := fmt.Sprintf(`{"entries":[{"groupId":"%s","points":1},{"groupId":"%s","points":0}]}`, f.group, f.group)
	f.call(f.admin, "POST", path, withActivity(invalid), 422)
	var total int
	if err := f.pool.QueryRow(t.Context(), "SELECT sum(points) FROM score_events WHERE group_id=$1", f.group).Scan(&total); err != nil || total != 5 {
		t.Fatal(total, err)
	}
}

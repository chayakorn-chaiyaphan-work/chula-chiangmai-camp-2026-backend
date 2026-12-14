package camp

import "testing"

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

package camp

import "testing"

func TestAttendance(t *testing.T) {
	f := setup(t)
	f.call(f.admin, "POST", "/admin/checkin-rounds", `{"campDay":1,"label":"AM"}`, 201)
	path := "/admin/checkins"
	body := `{"code":"CC-AAAAA"}`
	row := f.call(f.admin, "POST", path, body, 201).(object)
	f.call(f.admin, "POST", path, body, 409)
	if f.call(f.admin, "GET", "/presence?type=participant", "", 200).(object)["summary"].(object)["in_camp"] != float64(1) {
		t.Fatal("checkin missing")
	}
	f.call(f.admin, "DELETE", path+"/"+row["id"].(string), "", 204)
	f.call(f.admin, "POST", path, body, 201)
}

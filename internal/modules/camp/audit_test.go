package camp

import "testing"

func TestAuditAndPreview(t *testing.T) {
	f := setup(t)
	f.call(f.admin, "GET", "/admin/reports/roster", "", 200)
	if len(f.call(f.admin, "GET", "/admin/audit?kind=export", "", 200).([]any)) != 1 {
		t.Fatal("missing export")
	}
	f.call(f.admin, "POST", "/admin/view-as", `{"userId":"`+f.participant+`"}`, 403)
	if len(f.call(f.admin, "GET", "/admin/checkin-rounds/current", "", 200).(object)) != 0 {
		t.Fatal("unexpected round")
	}
}

package camp

import "testing"

func TestDashboard(t *testing.T) {
	f := setup(t)
	f.call(f.admin, "GET", "/admin/dashboard", "", 200)
	f.call(f.admin, "GET", "/admin/search?q=Test", "", 200)
	f.call(f.participant, "GET", "/admin/dashboard", "", 403)
}

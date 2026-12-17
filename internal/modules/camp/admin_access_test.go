package camp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/google/uuid"
)

// Caddy strips /api before these requests reach Fiber.
func TestAdminRouteAccess(t *testing.T) {
	f := setup(t)
	staff := uuid.NewString()
	f.exec("INSERT INTO users(id,line_user_id,role) VALUES ($1,'test-staff','staff')", staff)
	check := func(path, token string, want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: session.CookieName, Value: token})
		}
		res, err := f.app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != want {
			t.Fatalf("%s expected %d, got %d", path, want, res.StatusCode)
		}
	}
	const dashboard = "/admin/dashboard"
	check(dashboard, "", 401)
	check(dashboard, "invalid", 401)
	check("/me", "", 401)
	for _, id := range []string{staff, f.participant} {
		f.call(id, "GET", dashboard, "", 403)
		f.call(id, "GET", "/admin/settings", "", 403)
		f.call(id, "PATCH", "/admin/settings", "{}", 403)
		f.call(id, "POST", "/admin/score-batches", "{}", 403)
	}
	f.call(staff, "GET", "/directory?type=all", "", 200)
	f.call(f.participant, "GET", "/directory?type=all", "", 403)
	token, _, err := f.tokens.Issue(uuid.MustParse(f.admin), 1)
	if err != nil {
		t.Fatal(err)
	}
	check(dashboard, token, 200)
	f.exec("UPDATE users SET role='staff' WHERE id=$1", f.admin)
	check(dashboard, token, 403)
	f.exec("UPDATE users SET is_active=false WHERE id=$1", f.admin)
	check(dashboard, token, 401)
}

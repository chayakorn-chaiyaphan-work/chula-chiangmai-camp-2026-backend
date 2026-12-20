package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

type fakeTokenParser struct {
	claims models.TokenClaims
	err    error
}

type previewUsers struct{ admin, target uuid.UUID }

func (u previewUsers) GetSession(_ context.Context, id uuid.UUID) (SessionUser, error) {
	role := models.RoleStaff
	if id == u.admin {
		role = models.RoleAdmin
	}
	return SessionUser{ID: id, Role: role, IsActive: true, SessionVersion: 1}, nil
}

func (u previewUsers) ListStaffRolesByUserID(_ context.Context, id uuid.UUID) ([]store.ListStaffRolesByUserIDRow, error) {
	if id != u.target {
		return nil, nil
	}
	return []store.ListStaffRolesByUserIDRow{{DepartmentCode: "WELFARE"}, {DepartmentCode: "GROUP"}}, nil
}

func TestViewAsScope(t *testing.T) {
	users := previewUsers{uuid.New(), uuid.New()}
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Use(response.WithClock(func() time.Time { return time.Unix(0, 0) }))
	app.Use(Authenticate(fakeTokenParser{claims: models.TokenClaims{UserID: users.admin, SessionVersion: 1, ViewAs: &users.target}}, users))
	show := func(c fiber.Ctx) error {
		p, _ := PrincipalFrom(c)
		return response.JSON(c, 200, p.UserID == users.target && p.ActorID == users.admin)
	}
	app.Get("/mentor", RequireDepartment(users, "GROUP"), show)
	app.Get("/manage", RequireDepartment(users, "ACTIVITY"), show)
	app.Get("/admin", RequireAdmin, show)
	app.Post("/write", show)
	app.Delete("/admin/view-as", RequireAdmin, func(c fiber.Ctx) error { return c.SendStatus(204) })
	for _, tc := range []struct {
		method, path string
		status       int
		code         string
	}{
		{"GET", "/mentor", 401, "UNAUTHENTICATED"}, {"GET", "/manage", 401, "UNAUTHENTICATED"}, {"GET", "/admin", 401, "UNAUTHENTICATED"},
		{"POST", "/write", 401, "UNAUTHENTICATED"}, {"DELETE", "/admin/view-as", 204, ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.AddCookie(&http.Cookie{Name: session.CookieName, Value: "session"})
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != tc.status {
			t.Fatalf("%s: got %d", tc.path, res.StatusCode)
		}
		if tc.status == 204 {
			continue
		}
		var body struct {
			Data  bool
			Meta  struct{ ServerTime string }
			Error struct{ Code string }
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Error.Code != tc.code || (tc.status == 200 && (!body.Data || body.Meta.ServerTime != "1970-01-01T00:00:00Z")) {
			t.Fatalf("%s: %+v", tc.path, body)
		}
	}
}

func (f fakeTokenParser) Parse(string) (models.TokenClaims, error) { return f.claims, f.err }

type fakeUserReader struct {
	user SessionUser
	err  error
}

func (f fakeUserReader) GetSession(context.Context, uuid.UUID) (SessionUser, error) {
	return f.user, f.err
}

func TestAuthenticateRejectsStaleSession(t *testing.T) {
	userID := uuid.New()
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Use(Authenticate(
		fakeTokenParser{claims: models.TokenClaims{UserID: userID, SessionVersion: 1}},
		fakeUserReader{user: SessionUser{ID: userID, Role: models.RoleParticipant, IsActive: true, SessionVersion: 2}},
	))
	app.Get("/protected", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.AddCookie(&http.Cookie{Name: session.CookieName, Value: "token"})
	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if result.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", result.StatusCode)
	}
}

func TestAuthenticateRejectsBearerHeaderWithoutSessionCookie(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Use(Authenticate(fakeTokenParser{}, fakeUserReader{}))
	app.Get("/protected", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer exposed-token")
	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if result.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", result.StatusCode)
	}
}

func TestRequireAdmin(t *testing.T) {
	tests := []struct {
		name string
		role string
		want int
	}{
		{name: "participant", role: models.RoleParticipant, want: http.StatusForbidden},
		{name: "staff", role: models.RoleStaff, want: http.StatusForbidden},
		{name: "admin", role: models.RoleAdmin, want: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
			app.Use(func(c fiber.Ctx) error {
				c.Locals(principalKey, &models.Principal{UserID: uuid.New(), Role: test.role})
				return c.Next()
			})
			app.Get("/admin", RequireAdmin, func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })
			result, err := app.Test(httptest.NewRequest(http.MethodGet, "/admin", nil))
			if err != nil {
				t.Fatalf("app.Test() error = %v", err)
			}
			if result.StatusCode != test.want {
				t.Fatalf("status = %d, want %d", result.StatusCode, test.want)
			}
		})
	}
}

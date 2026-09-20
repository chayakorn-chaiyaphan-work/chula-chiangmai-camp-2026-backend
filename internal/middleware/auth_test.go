package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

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

func (f fakeTokenParser) Parse(string) (models.TokenClaims, error) { return f.claims, f.err }

type fakeUserReader struct {
	user store.User
	err  error
}

func (f fakeUserReader) GetUserByID(context.Context, uuid.UUID) (store.User, error) {
	return f.user, f.err
}

func TestAuthenticateRejectsStaleSession(t *testing.T) {
	userID := uuid.New()
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Use(Authenticate(
		fakeTokenParser{claims: models.TokenClaims{UserID: userID, SessionVersion: 1}},
		fakeUserReader{user: store.User{ID: userID, Role: models.RoleParticipant, IsActive: true, SessionVersion: 2}},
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

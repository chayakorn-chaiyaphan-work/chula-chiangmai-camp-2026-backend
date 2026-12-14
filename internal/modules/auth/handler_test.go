package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

type fakeHandlerService struct {
	loginResult LoginResult
	loginErr    error
	loggedOut   uuid.UUID
}

func (f *fakeHandlerService) Login(context.Context, string) (LoginResult, error) {
	return f.loginResult, f.loginErr
}

func (f *fakeHandlerService) Logout(_ context.Context, id uuid.UUID) error {
	f.loggedOut = id
	return nil
}

type sessionUser struct{ user store.User }

func (u sessionUser) GetUserByID(context.Context, uuid.UUID) (store.User, error) { return u.user, nil }

func TestLogoutContract(t *testing.T) {
	service := &fakeHandlerService{}
	handler := NewHandler(service, session.NewCookieManager(true))
	tokens := NewTokenManager([]byte("test signing key"), time.Hour)
	id := uuid.New()
	token, _, err := tokens.Issue(id, 1)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Post("/auth/logout", middleware.Authenticate(tokens, sessionUser{store.User{ID: id, IsActive: true, SessionVersion: 1}}), handler.Logout)
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: session.CookieName, Value: token})
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || len(body) != 0 || res.StatusCode != 204 || service.loggedOut != id || len(res.Cookies()) != 1 || res.Cookies()[0].Value != "" {
		t.Fatalf("logout: status=%d body=%s error=%v", res.StatusCode, body, err)
	}
}

func TestLineLoginSetsHTTPOnlyCookieWithoutReturningToken(t *testing.T) {
	secretToken := "secret-session-token"
	service := &fakeHandlerService{loginResult: LoginResult{
		SessionToken: secretToken,
		ExpiresAt:    time.Now().Add(time.Hour),
		User: UserView{
			ID: uuid.New(), DisplayName: "Tester", PictureURL: "https://example.com/picture", Role: "participant",
		},
	}}
	handler := NewHandler(service, session.NewCookieManager(true))
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Post("/auth/line", handler.LineLogin)

	body, _ := json.Marshal(map[string]string{"idToken": "line-id-token"})
	request := httptest.NewRequest(http.MethodPost, "/auth/line", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer result.Body.Close()
	if result.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", result.StatusCode)
	}
	responseBody, err := io.ReadAll(result.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	var envelope struct {
		Meta struct{ ServerTime time.Time }
		Data LoginResult
	}
	if err := json.Unmarshal(responseBody, &envelope); err != nil || envelope.Meta.ServerTime.IsZero() || envelope.Data.User.ID != service.loginResult.User.ID {
		t.Fatalf("login envelope: %s", responseBody)
	}
	for _, forbidden := range []string{secretToken, "accessToken", "sessionToken", "tokenType"} {
		if strings.Contains(string(responseBody), forbidden) {
			t.Fatalf("response unexpectedly contains %q", forbidden)
		}
	}
	cookies := result.Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %d, want 1", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != session.CookieName || cookie.Value != secretToken {
		t.Fatalf("session cookie = %#v", cookie)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
		t.Fatalf("insecure session cookie attributes: %#v", cookie)
	}
	if result.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", result.Header.Get("Cache-Control"))
	}
}

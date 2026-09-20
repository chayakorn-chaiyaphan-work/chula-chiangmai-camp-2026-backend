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

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

type fakeHandlerService struct {
	loginResult LoginResult
	loginErr    error
}

func (f *fakeHandlerService) Login(context.Context, string) (LoginResult, error) {
	return f.loginResult, f.loginErr
}

func (f *fakeHandlerService) Logout(context.Context, uuid.UUID) error { return nil }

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

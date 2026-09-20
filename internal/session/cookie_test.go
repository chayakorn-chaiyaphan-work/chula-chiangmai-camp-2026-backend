package session

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestTokenReadsOnlySessionCookie(t *testing.T) {
	app := fiber.New()
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString(Token(c))
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Authorization", "Bearer header-token")
	request.AddCookie(&http.Cookie{Name: CookieName, Value: "cookie-token"})

	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer result.Body.Close()
	buffer, err := io.ReadAll(result.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if string(buffer) != "cookie-token" {
		t.Fatalf("token = %q", buffer)
	}
}

func TestClearExpiresSessionCookie(t *testing.T) {
	manager := NewCookieManager(true)
	app := fiber.New()
	app.Post("/logout", func(c fiber.Ctx) error {
		manager.Clear(c)
		return c.SendStatus(fiber.StatusNoContent)
	})
	result, err := app.Test(httptest.NewRequest(http.MethodPost, "/logout", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	cookies := result.Cookies()
	if len(cookies) != 1 || cookies[0].Name != CookieName || cookies[0].MaxAge >= 0 {
		t.Fatalf("cleared cookie = %#v", cookies)
	}
	if cookies[0].Expires.After(time.Now()) {
		t.Fatalf("cookie expiration = %v, want past", cookies[0].Expires)
	}
}

package liffdev

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestPageRendersLIFFFlow(t *testing.T) {
	handler, err := NewHandler("1234567890-AbCdEfGh")
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}
	app := fiber.New()
	app.Get("/dev/liff", handler.Page)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/dev/liff", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	page := string(body)
	for _, expected := range []string{
		"1234567890-AbCdEfGh", "liff.getIDToken()", `fetch("/auth/line"`, `fetch("/me"`,
		`credentials: "include"`,
	} {
		if !strings.Contains(page, expected) {
			t.Fatalf("page does not contain %q", expected)
		}
	}
	for _, forbidden := range []string{"backendToken", "Authorization", "accessToken", "clipboard"} {
		if strings.Contains(page, forbidden) {
			t.Fatalf("page unexpectedly contains %q", forbidden)
		}
	}
	if response.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", response.Header.Get("Cache-Control"))
	}
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

func TestRequireTrustedOrigin(t *testing.T) {
	tests := []struct {
		name      string
		method    string
		origin    string
		fetchSite string
		want      int
	}{
		{name: "same origin", method: http.MethodPost, origin: "https://api.example.com", want: http.StatusNoContent},
		{name: "configured frontend", method: http.MethodPost, origin: "https://app.example.com", want: http.StatusNoContent},
		{name: "untrusted origin", method: http.MethodPost, origin: "https://evil.example", want: http.StatusForbidden},
		{name: "cross site without origin", method: http.MethodPost, fetchSite: "cross-site", want: http.StatusForbidden},
		{name: "non browser client", method: http.MethodPost, want: http.StatusNoContent},
		{name: "safe method", method: http.MethodGet, origin: "https://evil.example", want: http.StatusNoContent},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
			app.Use(RequireTrustedOrigin([]string{"https://app.example.com"}))
			app.Add([]string{test.method}, "/resource", func(c fiber.Ctx) error {
				return c.SendStatus(fiber.StatusNoContent)
			})

			request := httptest.NewRequest(test.method, "https://api.example.com/resource", nil)
			if test.origin != "" {
				request.Header.Set("Origin", test.origin)
			}
			if test.fetchSite != "" {
				request.Header.Set("Sec-Fetch-Site", test.fetchSite)
			}
			result, err := app.Test(request)
			if err != nil {
				t.Fatalf("app.Test() error = %v", err)
			}
			if result.StatusCode != test.want {
				t.Fatalf("status = %d, want %d", result.StatusCode, test.want)
			}
		})
	}
}

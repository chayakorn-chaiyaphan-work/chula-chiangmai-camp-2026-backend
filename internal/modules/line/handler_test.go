package line

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

func TestWebhookSignatureBoundary(t *testing.T) {
	handler := NewWebhookHandler("secret", zerolog.Nop())
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Post("/line/webhook", handler.Handle)
	body := []byte(`{"destination":"bot","events":[]}`)

	valid := httptest.NewRequest(http.MethodPost, "/line/webhook", bytes.NewReader(body))
	valid.Header.Set("Content-Type", "application/json")
	valid.Header.Set("X-Line-Signature", testSignature("secret", body))
	validResponse, err := app.Test(valid)
	if err != nil {
		t.Fatalf("valid app.Test() error = %v", err)
	}
	if validResponse.StatusCode != http.StatusOK {
		t.Fatalf("valid status = %d", validResponse.StatusCode)
	}

	invalid := httptest.NewRequest(http.MethodPost, "/line/webhook", bytes.NewReader(body))
	invalid.Header.Set("X-Line-Signature", testSignature("wrong", body))
	invalidResponse, err := app.Test(invalid)
	if err != nil {
		t.Fatalf("invalid app.Test() error = %v", err)
	}
	if invalidResponse.StatusCode != http.StatusUnauthorized {
		t.Fatalf("invalid status = %d", invalidResponse.StatusCode)
	}
}

func testSignature(secret string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

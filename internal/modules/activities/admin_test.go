package activities

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

func TestDecodeActivityInputValidatesTimeRangeAndStatus(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: response.ErrorHandler})
	app.Post("/activity", func(c fiber.Ctx) error {
		_, err := decodeActivityInput(c)
		return err
	})

	start := time.Now().UTC()
	body, err := json.Marshal(ActivityInput{
		Name: "Opening", StartsAt: start, EndsAt: start.Add(-time.Minute), Status: "unknown",
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/activity", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer result.Body.Close()
	if result.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", result.StatusCode)
	}

	var envelope struct {
		Error struct {
			Details map[string]string `json:"details"`
		} `json:"error"`
	}
	if err := json.NewDecoder(result.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if envelope.Error.Details["endsAt"] == "" || envelope.Error.Details["status"] == "" {
		t.Fatalf("validation details = %#v", envelope.Error.Details)
	}
}

func TestDecodeActivityInputNormalizesText(t *testing.T) {
	app := fiber.New()
	var decoded ActivityInput
	app.Post("/activity", func(c fiber.Ctx) error {
		input, err := decodeActivityInput(c)
		decoded = input
		return err
	})

	start := time.Now().UTC().Truncate(time.Second)
	body, err := json.Marshal(ActivityInput{
		Name: "  Opening  ", Description: "  Welcome  ", Location: "  Hall  ",
		StartsAt: start, EndsAt: start.Add(time.Hour), Status: " PUBLISHED ",
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/activity", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	result, err := app.Test(request)
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	defer result.Body.Close()
	if result.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", result.StatusCode)
	}
	if decoded.Name != "Opening" || decoded.Description != "Welcome" || decoded.Location != "Hall" || decoded.Status != "published" {
		t.Fatalf("decoded input = %#v", decoded)
	}
}

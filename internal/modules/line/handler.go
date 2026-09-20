package line

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type WebhookHandler struct {
	channelSecret string
	log           zerolog.Logger
}

func NewWebhookHandler(channelSecret string, log zerolog.Logger) *WebhookHandler {
	return &WebhookHandler{channelSecret: channelSecret, log: log}
}

type webhookPayload struct {
	Destination string            `json:"destination"`
	Events      []json.RawMessage `json:"events"`
}

func (h *WebhookHandler) Handle(c fiber.Ctx) error {
	body := c.Body()
	if !VerifySignature(h.channelSecret, body, c.Get("X-Line-Signature")) {
		return response.Unauthorized("invalid LINE webhook signature")
	}

	var payload webhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return response.Validation(fiber.Map{"body": "invalid webhook payload"})
	}
	h.log.Info().Str("request_id", middleware.GetRequestID(c)).Int("event_count", len(payload.Events)).Msg("LINE webhook accepted")
	return c.SendStatus(fiber.StatusOK)
}

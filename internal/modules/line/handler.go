package line

import (
	"context"
	"encoding/json"

	"github.com/gofiber/fiber/v3"
	"github.com/rs/zerolog"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type WebhookHandler struct {
	RefreshMenus  func(context.Context, []string) error
	channelSecret string
	log           zerolog.Logger
}

func NewWebhookHandler(channelSecret string, log zerolog.Logger) *WebhookHandler {
	return &WebhookHandler{channelSecret: channelSecret, log: log}
}

type webhookPayload struct {
	Destination string `json:"destination"`
	Events      []struct {
		Type   string `json:"type"`
		Source struct {
			UserID string `json:"userId"`
		} `json:"source"`
	} `json:"events"`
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
	if h.RefreshMenus != nil {
		var subjects []string
		for _, event := range payload.Events {
			if event.Type == "follow" && subjectID.MatchString(event.Source.UserID) {
				subjects = append(subjects, event.Source.UserID)
			}
		}
		if len(subjects) > 0 {
			if err := h.RefreshMenus(c.Context(), subjects); err != nil {
				return response.Internal(err)
			}
		}
	}
	h.log.Info().Str("request_id", middleware.GetRequestID(c)).Int("event_count", len(payload.Events)).Msg("LINE webhook accepted")
	return c.SendStatus(fiber.StatusOK)
}

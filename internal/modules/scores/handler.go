package scores

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Scoreboard(c fiber.Ctx) error {
	rows, err := h.service.List(c.Context())
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *Handler) ListAdmin(c fiber.Ctx) error {
	rows, err := h.service.ListAdmin(c.Context())
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *Handler) Add(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	var request struct {
		GroupID    string  `json:"groupId"`
		Points     int32   `json:"points"`
		Reason     string  `json:"reason"`
		ActivityID *string `json:"activityId"`
		ReversalOf *string `json:"reversalOf"`
	}
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	groupID, err := uuid.Parse(strings.TrimSpace(request.GroupID))
	if err != nil {
		return response.Validation(fiber.Map{"groupId": "must be a valid UUID"})
	}
	request.Reason = strings.TrimSpace(request.Reason)
	fields := fiber.Map{}
	if request.Points == 0 || request.Points < -1_000_000 || request.Points > 1_000_000 {
		fields["points"] = "must be non-zero and between -1000000 and 1000000"
	}
	if request.Reason == "" || len([]rune(request.Reason)) > 500 {
		fields["reason"] = "is required and must be at most 500 characters"
	}
	activityID, ok := optionalUUID(request.ActivityID)
	if !ok {
		fields["activityId"] = "must be a valid UUID"
	}
	reversalOf, ok := optionalUUID(request.ReversalOf)
	if !ok {
		fields["reversalOf"] = "must be a valid UUID"
	}
	if len(fields) > 0 {
		return response.Validation(fields)
	}
	event, err := h.service.Add(c.Context(), principal.UserID, store.CreateScoreEventParams{
		GroupID: groupID, Points: request.Points, Reason: request.Reason, ActivityID: activityID,
		CreatedBy: principal.UserID, ReversalOf: reversalOf,
	}, models.AuditContext{RequestID: middleware.GetRequestID(c), IPAddress: c.IP()})
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusCreated, event)
}

func optionalUUID(raw *string) (*uuid.UUID, bool) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, true
	}
	id, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil {
		return nil, false
	}
	return &id, true
}

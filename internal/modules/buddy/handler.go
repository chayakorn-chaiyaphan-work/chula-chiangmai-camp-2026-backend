package buddy

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) MyBuddy(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	buddy, err := h.service.MyBuddy(c.Context(), principal.UserID, principal.Role)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, buddy)
}

func (h *Handler) ListGenerations(c fiber.Ctx) error {
	rows, err := h.service.ListGenerations(c.Context())
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *Handler) Generate(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	var request struct {
		Scope string `json:"scope"`
	}
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	request.Scope = strings.ToLower(strings.TrimSpace(request.Scope))
	if request.Scope != models.BuddyScopeParticipant && request.Scope != models.BuddyScopeStaff {
		return response.Validation(fiber.Map{"scope": "must be participant or staff"})
	}
	result, err := h.service.Generate(c.Context(), principal.UserID, request.Scope, models.AuditContext{
		RequestID: middleware.GetRequestID(c), IPAddress: c.IP(),
	})
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusCreated, result)
}

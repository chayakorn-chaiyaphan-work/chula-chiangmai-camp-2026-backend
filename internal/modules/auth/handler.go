package auth

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

type handlerService interface {
	Login(ctx context.Context, idToken string) (LoginResult, error)
	Logout(ctx context.Context, userID uuid.UUID) error
}

type Handler struct {
	service handlerService
	cookies *session.CookieManager
}

func NewHandler(service handlerService, cookies *session.CookieManager) *Handler {
	return &Handler{service: service, cookies: cookies}
}

func (h *Handler) LineLogin(c fiber.Ctx) error {
	var request struct {
		IDToken string `json:"idToken"`
	}
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	request.IDToken = strings.TrimSpace(request.IDToken)
	if request.IDToken == "" || len(request.IDToken) > 8192 {
		return response.Validation(fiber.Map{"idToken": "is required and must be at most 8192 characters"})
	}
	result, err := h.service.Login(c.Context(), request.IDToken)
	if err != nil {
		return err
	}
	h.cookies.Set(c, result.SessionToken, result.ExpiresAt)
	return response.JSON(c, fiber.StatusOK, result)
}

func (h *Handler) Logout(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return response.Unauthorized("authentication required")
	}
	if err := h.service.Logout(c.Context(), principal.UserID); err != nil {
		return err
	}
	h.cookies.Clear(c)
	return c.SendStatus(fiber.StatusNoContent)
}

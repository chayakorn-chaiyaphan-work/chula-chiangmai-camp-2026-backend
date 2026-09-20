package activities

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type activityStore interface {
	ListPublishedActivities(ctx context.Context) ([]store.Activity, error)
}

type Handler struct{ store activityStore }

func NewHandler(store activityStore) *Handler { return &Handler{store: store} }

func (h *Handler) List(c fiber.Ctx) error {
	rows, err := h.store.ListPublishedActivities(c.Context())
	if err != nil {
		return response.Internal(fmt.Errorf("list activities: %w", err))
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

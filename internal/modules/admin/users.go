package admin

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type adminUserStore interface {
	ListUsersForAdmin(ctx context.Context) ([]store.ListUsersForAdminRow, error)
}

type UserHandler struct{ store adminUserStore }

func NewUserHandler(store adminUserStore) *UserHandler { return &UserHandler{store: store} }

func (h *UserHandler) List(c fiber.Ctx) error {
	rows, err := h.store.ListUsersForAdmin(c.Context())
	if err != nil {
		return response.Internal(fmt.Errorf("list users for admin: %w", err))
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

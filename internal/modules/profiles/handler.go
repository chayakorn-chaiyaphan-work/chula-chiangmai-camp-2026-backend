package profiles

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Handler struct{ queries *store.Queries }

func NewHandler(queries *store.Queries) *Handler { return &Handler{queries: queries} }

// Get returns one full camp profile. Participants can only retrieve a profile
// through a query scoped to their own group; staff and admins can retrieve any
// active camp profile.
func (h *Handler) Get(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return response.Unauthorized("authentication required")
	}
	targetID, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil {
		return response.Validation(fiber.Map{"id": "must be a valid UUID"})
	}

	var person PersonView
	switch principal.Role {
	case models.RoleParticipant:
		membership, err := h.queries.GetGroupMembershipForUser(c.Context(), principal.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NotFound("CAMP_PROFILE_NOT_FOUND", "camp profile not found")
		}
		if err != nil {
			return response.Internal(fmt.Errorf("load viewer group for profile access: %w", err))
		}
		row, err := h.queries.GetCampProfileByGroupAndUserID(c.Context(), store.GetCampProfileByGroupAndUserIDParams{
			ID: targetID, GroupID: membership.GroupID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NotFound("CAMP_PROFILE_NOT_FOUND", "camp profile not found")
		}
		if err != nil {
			return response.Internal(fmt.Errorf("load group profile: %w", err))
		}
		person = FromGroupProfileRow(row)
	case models.RoleStaff, models.RoleAdmin:
		row, err := h.queries.GetCampProfileByUserID(c.Context(), targetID)
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NotFound("CAMP_PROFILE_NOT_FOUND", "camp profile not found")
		}
		if err != nil {
			return response.Internal(fmt.Errorf("load camp profile: %w", err))
		}
		person = FromProfileRow(row)
	default:
		return response.Forbidden("profile access is not available for this role")
	}

	return response.JSON(c, fiber.StatusOK, person)
}

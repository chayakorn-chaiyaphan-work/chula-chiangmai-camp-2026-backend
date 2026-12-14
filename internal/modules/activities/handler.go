package activities

import (
	"context"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type activityStore interface {
	ListPublishedActivities(ctx context.Context) ([]store.Activity, error)
	GetActivityByID(ctx context.Context, id uuid.UUID) (store.Activity, error)
	GetGroupMembershipForUser(ctx context.Context, userID uuid.UUID) (store.GetGroupMembershipForUserRow, error)
	CreateActivityCheckin(ctx context.Context, arg store.CreateActivityCheckinParams) (store.ActivityCheckin, error)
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

func (h *Handler) CheckIn(c fiber.Ctx) error {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		return response.Unauthorized("authentication required")
	}
	activityID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Validation(fiber.Map{"id": "must be a valid UUID"})
	}
	activity, err := h.store.GetActivityByID(c.Context(), activityID)
	if errors.Is(err, pgx.ErrNoRows) {
		return response.NotFound("ACTIVITY_NOT_FOUND", "activity not found")
	}
	if err != nil {
		return response.Internal(fmt.Errorf("load activity for check-in: %w", err))
	}
	now := response.ServerTime(c)
	if activity.Status != "published" || now.Before(activity.StartsAt) || !now.Before(activity.EndsAt) {
		return response.Unprocessable("ACTIVITY_NOT_OPEN", "activity is not open for check-in")
	}

	membership, err := h.store.GetGroupMembershipForUser(c.Context(), principal.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return response.Forbidden("group membership required to check in")
	}
	if err != nil {
		return response.Internal(fmt.Errorf("load check-in group membership: %w", err))
	}
	checkin, err := h.store.CreateActivityCheckin(c.Context(), store.CreateActivityCheckinParams{
		ActivityID: activityID, UserID: principal.UserID, GroupID: membership.GroupID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.Forbidden("group membership is required to check in")
		}
		if database.IsUniqueViolation(err) {
			return response.Conflict("ACTIVITY_ALREADY_CHECKED_IN", "user has already checked in to this activity", err)
		}
		return response.Internal(fmt.Errorf("create activity check-in: %w", err))
	}
	return response.JSON(c, fiber.StatusCreated, checkin)
}

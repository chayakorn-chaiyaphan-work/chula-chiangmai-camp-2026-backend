package auth

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type ProfileHandler struct{ queries *store.Queries }

type ProfileView struct {
	User        UserView                          `json:"user"`
	Participant *store.Participant                `json:"participant"`
	StaffRoles  []store.ListStaffRolesByUserIDRow `json:"staffRoles"`
	Group       *GroupSummary                     `json:"group"`
}

type GroupSummary struct {
	ID         string `json:"id"`
	Code       string `json:"code"`
	Name       string `json:"name"`
	MemberType string `json:"memberType"`
}

func NewProfileHandler(queries *store.Queries) *ProfileHandler {
	return &ProfileHandler{queries: queries}
}

func (h *ProfileHandler) Me(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	user, err := h.queries.GetUserByID(c.Context(), principal.UserID)
	if err != nil {
		return response.Internal(fmt.Errorf("load current user: %w", err))
	}
	view := ProfileView{
		User:       UserView{ID: user.ID, DisplayName: user.DisplayName, PictureURL: user.PictureUrl, Role: user.Role},
		StaffRoles: []store.ListStaffRolesByUserIDRow{},
	}
	participant, err := h.queries.GetParticipantByUserID(c.Context(), user.ID)
	if err == nil {
		view.Participant = &participant
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return response.Internal(fmt.Errorf("load participant profile: %w", err))
	}
	roles, err := h.queries.ListStaffRolesByUserID(c.Context(), user.ID)
	if err != nil {
		return response.Internal(fmt.Errorf("load staff roles: %w", err))
	}
	view.StaffRoles = roles
	membership, err := h.queries.GetGroupMembershipForUser(c.Context(), user.ID)
	if err == nil {
		view.Group = &GroupSummary{
			ID: membership.GroupID.String(), Code: membership.GroupCode,
			Name: membership.GroupName, MemberType: membership.MemberType,
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return response.Internal(fmt.Errorf("load current group: %w", err))
	}
	return response.JSON(c, fiber.StatusOK, view)
}

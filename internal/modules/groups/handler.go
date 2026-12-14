package groups

import (
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) MyGroup(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	group, err := h.service.MyGroup(c.Context(), principal.UserID)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, group)
}

func (h *Handler) MyGroupProfiles(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	profiles, err := h.service.MyGroupProfiles(c.Context(), principal.UserID)
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, profiles)
}

func (h *Handler) ListAdmin(c fiber.Ctx) error {
	rows, err := h.service.ListAdmin(c.Context())
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *Handler) Create(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	var request struct {
		Code        string `json:"code"`
		Name        string `json:"name"`
		Color       string `json:"color"`
		Description string `json:"description"`
	}
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	request.Code = strings.ToUpper(strings.TrimSpace(request.Code))
	request.Name = strings.TrimSpace(request.Name)
	request.Color = strings.TrimSpace(request.Color)
	request.Description = strings.TrimSpace(request.Description)
	fields := fiber.Map{}
	if request.Code == "" || len(request.Code) > 50 {
		fields["code"] = "is required and must be at most 50 characters"
	}
	if request.Name == "" || len([]rune(request.Name)) > 255 {
		fields["name"] = "is required and must be at most 255 characters"
	}
	if len(request.Color) > 50 {
		fields["color"] = "must be at most 50 characters"
	}
	if len([]rune(request.Description)) > 2000 {
		fields["description"] = "must be at most 2000 characters"
	}
	if len(fields) > 0 {
		return response.Validation(fields)
	}
	group, err := h.service.Create(c.Context(), principal.UserID, CreateInput(request), middleware.AuditContext(c))
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusCreated, group)
}

func (h *Handler) Assign(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	var request struct {
		GroupID string   `json:"groupId"`
		UserIDs []string `json:"userIds"`
	}
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	groupID, err := uuid.Parse(strings.TrimSpace(request.GroupID))
	if err != nil {
		return response.Validation(fiber.Map{"groupId": "must be a valid UUID"})
	}
	if len(request.UserIDs) == 0 || len(request.UserIDs) > 500 {
		return response.Validation(fiber.Map{"userIds": "must contain between 1 and 500 users"})
	}
	userIDs := make([]uuid.UUID, 0, len(request.UserIDs))
	seen := make(map[uuid.UUID]struct{}, len(request.UserIDs))
	for _, raw := range request.UserIDs {
		id, parseErr := uuid.Parse(strings.TrimSpace(raw))
		if parseErr != nil {
			return response.Validation(fiber.Map{"userIds": "must contain valid UUIDs"})
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		userIDs = append(userIDs, id)
	}
	members, err := h.service.Assign(c.Context(), principal.UserID, groupID, userIDs, middleware.AuditContext(c))
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, members)
}

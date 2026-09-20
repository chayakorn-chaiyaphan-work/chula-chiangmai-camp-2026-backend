package activities

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *store.Queries
}

type ActivityInput struct {
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	Status      string    `json:"status"`
}

func NewService(pool *pgxpool.Pool, queries *store.Queries) *Service {
	return &Service{pool: pool, queries: queries}
}

func (s *Service) List(ctx context.Context) ([]store.Activity, error) {
	rows, err := s.queries.ListAllActivities(ctx)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list activities for admin: %w", err))
	}
	return rows, nil
}

func (s *Service) Create(ctx context.Context, actor uuid.UUID, input ActivityInput, audit models.AuditContext) (store.Activity, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("begin activity transaction: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.queries.WithTx(tx)
	activity, err := q.CreateActivity(ctx, store.CreateActivityParams{
		Name: input.Name, Description: input.Description, Location: input.Location,
		StartsAt: input.StartsAt, EndsAt: input.EndsAt, Status: input.Status, CreatedBy: &actor,
	})
	if err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("create activity: %w", err))
	}
	if err := database.RecordAudit(ctx, q, actor, "activity.create", "activity", &activity.ID, nil, activity, audit); err != nil {
		return store.Activity{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("commit activity transaction: %w", err))
	}
	return activity, nil
}

func (s *Service) Update(ctx context.Context, actor, id uuid.UUID, input ActivityInput, audit models.AuditContext) (store.Activity, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("begin activity update: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.queries.WithTx(tx)
	previous, err := q.GetActivityByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Activity{}, response.NotFound("ACTIVITY_NOT_FOUND", "activity not found")
	}
	if err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("load activity: %w", err))
	}
	activity, err := q.UpdateActivity(ctx, store.UpdateActivityParams{
		ID: id, Name: input.Name, Description: input.Description, Location: input.Location,
		StartsAt: input.StartsAt, EndsAt: input.EndsAt, Status: input.Status,
	})
	if err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("update activity: %w", err))
	}
	if err := database.RecordAudit(ctx, q, actor, "activity.update", "activity", &activity.ID, previous, activity, audit); err != nil {
		return store.Activity{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.Activity{}, response.Internal(fmt.Errorf("commit activity update: %w", err))
	}
	return activity, nil
}

type AdminHandler struct{ service *Service }

func NewAdminHandler(service *Service) *AdminHandler { return &AdminHandler{service: service} }

func (h *AdminHandler) List(c fiber.Ctx) error {
	rows, err := h.service.List(c.Context())
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *AdminHandler) Create(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	input, validationErr := decodeActivityInput(c)
	if validationErr != nil {
		return validationErr
	}
	activity, err := h.service.Create(c.Context(), principal.UserID, input, activityAuditContext(c))
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusCreated, activity)
}

func (h *AdminHandler) Update(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Validation(fiber.Map{"id": "must be a valid UUID"})
	}
	input, validationErr := decodeActivityInput(c)
	if validationErr != nil {
		return validationErr
	}
	activity, err := h.service.Update(c.Context(), principal.UserID, id, input, activityAuditContext(c))
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, activity)
}

func decodeActivityInput(c fiber.Ctx) (ActivityInput, error) {
	var input ActivityInput
	if err := response.DecodeJSON(c, &input); err != nil {
		return ActivityInput{}, err
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.Location = strings.TrimSpace(input.Location)
	input.Status = strings.ToLower(strings.TrimSpace(input.Status))
	fields := fiber.Map{}
	if input.Name == "" || len([]rune(input.Name)) > 255 {
		fields["name"] = "is required and must be at most 255 characters"
	}
	if len([]rune(input.Description)) > 2000 {
		fields["description"] = "must be at most 2000 characters"
	}
	if len([]rune(input.Location)) > 255 {
		fields["location"] = "must be at most 255 characters"
	}
	if input.StartsAt.IsZero() {
		fields["startsAt"] = "is required"
	}
	if input.EndsAt.IsZero() || !input.EndsAt.After(input.StartsAt) {
		fields["endsAt"] = "must be after startsAt"
	}
	if input.Status != "draft" && input.Status != "published" && input.Status != "cancelled" {
		fields["status"] = "must be draft, published, or cancelled"
	}
	if len(fields) > 0 {
		return ActivityInput{}, response.Validation(fields)
	}
	return input, nil
}

func activityAuditContext(c fiber.Ctx) models.AuditContext {
	return models.AuditContext{RequestID: middleware.GetRequestID(c), IPAddress: c.IP()}
}

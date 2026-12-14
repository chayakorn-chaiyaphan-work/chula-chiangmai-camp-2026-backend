package staff

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	commonprofiles "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/profiles"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type ProfileHandler struct {
	pool    *pgxpool.Pool
	queries *store.Queries
}

type ContactChannel struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

type profileRequest struct {
	ContactChannels     []ContactChannel `json:"contactChannels"`
	FoodAllergies       string           `json:"foodAllergies"`
	DietaryRequirements string           `json:"dietaryRequirements"`
	Religion            string           `json:"religion"`
	OtherInformation    string           `json:"otherInformation"`
}

func NewProfileHandler(pool *pgxpool.Pool, queries *store.Queries) *ProfileHandler {
	return &ProfileHandler{pool: pool, queries: queries}
}

func (h *ProfileHandler) List(c fiber.Ctx) error {
	return h.Directory(c)
}

func (h *ProfileHandler) Directory(c fiber.Ctx) error {
	rows, err := h.queries.ListCampProfileSummaries(c.Context())
	if err != nil {
		return response.Internal(fmt.Errorf("list camp profile summaries: %w", err))
	}
	items := make([]commonprofiles.PersonSummary, 0, len(rows))
	for _, row := range rows {
		items = append(items, commonprofiles.FromDirectorySummaryRow(row))
	}
	return response.JSON(c, fiber.StatusOK, commonprofiles.DirectoryResult{Items: items})
}

func (h *ProfileHandler) Update(c fiber.Ctx) error {
	actor, ok := middleware.PrincipalFrom(c)
	if !ok {
		return response.Unauthorized("authentication required")
	}
	userID, err := uuid.Parse(strings.TrimSpace(c.Params("id")))
	if err != nil {
		return response.Validation(fiber.Map{"id": "must be a valid UUID"})
	}
	var request profileRequest
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	request.normalize()
	if fields := request.validate(); len(fields) > 0 {
		return response.Validation(fields)
	}
	channels, err := json.Marshal(request.ContactChannels)
	if err != nil {
		return response.Internal(fmt.Errorf("encode staff contact channels: %w", err))
	}
	profile, err := h.save(c.Context(), actor.UserID, userID, request, channels, middleware.AuditContext(c))
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusOK, commonprofiles.FromStaffProfile(profile))
}

func (h *ProfileHandler) save(
	ctx context.Context,
	actorID, userID uuid.UUID,
	request profileRequest,
	channels json.RawMessage,
	audit models.AuditContext,
) (store.StaffProfile, error) {
	target, err := h.queries.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.StaffProfile{}, response.NotFound("USER_NOT_FOUND", "user not found")
	}
	if err != nil {
		return store.StaffProfile{}, response.Internal(fmt.Errorf("load staff profile owner: %w", err))
	}
	if !target.IsActive || (target.Role != models.RoleStaff && target.Role != models.RoleAdmin) {
		return store.StaffProfile{}, response.Unprocessable("USER_NOT_ELIGIBLE", "profile owner must be an active staff or admin user")
	}

	tx, err := h.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return store.StaffProfile{}, response.Internal(fmt.Errorf("begin staff profile update: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := h.queries.WithTx(tx)
	_, previousErr := q.GetStaffProfile(ctx, userID)
	if previousErr != nil && !errors.Is(previousErr, pgx.ErrNoRows) {
		return store.StaffProfile{}, response.Internal(fmt.Errorf("load previous staff profile: %w", previousErr))
	}
	profile, err := q.UpsertStaffProfile(ctx, store.UpsertStaffProfileParams{
		UserID: userID, ContactChannels: channels, FoodAllergies: request.FoodAllergies,
		DietaryRequirements: request.DietaryRequirements, Religion: request.Religion,
		OtherInformation: request.OtherInformation,
	})
	if err != nil {
		return store.StaffProfile{}, response.Internal(fmt.Errorf("save staff profile: %w", err))
	}
	action := "staff_profile.update"
	if errors.Is(previousErr, pgx.ErrNoRows) {
		action = "staff_profile.create"
	}
	if err := database.RecordAudit(ctx, q, actorID, action, "staff_profile", &userID, nil,
		map[string][]string{"updatedFields": {"contactChannels", "foodAllergies", "dietaryRequirements", "religion", "otherInformation"}}, audit); err != nil {
		return store.StaffProfile{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.StaffProfile{}, response.Internal(fmt.Errorf("commit staff profile update: %w", err))
	}
	return profile, nil
}

func (r *profileRequest) normalize() {
	if r.ContactChannels == nil {
		r.ContactChannels = []ContactChannel{}
	}
	for i := range r.ContactChannels {
		r.ContactChannels[i].Type = strings.TrimSpace(r.ContactChannels[i].Type)
		r.ContactChannels[i].Value = strings.TrimSpace(r.ContactChannels[i].Value)
	}
	r.FoodAllergies = strings.TrimSpace(r.FoodAllergies)
	r.DietaryRequirements = strings.TrimSpace(r.DietaryRequirements)
	r.Religion = strings.TrimSpace(r.Religion)
	r.OtherInformation = strings.TrimSpace(r.OtherInformation)
}

func (r profileRequest) validate() fiber.Map {
	fields := fiber.Map{}
	if len(r.ContactChannels) > 10 {
		fields["contactChannels"] = "must contain at most 10 contact channels"
	}
	for i, channel := range r.ContactChannels {
		if channel.Type == "" || utf8.RuneCountInString(channel.Type) > 50 {
			fields[fmt.Sprintf("contactChannels.%d.type", i)] = "is required and must be at most 50 characters"
		}
		if channel.Value == "" || utf8.RuneCountInString(channel.Value) > 255 {
			fields[fmt.Sprintf("contactChannels.%d.value", i)] = "is required and must be at most 255 characters"
		}
	}
	if utf8.RuneCountInString(r.FoodAllergies) > 1000 {
		fields["foodAllergies"] = "must be at most 1000 characters"
	}
	if utf8.RuneCountInString(r.DietaryRequirements) > 1000 {
		fields["dietaryRequirements"] = "must be at most 1000 characters"
	}
	if utf8.RuneCountInString(r.Religion) > 255 {
		fields["religion"] = "must be at most 255 characters"
	}
	if utf8.RuneCountInString(r.OtherInformation) > 2000 {
		fields["otherInformation"] = "must be at most 2000 characters"
	}
	return fields
}

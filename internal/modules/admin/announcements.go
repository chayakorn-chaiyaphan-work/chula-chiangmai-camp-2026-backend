package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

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

type announcementSender interface {
	SendText(ctx context.Context, recipients []string, text, idempotencyKey string) error
}

type AnnouncementService struct {
	pool    *pgxpool.Pool
	queries *store.Queries
	sender  announcementSender
}

type AnnouncementInput struct {
	Title         string
	Message       string
	Audience      string
	TargetGroupID *uuid.UUID
}

type AnnouncementResult struct {
	ID             uuid.UUID  `json:"id"`
	Title          string     `json:"title"`
	Message        string     `json:"message"`
	Audience       string     `json:"audience"`
	TargetGroupID  *uuid.UUID `json:"targetGroupId,omitempty"`
	DeliveryStatus string     `json:"deliveryStatus"`
	RecipientCount int        `json:"recipientCount"`
	PublishedAt    *time.Time `json:"publishedAt,omitempty"`
}

func NewAnnouncementService(pool *pgxpool.Pool, queries *store.Queries, sender announcementSender) *AnnouncementService {
	return &AnnouncementService{pool: pool, queries: queries, sender: sender}
}

func (s *AnnouncementService) Publish(ctx context.Context, actor uuid.UUID, input AnnouncementInput, audit models.AuditContext) (AnnouncementResult, error) {
	if input.Audience == "group" {
		if input.TargetGroupID == nil {
			return AnnouncementResult{}, response.Validation(fiber.Map{"targetGroupId": "is required for group audience"})
		}
		if _, err := s.queries.GetGroupByID(ctx, *input.TargetGroupID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return AnnouncementResult{}, response.NotFound("GROUP_NOT_FOUND", "group not found")
			}
			return AnnouncementResult{}, response.Internal(fmt.Errorf("load announcement group: %w", err))
		}
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return AnnouncementResult{}, response.Internal(fmt.Errorf("begin announcement transaction: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.queries.WithTx(tx)
	announcement, err := q.CreateAnnouncement(ctx, store.CreateAnnouncementParams{
		Title: input.Title, Message: input.Message, Audience: input.Audience,
		TargetGroupID: input.TargetGroupID, CreatedBy: actor,
	})
	if err != nil {
		return AnnouncementResult{}, response.Internal(fmt.Errorf("create announcement: %w", err))
	}
	if err := database.RecordAudit(ctx, q, actor, "announcement.create", "announcement", &announcement.ID, nil, announcement, audit); err != nil {
		return AnnouncementResult{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return AnnouncementResult{}, response.Internal(fmt.Errorf("commit announcement: %w", err))
	}

	recipients, err := s.queries.ListAnnouncementRecipients(ctx, store.ListAnnouncementRecipientsParams{
		Audience: input.Audience, TargetGroupID: input.TargetGroupID,
	})
	if err != nil {
		_ = s.markFailed(ctx, announcement.ID, "could not load recipients")
		return AnnouncementResult{}, response.Internal(fmt.Errorf("list announcement recipients: %w", err))
	}
	text := input.Title + "\n\n" + input.Message
	if err := s.sender.SendText(ctx, recipients, text, announcement.ID.String()); err != nil {
		_ = s.markFailed(ctx, announcement.ID, truncate(err.Error(), 500))
		return AnnouncementResult{}, response.Upstream("LINE_DELIVERY_FAILED", "announcement was saved but LINE delivery failed", err)
	}
	if err := s.queries.MarkAnnouncementSent(ctx, announcement.ID); err != nil {
		return AnnouncementResult{}, response.Internal(fmt.Errorf("mark announcement sent: %w", err))
	}
	now := time.Now().UTC()
	return AnnouncementResult{
		ID: announcement.ID, Title: input.Title, Message: input.Message, Audience: input.Audience,
		TargetGroupID: input.TargetGroupID, DeliveryStatus: "sent", RecipientCount: len(recipients), PublishedAt: &now,
	}, nil
}

func (s *AnnouncementService) markFailed(ctx context.Context, id uuid.UUID, message string) error {
	return s.queries.MarkAnnouncementFailed(ctx, store.MarkAnnouncementFailedParams{ID: id, DeliveryError: message})
}

type AnnouncementHandler struct{ service *AnnouncementService }

func NewAnnouncementHandler(service *AnnouncementService) *AnnouncementHandler {
	return &AnnouncementHandler{service: service}
}

func (h *AnnouncementHandler) ListForUser(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	rows, err := h.service.queries.ListAnnouncementsForUser(c.Context(), principal.UserID)
	if err != nil {
		return response.Internal(fmt.Errorf("list announcements: %w", err))
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *AnnouncementHandler) ListAdmin(c fiber.Ctx) error {
	rows, err := h.service.queries.ListAllAnnouncements(c.Context())
	if err != nil {
		return response.Internal(fmt.Errorf("list announcements for admin: %w", err))
	}
	return response.JSON(c, fiber.StatusOK, rows)
}

func (h *AnnouncementHandler) Publish(c fiber.Ctx) error {
	principal, _ := middleware.PrincipalFrom(c)
	var request struct {
		Title         string  `json:"title"`
		Message       string  `json:"message"`
		Audience      string  `json:"audience"`
		TargetGroupID *string `json:"targetGroupId"`
	}
	if err := response.DecodeJSON(c, &request); err != nil {
		return err
	}
	request.Title = strings.TrimSpace(request.Title)
	request.Message = strings.TrimSpace(request.Message)
	request.Audience = strings.ToLower(strings.TrimSpace(request.Audience))
	fields := fiber.Map{}
	if request.Title == "" || utf8.RuneCountInString(request.Title) > 200 {
		fields["title"] = "is required and must be at most 200 characters"
	}
	if request.Message == "" || utf8.RuneCountInString(request.Message) > 4700 {
		fields["message"] = "is required and must be at most 4700 characters"
	}
	if utf8.RuneCountInString(request.Title+"\n\n"+request.Message) > 5000 {
		fields["message"] = "title and message must total at most 5000 characters"
	}
	validAudience := request.Audience == "all" || request.Audience == "participants" || request.Audience == "staff" || request.Audience == "group"
	if !validAudience {
		fields["audience"] = "must be all, participants, staff, or group"
	}
	var targetGroupID *uuid.UUID
	if request.TargetGroupID != nil && strings.TrimSpace(*request.TargetGroupID) != "" {
		id, err := uuid.Parse(strings.TrimSpace(*request.TargetGroupID))
		if err != nil {
			fields["targetGroupId"] = "must be a valid UUID"
		} else {
			targetGroupID = &id
		}
	}
	if request.Audience == "group" && targetGroupID == nil {
		fields["targetGroupId"] = "is required for group audience"
	}
	if request.Audience != "group" && targetGroupID != nil {
		fields["targetGroupId"] = "is only allowed for group audience"
	}
	if len(fields) > 0 {
		return response.Validation(fields)
	}
	result, err := h.service.Publish(c.Context(), principal.UserID, AnnouncementInput{
		Title: request.Title, Message: request.Message, Audience: request.Audience, TargetGroupID: targetGroupID,
	}, models.AuditContext{RequestID: middleware.GetRequestID(c), IPAddress: c.IP()})
	if err != nil {
		return err
	}
	return response.JSON(c, fiber.StatusCreated, result)
}

func truncate(value string, maximum int) string {
	value = strings.TrimSpace(value)
	if len(value) <= maximum {
		return value
	}
	return value[:maximum]
}

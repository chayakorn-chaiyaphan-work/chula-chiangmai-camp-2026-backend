package scores

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *store.Queries
}

func NewService(pool *pgxpool.Pool, queries *store.Queries) *Service {
	return &Service{pool: pool, queries: queries}
}

func (s *Service) List(ctx context.Context) ([]store.ListScoreboardRow, error) {
	rows, err := s.queries.ListScoreboard(ctx)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list scoreboard: %w", err))
	}
	return rows, nil
}

func (s *Service) ListAdmin(ctx context.Context) ([]store.ListScoreEventsForAdminRow, error) {
	rows, err := s.queries.ListScoreEventsForAdmin(ctx)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list score events for admin: %w", err))
	}
	return rows, nil
}

func (s *Service) Add(ctx context.Context, actor uuid.UUID, params store.CreateScoreEventParams, audit models.AuditContext) (store.ScoreEvent, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return store.ScoreEvent{}, response.Internal(fmt.Errorf("begin score transaction: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.queries.WithTx(tx)
	if _, err := q.GetGroupByID(ctx, params.GroupID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return store.ScoreEvent{}, response.NotFound("GROUP_NOT_FOUND", "group not found")
		}
		return store.ScoreEvent{}, response.Internal(fmt.Errorf("load score group: %w", err))
	}
	if params.ReversalOf != nil {
		original, err := q.GetScoreEventByID(ctx, *params.ReversalOf)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return store.ScoreEvent{}, response.Unprocessable("SCORE_EVENT_NOT_FOUND", "reversal event does not exist")
			}
			return store.ScoreEvent{}, response.Internal(fmt.Errorf("load reversal event: %w", err))
		}
		if original.GroupID != params.GroupID {
			return store.ScoreEvent{}, response.Unprocessable("INVALID_SCORE_REVERSAL", "a score can only reverse an event from the same group")
		}
		if params.Points != -original.Points {
			return store.ScoreEvent{}, response.Unprocessable("INVALID_SCORE_REVERSAL", "reversal points must be the exact opposite of the original event")
		}
	}
	event, err := q.CreateScoreEvent(ctx, params)
	if err != nil {
		if database.IsUniqueViolation(err) && params.ReversalOf != nil {
			return store.ScoreEvent{}, response.Conflict("SCORE_EVENT_ALREADY_REVERSED", "score event has already been reversed", err)
		}
		if database.IsForeignKeyViolation(err) {
			return store.ScoreEvent{}, response.Unprocessable("INVALID_SCORE_REFERENCE", "activity or reversal event does not exist")
		}
		return store.ScoreEvent{}, response.Internal(fmt.Errorf("create score event: %w", err))
	}
	if err := database.RecordAudit(ctx, q, actor, "score.create", "score_event", &event.ID, nil, event, audit); err != nil {
		return store.ScoreEvent{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.ScoreEvent{}, response.Internal(fmt.Errorf("commit score transaction: %w", err))
	}
	return event, nil
}

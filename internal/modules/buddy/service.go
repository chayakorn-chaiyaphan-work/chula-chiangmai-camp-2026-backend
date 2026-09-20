package buddy

import (
	"context"
	cryptorand "crypto/rand"
	"errors"
	"fmt"
	"io"
	"math/big"
	"time"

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
	random  io.Reader
}

type GenerationResult struct {
	GenerationID uuid.UUID     `json:"generationId"`
	Scope        string        `json:"scope"`
	Groups       [][]uuid.UUID `json:"groups"`
}

type MyBuddyView struct {
	GenerationID uuid.UUID                        `json:"generationId"`
	Scope        string                           `json:"scope"`
	Members      []store.ListBuddyGroupMembersRow `json:"members"`
}

type GenerationHistory struct {
	GenerationID    uuid.UUID         `json:"generationId"`
	Scope           string            `json:"scope"`
	CreatedAt       time.Time         `json:"createdAt"`
	GeneratedByName string            `json:"generatedByName"`
	Groups          []GenerationGroup `json:"groups"`
}

type GenerationGroup struct {
	BuddyGroupID uuid.UUID          `json:"buddyGroupId"`
	Members      []GenerationMember `json:"members"`
}

type GenerationMember struct {
	UserID      uuid.UUID `json:"userId"`
	Role        string    `json:"role"`
	DisplayName string    `json:"displayName"`
	PictureURL  string    `json:"pictureUrl"`
	Nickname    string    `json:"nickname"`
}

func NewService(pool *pgxpool.Pool, queries *store.Queries) *Service {
	return &Service{pool: pool, queries: queries, random: cryptorand.Reader}
}

func (s *Service) Generate(ctx context.Context, actor uuid.UUID, scope string, audit models.AuditContext) (GenerationResult, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return GenerationResult{}, response.Internal(fmt.Errorf("begin buddy generation: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", "buddy-generation-"+scope); err != nil {
		return GenerationResult{}, response.Internal(fmt.Errorf("lock buddy generation: %w", err))
	}
	q := s.queries.WithTx(tx)
	var userIDs []uuid.UUID
	switch scope {
	case models.BuddyScopeParticipant:
		userIDs, err = q.ListEligibleParticipantUserIDs(ctx)
	case models.BuddyScopeStaff:
		userIDs, err = q.ListEligibleStaffUserIDs(ctx)
	default:
		return GenerationResult{}, response.Validation(map[string]string{"scope": "must be participant or staff"})
	}
	if err != nil {
		return GenerationResult{}, response.Internal(fmt.Errorf("list buddy candidates: %w", err))
	}
	if len(userIDs) < 2 {
		return GenerationResult{}, response.Unprocessable("NOT_ENOUGH_BUDDY_CANDIDATES", "at least two eligible users are required")
	}
	if err := shuffle(s.random, userIDs); err != nil {
		return GenerationResult{}, response.Internal(fmt.Errorf("shuffle buddy candidates: %w", err))
	}
	groups := partition(userIDs)
	generationID := uuid.New()
	for _, members := range groups {
		groupID := uuid.New()
		for _, userID := range members {
			if _, err := q.CreateBuddyMembership(ctx, store.CreateBuddyMembershipParams{
				GenerationID: generationID, BuddyGroupID: groupID, Scope: scope,
				UserID: userID, GeneratedBy: actor,
			}); err != nil {
				return GenerationResult{}, response.Internal(fmt.Errorf("create buddy membership: %w", err))
			}
		}
	}
	result := GenerationResult{GenerationID: generationID, Scope: scope, Groups: groups}
	if err := database.RecordAudit(ctx, q, actor, "buddy.generate", "buddy_generation", &generationID, nil, result, audit); err != nil {
		return GenerationResult{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return GenerationResult{}, response.Internal(fmt.Errorf("commit buddy generation: %w", err))
	}
	return result, nil
}

func (s *Service) MyBuddy(ctx context.Context, userID uuid.UUID, role string) (*MyBuddyView, error) {
	scope := models.BuddyScopeParticipant
	if role == models.RoleStaff || role == models.RoleAdmin {
		scope = models.BuddyScopeStaff
	}
	membership, err := s.queries.GetLatestBuddyMembership(ctx, store.GetLatestBuddyMembershipParams{UserID: userID, Scope: scope})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, response.Internal(fmt.Errorf("load buddy membership: %w", err))
	}
	members, err := s.queries.ListBuddyGroupMembers(ctx, store.ListBuddyGroupMembersParams{
		GenerationID: membership.GenerationID, BuddyGroupID: membership.BuddyGroupID,
	})
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list buddy group: %w", err))
	}
	return &MyBuddyView{GenerationID: membership.GenerationID, Scope: scope, Members: members}, nil
}

func (s *Service) ListGenerations(ctx context.Context) ([]GenerationHistory, error) {
	rows, err := s.queries.ListBuddyGenerationMembers(ctx)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list buddy generations: %w", err))
	}
	result := make([]GenerationHistory, 0)
	generationIndexes := make(map[uuid.UUID]int)
	groupIndexes := make(map[[2]uuid.UUID]int)
	for _, row := range rows {
		generationIndex, exists := generationIndexes[row.GenerationID]
		if !exists {
			generationIndex = len(result)
			generationIndexes[row.GenerationID] = generationIndex
			result = append(result, GenerationHistory{
				GenerationID: row.GenerationID, Scope: row.Scope, CreatedAt: row.CreatedAt,
				GeneratedByName: row.GeneratedByName, Groups: []GenerationGroup{},
			})
		}
		key := [2]uuid.UUID{row.GenerationID, row.BuddyGroupID}
		groupIndex, exists := groupIndexes[key]
		if !exists {
			groupIndex = len(result[generationIndex].Groups)
			groupIndexes[key] = groupIndex
			result[generationIndex].Groups = append(result[generationIndex].Groups, GenerationGroup{
				BuddyGroupID: row.BuddyGroupID, Members: []GenerationMember{},
			})
		}
		result[generationIndex].Groups[groupIndex].Members = append(
			result[generationIndex].Groups[groupIndex].Members,
			GenerationMember{
				UserID: row.UserID, Role: row.Role, DisplayName: row.DisplayName,
				PictureURL: row.PictureUrl, Nickname: row.Nickname,
			},
		)
	}
	return result, nil
}

func shuffle(random io.Reader, values []uuid.UUID) error {
	for i := len(values) - 1; i > 0; i-- {
		index, err := cryptorand.Int(random, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}
		j := int(index.Int64())
		values[i], values[j] = values[j], values[i]
	}
	return nil
}

func partition(values []uuid.UUID) [][]uuid.UUID {
	groups := make([][]uuid.UUID, 0, len(values)/2+1)
	for start := 0; start < len(values); {
		size := 2
		if len(values)-start == 3 {
			size = 3
		}
		group := append([]uuid.UUID(nil), values[start:start+size]...)
		groups = append(groups, group)
		start += size
	}
	return groups
}

package groups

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
	commonprofiles "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/profiles"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type Service struct {
	pool    *pgxpool.Pool
	queries *store.Queries
}

type CreateInput struct {
	Code        string
	Name        string
	Color       string
	Description string
}

type GroupView struct {
	Group        store.Group                 `json:"group"`
	Participants []store.ListGroupMembersRow `json:"participants"`
	Mentors      []store.ListGroupMembersRow `json:"mentors"`
}

func NewService(pool *pgxpool.Pool, queries *store.Queries) *Service {
	return &Service{pool: pool, queries: queries}
}

func (s *Service) Create(ctx context.Context, actor uuid.UUID, input CreateInput, audit models.AuditContext) (store.Group, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return store.Group{}, response.Internal(fmt.Errorf("begin create group transaction: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.queries.WithTx(tx)
	group, err := q.CreateGroup(ctx, store.CreateGroupParams{
		Code: input.Code, Name: input.Name, Color: input.Color, Description: input.Description, CreatedBy: actor,
	})
	if err != nil {
		if database.IsUniqueViolation(err) {
			return store.Group{}, response.Conflict("GROUP_CODE_EXISTS", "group code already exists", err)
		}
		return store.Group{}, response.Internal(fmt.Errorf("create group: %w", err))
	}
	if err := database.RecordAudit(ctx, q, actor, "group.create", "group", &group.ID, nil, group, audit); err != nil {
		return store.Group{}, response.Internal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.Group{}, response.Internal(fmt.Errorf("commit create group: %w", err))
	}
	return group, nil
}

func (s *Service) Assign(ctx context.Context, actor, groupID uuid.UUID, userIDs []uuid.UUID, audit models.AuditContext) ([]store.GroupMember, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, response.Internal(fmt.Errorf("begin group assignment transaction: %w", err))
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.queries.WithTx(tx)
	if _, err := q.GetGroupByID(ctx, groupID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.NotFound("GROUP_NOT_FOUND", "group not found")
		}
		return nil, response.Internal(fmt.Errorf("load group: %w", err))
	}

	assigned := make([]store.GroupMember, 0, len(userIDs))
	for _, userID := range userIDs {
		eligibility, err := q.GetGroupEligibility(ctx, userID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, response.Unprocessable("USER_NOT_ELIGIBLE", "one or more users are inactive or do not exist")
			}
			return nil, response.Internal(fmt.Errorf("check group eligibility: %w", err))
		}
		memberType := ""
		switch {
		case eligibility.Role == models.RoleParticipant && eligibility.IsRegisteredParticipant:
			memberType = "participant"
		case (eligibility.Role == models.RoleStaff || eligibility.Role == models.RoleAdmin) && eligibility.IsEligibleMentor:
			memberType = "mentor"
		default:
			return nil, response.Unprocessable("USER_NOT_ELIGIBLE", "one or more users are not eligible for group membership")
		}

		var previous any
		if membership, err := q.GetGroupMembershipForUser(ctx, userID); err == nil {
			previous = membership
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, response.Internal(fmt.Errorf("load previous group membership: %w", err))
		}
		membership, err := q.AssignGroupMember(ctx, store.AssignGroupMemberParams{
			GroupID: groupID, UserID: userID, MemberType: memberType, AssignedBy: actor,
		})
		if err != nil {
			return nil, response.Internal(fmt.Errorf("assign group member: %w", err))
		}
		if err := database.RecordAudit(ctx, q, actor, "group.assign", "group_member", &membership.ID, previous, membership, audit); err != nil {
			return nil, response.Internal(err)
		}
		assigned = append(assigned, membership)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, response.Internal(fmt.Errorf("commit group assignment: %w", err))
	}
	return assigned, nil
}

func (s *Service) MyGroup(ctx context.Context, userID uuid.UUID) (*GroupView, error) {
	membership, err := s.queries.GetGroupMembershipForUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, response.Internal(fmt.Errorf("load group membership: %w", err))
	}
	group, err := s.queries.GetGroupByID(ctx, membership.GroupID)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("load group: %w", err))
	}
	members, err := s.queries.ListGroupMembers(ctx, group.ID)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list group members: %w", err))
	}
	view := &GroupView{Group: group, Participants: []store.ListGroupMembersRow{}, Mentors: []store.ListGroupMembersRow{}}
	for _, member := range members {
		if member.MemberType == "mentor" {
			view.Mentors = append(view.Mentors, member)
		} else {
			view.Participants = append(view.Participants, member)
		}
	}
	return view, nil
}

func (s *Service) MyGroupProfiles(ctx context.Context, userID uuid.UUID) (commonprofiles.GroupProfilesResult, error) {
	result := commonprofiles.GroupProfilesResult{Members: []commonprofiles.PersonSummary{}}
	membership, err := s.queries.GetGroupMembershipForUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return result, response.Internal(fmt.Errorf("load current group for profiles: %w", err))
	}
	profiles, err := s.queries.ListCampProfileSummariesByGroupID(ctx, membership.GroupID)
	if err != nil {
		return result, response.Internal(fmt.Errorf("list profile summaries for current group: %w", err))
	}
	result.Group = &commonprofiles.GroupView{
		ID: membership.GroupID, Code: membership.GroupCode, Name: membership.GroupName,
		MemberType: membership.MemberType,
	}
	for _, profile := range profiles {
		result.Members = append(result.Members, commonprofiles.FromGroupSummaryRow(profile))
	}
	return result, nil
}

func (s *Service) ListAdmin(ctx context.Context) ([]store.ListGroupsForAdminRow, error) {
	rows, err := s.queries.ListGroupsForAdmin(ctx)
	if err != nil {
		return nil, response.Internal(fmt.Errorf("list groups for admin: %w", err))
	}
	return rows, nil
}

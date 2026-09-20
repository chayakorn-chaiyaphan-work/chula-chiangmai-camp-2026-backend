package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	linemodule "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/line"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
)

type IDTokenVerifier interface {
	VerifyIDToken(ctx context.Context, idToken string) (linemodule.Identity, error)
}

type userStore interface {
	UpsertLineUser(ctx context.Context, arg store.UpsertLineUserParams) (store.User, error)
	IncrementSessionVersion(ctx context.Context, id uuid.UUID) error
}

type Service struct {
	users    userStore
	verifier IDTokenVerifier
	tokens   *TokenManager
}

type LoginResult struct {
	SessionToken string    `json:"-"`
	ExpiresAt    time.Time `json:"expiresAt"`
	User         UserView  `json:"user"`
}

type UserView struct {
	ID          uuid.UUID `json:"id"`
	DisplayName string    `json:"displayName"`
	PictureURL  string    `json:"pictureUrl"`
	Role        string    `json:"role"`
}

func NewService(users userStore, verifier IDTokenVerifier, tokens *TokenManager) *Service {
	return &Service{users: users, verifier: verifier, tokens: tokens}
}

func (s *Service) Login(ctx context.Context, idToken string) (LoginResult, error) {
	identity, err := s.verifier.VerifyIDToken(ctx, idToken)
	if err != nil {
		if errors.Is(err, linemodule.ErrInvalidIDToken) {
			return LoginResult{}, response.Unauthorized("invalid or expired LINE ID token")
		}
		return LoginResult{}, response.Upstream("LINE_AUTH_UNAVAILABLE", "LINE authentication is temporarily unavailable", err)
	}
	user, err := s.users.UpsertLineUser(ctx, store.UpsertLineUserParams{
		LineUserID:  identity.Subject,
		DisplayName: identity.Name,
		PictureUrl:  identity.Picture,
	})
	if err != nil {
		return LoginResult{}, response.Internal(fmt.Errorf("upsert LINE user: %w", err))
	}
	if !user.IsActive {
		return LoginResult{}, response.Forbidden("user account is inactive")
	}
	token, expiresAt, err := s.tokens.Issue(user.ID, user.SessionVersion)
	if err != nil {
		return LoginResult{}, response.Internal(err)
	}
	return LoginResult{
		SessionToken: token,
		ExpiresAt:    expiresAt,
		User: UserView{
			ID: user.ID, DisplayName: user.DisplayName, PictureURL: user.PictureUrl, Role: user.Role,
		},
	}, nil
}

func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	if err := s.users.IncrementSessionVersion(ctx, userID); err != nil {
		return response.Internal(fmt.Errorf("invalidate user session: %w", err))
	}
	return nil
}

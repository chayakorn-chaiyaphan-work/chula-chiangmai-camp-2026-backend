package middleware

import (
	"context"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

const principalKey = "authenticated_principal"

type userReader interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (store.User, error)
}

type tokenParser interface {
	Parse(raw string) (models.TokenClaims, error)
}

func Authenticate(tokens tokenParser, users userReader) fiber.Handler {
	return func(c fiber.Ctx) error {
		rawToken := session.Token(c)
		if rawToken == "" {
			return response.Unauthorized("authentication required")
		}
		claims, err := tokens.Parse(rawToken)
		if err != nil {
			return response.Unauthorized("invalid or expired session")
		}
		user, err := users.GetUserByID(c.Context(), claims.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return response.Unauthorized("invalid or expired session")
		}
		if err != nil {
			return response.Internal(fmt.Errorf("load authenticated user: %w", err))
		}
		if !user.IsActive || user.SessionVersion != claims.SessionVersion {
			return response.Unauthorized("invalid or expired session")
		}
		c.Set(fiber.HeaderCacheControl, "no-store")
		c.Locals(principalKey, &models.Principal{UserID: user.ID, Role: user.Role, SessionVersion: user.SessionVersion})
		return c.Next()
	}
}

func RequireAdmin(c fiber.Ctx) error {
	principal, ok := PrincipalFrom(c)
	if !ok {
		return response.Unauthorized("authentication required")
	}
	if principal.Role != models.RoleAdmin {
		return response.Forbidden("admin role required")
	}
	return c.Next()
}

func PrincipalFrom(c fiber.Ctx) (*models.Principal, bool) {
	principal, ok := c.Locals(principalKey).(*models.Principal)
	return principal, ok && principal != nil
}

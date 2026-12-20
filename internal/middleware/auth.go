package middleware

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
)

const principalKey = "authenticated_principal"

// SessionUser contains only the fields needed to authorize this request.
type SessionUser struct {
	ID             uuid.UUID
	Role           string
	SessionVersion int32
	IsActive       bool
	models.CampAccess
}

type Sessions struct{ DB store.DBTX }

func (s Sessions) GetSession(ctx context.Context, id uuid.UUID) (SessionUser, error) {
	var u SessionUser
	err := s.DB.QueryRow(ctx, `SELECT u.id,u.role,u.session_version,u.is_active,
 coalesce(p.suspended,false),s.closed_at IS NOT NULL,p.id IS NOT NULL
 FROM users u CROSS JOIN camp_settings s
 LEFT JOIN camp_people p ON p.user_id=u.id AND p.purged_at IS NULL
 WHERE u.id=$1`, id).Scan(&u.ID, &u.Role, &u.SessionVersion, &u.IsActive, &u.Suspended, &u.Closed, &u.Linked)
	return u, err
}

type userReader interface {
	GetSession(ctx context.Context, id uuid.UUID) (SessionUser, error)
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
		user, err := users.GetSession(c.Context(), claims.UserID)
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
		actorID := user.ID
		if claims.ViewAs != nil {
			if user.Role != models.RoleAdmin {
				return response.Forbidden("admin role required")
			}
			exit := c.Method() == fiber.MethodDelete && c.Path() == "/admin/view-as"
			if !exit {
				return response.Unauthorized("sign in again to end the retired preview session")
			}
		}
		c.Locals(principalKey, &models.Principal{CampAccess: user.CampAccess, ActorID: actorID, UserID: user.ID, Role: user.Role, SessionVersion: user.SessionVersion})
		return c.Next()
	}
}

func AuditContext(c fiber.Ctx) models.AuditContext {
	return models.AuditContext{RequestID: GetRequestID(c), IPAddress: c.IP()}
}

type departmentReader interface {
	ListStaffRolesByUserID(context.Context, uuid.UUID) ([]store.ListStaffRolesByUserIDRow, error)
}

// RequireDepartment accepts any listed department for the effective staff user.
func RequireDepartment(users departmentReader, codes ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		principal, ok := PrincipalFrom(c)
		if !ok {
			return response.Unauthorized("authentication required")
		}
		if principal.Role == models.RoleAdmin {
			return c.Next()
		}
		if principal.Role == models.RoleStaff {
			roles, err := users.ListStaffRolesByUserID(c.Context(), principal.UserID)
			if err != nil {
				return response.Internal(fmt.Errorf("load departments: %w", err))
			}
			for _, role := range roles {
				if slices.Contains(codes, role.DepartmentCode) {
					return c.Next()
				}
			}
		}
		return response.Forbidden("department access required")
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

func RequireStaff(c fiber.Ctx) error {
	principal, ok := PrincipalFrom(c)
	if !ok {
		return response.Unauthorized("authentication required")
	}
	if principal.Role != models.RoleStaff && principal.Role != models.RoleAdmin {
		return response.Forbidden("staff role required")
	}
	return c.Next()
}

func PrincipalFrom(c fiber.Ctx) (*models.Principal, bool) {
	principal, ok := c.Locals(principalKey).(*models.Principal)
	return principal, ok && principal != nil
}

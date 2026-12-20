package camp

import (
	"context"
	"errors"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/middleware"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/models"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/modules/auth"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"time"
)

type API struct {
	Quota    func(context.Context) (any, error)
	events   scoreEvents
	Evidence EvidenceStore
	Pool     *pgxpool.Pool
	Tokens   *auth.TokenManager
	Cookies  *session.CookieManager
}
type request struct {
	store    EvidenceStore
	uploaded []string
	fiber.Ctx
	ctx context.Context
	tx  pgx.Tx
	*models.Principal
}
type action func(*request) (any, error)
type object = map[string]any

func (api *API) handle(fn action) fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := middleware.PrincipalFrom(c)
		if !ok {
			return response.Unauthorized("authentication required")
		}
		ctx := c.Context()
		tx, err := api.Pool.Begin(ctx)
		if err != nil {
			return response.Internal(err)
		}
		defer tx.Rollback(ctx)
		r := &request{Ctx: c, ctx: ctx, tx: tx, Principal: p, store: api.Evidence}
		// Before COMMIT we know that a failed submission has no durable references.
		// After sending COMMIT its outcome can be ambiguous. Never delete on timeout.
		committing := false
		defer func() {
			if committing || len(r.uploaded) == 0 {
				return
			}
			cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			for _, key := range r.uploaded {
				if err := r.store.Delete(cleanup, key); err != nil {
					slog.Warn("failed to clean up evidence", "key", key, "error", err)
				}
			}
		}()
		var suspended, closed, linked bool
		if err := tx.QueryRow(ctx, "SELECT coalesce(p.suspended,false),s.closed_at IS NOT NULL,p.id IS NOT NULL FROM camp_settings s LEFT JOIN camp_people p ON p.user_id=$1 AND p.purged_at IS NULL", p.UserID).Scan(&suspended, &closed, &linked); err != nil {
			return response.Internal(err)
		}
		if closed && p.Role != "admin" {
			return response.NewError(403, "CAMP_CLOSED", "camp is closed", nil)
		}
		if suspended {
			return response.Forbidden("account suspended")
		}
		if p.Role == "participant" && !linked {
			switch c.Route().Path {
			case "/me", "/link/preview", "/link/confirm":
			default:
				return response.Forbidden("link a participant code first")
			}
		}
		data, err := fn(r)
		if err != nil {
			return apiError(err)
		}
		if (c.Method() != "GET" || p.ActorID != p.UserID) && c.Route().Path != "/admin/preview-log/:event/:role" {
			kind := "change"
			if c.Method() == "GET" || c.Route().Path == "/admin/checkins/preview" {
				kind = "view"
			}
			target := c.Params("id", c.Params("participantId"))
			if target == "" {
				if result, ok := data.(object); ok {
					target = text(result, "id")
				}
			}
			if target == "" && (c.Route().Path == "/link/confirm" || c.Route().Path == "/link/preview") {
				target = r.UserID.String()
			}
			if err = r.audit(kind, c.Route().Path, target, ""); err != nil {
				return response.Internal(err)
			}
		}
		committing = true
		if err = tx.Commit(ctx); err != nil {
			return apiError(err)
		}
		if c.Method() != "GET" {
			if c.Route().Path == "/admin/settings" {
				api.events.settingsRevision.Add(1)
			}
			switch c.Route().Path {
			case "/admin/activities", "/admin/activities/:id", "/admin/activities/import",
				"/staff/special-activities", "/staff/special-activities/:id", "/staff/special-activities/:id/open", "/staff/special-activities/:id/close",
				"/admin/special-activities/:id", "/admin/special-activities/:id/extend", "/admin/announcements", "/admin/announcements/:id",
				"/admin/faculty-results/:participantId", "/admin/faculty-reveal", "/admin/faculty-reveal/now", "/admin/imports/:id/commit",
				"/admin/score-batches", "/admin/scores/:id/reverse", "/admin/groups/:id/score-adjustments", "/admin/submissions/:id/approve", "/admin/settings", "/admin/groups/:id", "/admin/groups":
				api.events.notify()
			}
		}
		if data == nil {
			return nil
		}
		return response.JSON(c, c.Response().StatusCode(), data)
	}
}
func (r *request) audit(kind, action, target, category string) error {
	_, err := r.tx.Exec(r.ctx, `INSERT INTO camp_audit(actor,viewing_as,kind,action,target,category) VALUES($1,NULLIF($2::uuid,$1::uuid),$3,$4,$5,$6)`, r.ActorID, r.UserID, kind, action, target, category)
	return err
}
func apiError(err error) error {
	var ae *response.APIError
	if errors.As(err, &ae) {
		return ae
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return response.NotFound("NOT_FOUND", "record not found")
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			return response.Conflict("CONFLICT", "record already exists", nil)
		case "23503", "23514", "22P02", "22007", "22008", "22003":
			return invalid("input")
		}
	}
	return response.Internal(err)
}
func invalid(field string) error {
	return response.Validation(object{field: "invalid or missing value"})
}
func (r *request) one(query string, args ...any) (object, error) {
	var obj object
	err := r.tx.QueryRow(r.ctx, query, args...).Scan(&obj)
	return obj, err
}
func (r *request) list(query string, args ...any) ([]object, error) {
	rows, err := r.tx.Query(r.ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[object])
}
func (r *request) exec(query string, args ...any) error {
	tag, err := r.tx.Exec(r.ctx, query, args...)
	if err == nil && tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
func (r *request) created(data any, err error) (any, error) {
	r.Status(http.StatusCreated)
	return data, err
}
func (r *request) id() string { return r.Params("id") }
func (r *request) noContent(err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return nil, r.SendStatus(204)
}
func (r *request) lock(key string) error {
	_, err := r.tx.Exec(r.ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", key)
	return err
}

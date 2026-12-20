package camp

import (
	"context"
	"encoding/json"
	"errors"
	store "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/database/sqlc"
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
	"sync"
	"time"
)

type API struct {
	Quota       func(context.Context) (any, error)
	events      scoreEvents
	uploadSlots chan struct{}
	uploads     sync.Map // (activity, group) -> *pendingUpload
	Evidence    EvidenceStore
	Pool        *pgxpool.Pool
	Tokens      *auth.TokenManager
	Cookies     *session.CookieManager
}
type request struct {
	api          *API
	finishUpload func(bool)
	store        EvidenceStore
	uploaded     []string
	fiber.Ctx
	ctx context.Context
	tx  pgx.Tx
	*models.Principal
}
type action func(*request) (any, error)
type object = map[string]any

func (r *request) db() store.DBTX {
	if r.tx != nil {
		return r.tx
	}
	return r.api.Pool
}

// Only explicitly registered, unaudited GETs may use autocommit.
func (api *API) read(fn action) fiber.Handler   { return api.serve(fn, true) }
func (api *API) handle(fn action) fiber.Handler { return api.serve(fn, false) }
func (api *API) serve(fn action, read bool) fiber.Handler {
	return func(c fiber.Ctx) error {
		p, ok := middleware.PrincipalFrom(c)
		if !ok {
			return response.Unauthorized("authentication required")
		}
		ctx := c.Context()
		var tx pgx.Tx
		if !read || p.ActorID != p.UserID || c.Method() != "GET" {
			var err error
			tx, err = api.Pool.Begin(ctx)
			if err != nil {
				return response.Internal(err)
			}
		}
		r := &request{api: api, Ctx: c, ctx: ctx, tx: tx, Principal: p, store: api.Evidence}
		// Before COMMIT we know that a failed submission has no durable references.
		// After sending COMMIT its outcome can be ambiguous. Never delete on timeout.
		committing, committed := false, false
		defer func() {
			// submit releases the read transaction and opens a new one after storage I/O.
			if r.tx != nil {
				_ = r.tx.Rollback(ctx)
			}
			if r.finishUpload != nil {
				r.finishUpload(committed)
			}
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
		access := p.CampAccess
		// Recheck mutations and audited views inside their transaction.
		if tx != nil {
			if err := tx.QueryRow(ctx, "SELECT coalesce(p.suspended,false),s.closed_at IS NOT NULL,p.id IS NOT NULL FROM camp_settings s LEFT JOIN camp_people p ON p.user_id=$1 AND p.purged_at IS NULL", p.UserID).Scan(&access.Suspended, &access.Closed, &access.Linked); err != nil {
				return response.Internal(err)
			}
		}
		if access.Closed && p.Role != "admin" {
			return response.NewError(403, "CAMP_CLOSED", "camp is closed", nil)
		}
		if access.Suspended {
			return response.Forbidden("account suspended")
		}
		if p.Role == "participant" && !access.Linked {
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
		if r.tx != nil {
			committing = true
			if err = r.tx.Commit(ctx); err != nil {
				return apiError(err)
			}
			committed = true
		}
		if c.Method() != "GET" {
			if topic := eventTopic(c.Route().Path); topic != "" {
				api.events.notify(topic)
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
	err := r.db().QueryRow(r.ctx, query, args...).Scan(&obj)
	return obj, err
}
func (r *request) list(query string, args ...any) ([]object, error) {
	rows, err := r.db().Query(r.ctx, query, args...)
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

// JSON projections that need no Go-side filtering can skip the map round trip.
func (r *request) jsonList(query string, args ...any) (any, error) {
	rows, err := r.db().Query(r.ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var item []byte
		if err := rows.Scan(&item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

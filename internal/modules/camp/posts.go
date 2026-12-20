package camp

import (
	"context"
	"errors"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/jackc/pgx/v5"
	"slices"
	"strings"
	"time"
)

type announcement struct {
	Title       string   `json:"title"`
	Message     string   `json:"message"`
	Status      string   `json:"status"`
	Pinned      bool     `json:"pinned"`
	Audience    string   `json:"audience"`
	Groups      []string `json:"audienceGroupIds"`
	Departments []string `json:"audienceDepartments"`
	SendLine    bool     `json:"sendLine"`
}

const postQuery = "SELECT " + postFields + " FROM camp_posts a JOIN users author ON author.id=a.author "

const lineRecipients = " FROM camp_people p JOIN users u ON u.id=p.user_id WHERE u.is_active AND NOT p.suspended AND " + audience

func announcementAudience(r *request) (any, error) {
	var b announcement
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	return r.one("SELECT jsonb_build_object('enabled',$2::boolean,'count',(SELECT count(*)"+lineRecipients+")) FROM (SELECT $1::jsonb AS content) a", b, r.lineDelivery)
}

func posts(r *request) (any, error) {
	if r.Method() == "GET" {
		return r.list(postQuery+`WHERE ($1::text='' OR a.content->>'status'=$1) AND ($2::text='' OR a.content->>'pinned'=$2) ORDER BY coalesce((a.content->>'pinned')::boolean,false) DESC,a.created_at DESC`, r.Query("status"), r.Query("pinned"))
	}
	b := announcement{Status: "published", SendLine: r.lineDelivery}
	id := r.id()
	sent := false
	if id != "" {
		if err := r.tx.QueryRow(r.ctx, "SELECT content,delivery='sent' FROM camp_posts WHERE id=$1 FOR UPDATE", id).Scan(&b, &sent); err != nil {
			return nil, err
		}
	}
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	if strings.TrimSpace(b.Title) == "" || (b.Status == "published" && strings.TrimSpace(b.Message) == "") || !slices.Contains([]string{"published", "draft"}, b.Status) || !slices.Contains([]string{"staff", "all", "participants", "groups", "departments"}, b.Audience) || b.Audience == "groups" && len(b.Groups) == 0 || b.Audience == "departments" && len(b.Departments) == 0 {
		return nil, invalid("announcement")
	}
	// Older clients request LINE by default. Preserve web publication without a sender.
	if b.Status == "draft" || !r.lineDelivery {
		b.SendLine = false
	}
	published := b.Status == "published"
	if id == "" {
		err := r.tx.QueryRow(r.ctx, "INSERT INTO camp_posts(content,author,published_at) VALUES($1,$2,CASE WHEN $3::boolean THEN now() END) RETURNING id::text", b, r.UserID, published).Scan(&id)
		if err != nil {
			return nil, err
		}
		r.Status(201)
	} else {
		if err := r.exec("UPDATE camp_posts SET content=$2,published_at=CASE WHEN $3::boolean THEN coalesce(published_at,now()) END WHERE id=$1", id, b, published); err != nil {
			return nil, err
		}
	}
	if published && b.SendLine && !sent {
		err := r.exec(`WITH queued AS (INSERT INTO line_outbox(post,message,recipients)
 SELECT a.id,$2,ARRAY(SELECT u.line_user_id`+lineRecipients+` ORDER BY u.id)
 FROM camp_posts a WHERE a.id=$1
 ON CONFLICT(post) DO UPDATE SET recipients=excluded.recipients,message=excluded.message
 WHERE line_outbox.attempts=0
 RETURNING recipients) UPDATE camp_posts SET delivery='pending',recipient_count=cardinality(queued.recipients) FROM queued WHERE id=$1`, id, b.Title+"\n"+b.Message)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, response.Conflict("DELIVERY_STARTED", "cannot modify an attempted delivery", nil)
		}
		if err != nil {
			return nil, err
		}
	} else if !published || !b.SendLine {
		if err := r.exec(`WITH cancelled AS (DELETE FROM line_outbox WHERE post=$1) UPDATE camp_posts SET delivery='none' WHERE id=$1 AND delivery='pending'`, id); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	return r.one(postQuery+" WHERE a.id=$1", id)
}

type sender interface {
	SendText(context.Context, []string, string, string) error
}

func (api *API) RunQueue(ctx context.Context, line sender, onError func(error)) {
	timer := time.NewTicker(5 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if err := api.deliver(ctx, line); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				onError(err)
			}
		}
	}
}
func (api *API) deliver(ctx context.Context, line sender) error {
	tx, err := api.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id, msg string
	var recipients []string
	var attempts int
	err = tx.QueryRow(ctx, `SELECT post::text,message,ARRAY(
 SELECT u.line_user_id FROM camp_people p JOIN users u ON u.id=p.user_id
 WHERE u.line_user_id=ANY(o.recipients) AND u.is_active AND NOT p.suspended AND p.purged_at IS NULL
 AND `+audience+` ORDER BY u.id),attempts
 FROM camp_posts a JOIN line_outbox o ON a.id=o.post WHERE due<=now() ORDER BY due LIMIT 1 FOR UPDATE OF a,o SKIP LOCKED`).Scan(&id, &msg, &recipients, &attempts)
	if err != nil {
		return err
	}
	var sendErr error
	if len(recipients) > 0 {
		sendErr = line.SendText(ctx, recipients, msg, id)
	}
	if sendErr != nil && attempts < 2 {
		_, err = tx.Exec(ctx, "UPDATE line_outbox SET attempts=attempts+1,due=now()+interval '1 minute' WHERE post=$1", id)
	} else {
		status := "sent"
		if len(recipients) == 0 {
			status = "none"
		}
		if sendErr != nil {
			status = "failed"
		}
		_, err = tx.Exec(ctx, "WITH done AS (DELETE FROM line_outbox WHERE post=$1) UPDATE camp_posts SET delivery=$2,recipient_count=$3 WHERE id=$1", id, status, len(recipients))
	}
	if err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	return sendErr
}

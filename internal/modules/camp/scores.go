package camp

import (
	"strings"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/google/uuid"
)

const scoreQuery = `SELECT jsonb_build_object('id',e.id,'batchId',s.batch_id,'group',` + groupJSON + `,'points',e.points,'reason',e.reason,'activityName',a.name,'createdByName',u.display_name,'createdAt',e.created_at,'reversedBy',rev.id,'reversalOf',e.reversal_of,'source',CASE WHEN e.reversal_of IS NOT NULL THEN 'reversal' WHEN sub.id IS NOT NULL THEN 'submission' ELSE coalesce(s.source,'manual') END)
 FROM score_events e JOIN groups g ON g.id=e.group_id JOIN users u ON u.id=e.created_by LEFT JOIN activities a ON a.id=e.activity_id LEFT JOIN score_sources s ON s.event_id=e.id LEFT JOIN submissions sub ON sub.award=e.id LEFT JOIN score_events rev ON rev.reversal_of=e.id `

func scores(r *request) (any, error) {
	return r.list(scoreQuery+` WHERE ($1::text='' OR g.id::text=$1) AND CASE $2::text WHEN 'reversed' THEN rev.id IS NOT NULL OR e.reversal_of IS NOT NULL WHEN 'add' THEN e.points>0 WHEN 'deduct' THEN e.points<0 ELSE true END ORDER BY e.created_at DESC,e.id`, r.Query("groupId"), r.Query("kind"))
}

type entry struct {
	GroupID string
	Points  int
}

func (e entry) validPoints() bool {
	return e.Points != 0 && e.Points >= -1000000 && e.Points <= 1000000
}

func (r *request) recordScore(e entry, reason, source string, batch, activity, reverse *uuid.UUID) (object, error) {
	if !e.validPoints() {
		return nil, invalid("points")
	}
	var id string
	err := r.tx.QueryRow(r.ctx, `INSERT INTO score_events(group_id,points,reason,created_by,activity_id,reversal_of) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text`, e.GroupID, e.Points, reason, r.UserID, activity, reverse).Scan(&id)
	if err != nil {
		return nil, err
	}
	if err = r.exec("INSERT INTO score_sources VALUES($1,$2,$3)", id, batch, source); err != nil {
		return nil, err
	}
	return r.one(scoreQuery+" WHERE e.id=$1", id)
}
func batch(r *request) (any, error) {
	var body struct {
		Entries    []entry
		ActivityID *uuid.UUID
		Reason     string
	}
	if response.DecodeJSON(r, &body) != nil || len(body.Entries) == 0 {
		return nil, invalid("entries")
	}
	if err := checkScores(r); err != nil {
		return nil, err
	}
	if strings.TrimSpace(body.Reason) == "" {
		body.Reason = "Group score"
	}
	if body.ActivityID == nil {
		return nil, invalid("activityId")
	}
	var exists bool
	if err := r.tx.QueryRow(r.ctx, "SELECT EXISTS(SELECT 1 FROM activities WHERE id=$1 AND status<>'cancelled')", body.ActivityID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, invalid("activityId")
	}
	batchID := uuid.New()
	ids := make([]string, len(body.Entries))
	groups := make([]string, len(body.Entries))
	points := make([]int32, len(body.Entries))
	for i, e := range body.Entries {
		if !e.validPoints() {
			return nil, invalid("points")
		}
		ids[i], groups[i], points[i] = uuid.NewString(), e.GroupID, int32(e.Points)
	}
	// Separate event IDs preserve input order even when a group appears more than once.
	err := r.exec(`
		WITH events AS (
			INSERT INTO score_events(id, group_id, points, reason, created_by, activity_id)
			SELECT event_id::uuid, group_id::uuid, points, $4, $5, $6
			FROM unnest($1::text[], $2::text[], $3::int[]) AS input(event_id, group_id, points)
			RETURNING id
		)
		INSERT INTO score_sources(event_id, batch_id, source)
		SELECT id, $7, 'manual' FROM events`, ids, groups, points, body.Reason, r.UserID, body.ActivityID, batchID)
	if err != nil {
		return nil, err
	}
	return r.created(r.list(scoreQuery+`
		JOIN unnest($1::text[]) WITH ORDINALITY AS input(id, position)
		  ON e.id = input.id::uuid ORDER BY input.position`, ids))
}

func reverse(r *request) (any, error) {
	body := struct{ Reason string }{"Reversal"}
	if len(r.Body()) > 0 {
		if err := response.DecodeJSON(r, &body); err != nil {
			return nil, err
		}
	}
	if err := checkScores(r); err != nil {
		return nil, err
	}
	var e entry
	var used bool
	var id uuid.UUID
	err := r.tx.QueryRow(r.ctx, `SELECT id,group_id::text,-points,reversal_of IS NOT NULL OR EXISTS(SELECT FROM score_events WHERE reversal_of=e.id) FROM score_events e WHERE id=$1`, r.id()).Scan(&id, &e.GroupID, &e.Points, &used)
	if err != nil {
		return nil, err
	}
	if used {
		return nil, response.Conflict("ALREADY_REVERSED", "already reversed", nil)
	}
	return r.created(r.recordScore(e, body.Reason, "reversal", nil, nil, &id))
}
func adjust(r *request) (any, error) {
	var body struct {
		ExpectedTotal, NewTotal, Delta *int
		Reason                         string
	}
	if response.DecodeJSON(r, &body) != nil || body.ExpectedTotal == nil || (body.NewTotal == nil) == (body.Delta == nil) || strings.TrimSpace(body.Reason) == "" {
		return nil, invalid("adjustment")
	}
	if err := checkScores(r); err != nil {
		return nil, err
	}
	var total int
	if err := r.tx.QueryRow(r.ctx, "SELECT total FROM camp_rank WHERE id=$1", r.id()).Scan(&total); err != nil {
		return nil, err
	}
	if *body.ExpectedTotal != total {
		return nil, response.Conflict("TOTAL_CHANGED", "reload current total", nil)
	}
	e := entry{GroupID: r.id()}
	if body.Delta != nil {
		e.Points = *body.Delta
	} else {
		e.Points = *body.NewTotal - total
	}
	return r.created(r.recordScore(e, body.Reason, "adjustment", nil, nil, nil))
}

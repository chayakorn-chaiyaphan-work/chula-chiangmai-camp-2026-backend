package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"

	"github.com/jackc/pgx/v5"
	"strings"
)

const submissionFields = `jsonb_build_object('id',b.id,'specialActivity',jsonb_build_object('id',sa.id,'title',sa.content->>'title','points',sa.content->'points'),'group',` + groupJSON + `,
'submittedBy',jsonb_build_object('id',bu.id,'name',bu.display_name,'nickname',coalesce((SELECT profile->>'nickname' FROM camp_people WHERE user_id=b.author),bu.display_name)),'text',b.answer,'status',b.status,'rejectReason',b.reason,'canResubmit',b.retry AND NOT EXISTS(SELECT FROM submissions newer WHERE newer.activity_id=b.activity_id AND newer.group_id=b.group_id AND newer.created_at>b.created_at),
'speedRank',ms.speed_rank,'bonusPoints',ms.bonus_points,'awardedPoints',ms.awarded_points,'waitingForEarlier',ms.waiting,
'createdAt',b.created_at,'reviewedAt',b.reviewed_at,'imageUrls',ARRAY(SELECT '/api/evidence/'||id FROM evidence_images WHERE submission_id=b.id))`
const submissionFrom = ` FROM submissions b JOIN special_activities sa ON sa.id=b.activity_id JOIN groups g ON g.id=b.group_id JOIN users bu ON bu.id=b.author JOIN mission_scores ms ON ms.id=b.id `

func submissions(r *request) (any, error) {
	if err := r.department("ACTIVITY"); err != nil {
		return nil, err
	}
	if r.id() != "" {
		return submission(r, r.id())
	}
	return r.list("SELECT "+submissionFields+submissionFrom+" WHERE (sa.deleted_at IS NULL OR b.status='approved') AND ($1::text='' OR b.status=$1) ORDER BY b.created_at,b.id", r.Query("status"))
}
func submission(r *request, id string) (object, error) {
	return r.one("SELECT "+submissionFields+submissionFrom+" WHERE b.id=$1 AND (sa.deleted_at IS NULL OR b.status='approved')", id)
}
func image(r *request) (any, error) {
	var data []byte
	var mime string
	var key *string
	canReview := r.Role == "admin"
	if r.Role == "staff" {
		if err := r.department("ACTIVITY"); err != nil {
			return nil, err
		}
		canReview = true
	}
	err := r.tx.QueryRow(r.ctx, `SELECT mime,content,object_key FROM evidence_images i JOIN submissions b ON b.id=i.submission_id WHERE i.id=$1 AND ($2::boolean OR b.group_id=(SELECT group_id FROM camp_people WHERE user_id=$3 AND kind='participant'))`, r.id(), canReview, r.UserID).Scan(&mime, &data, &key)
	if err != nil {
		return nil, err
	}
	if key != nil {
		if r.store == nil {
			return nil, response.NewError(503, "STORAGE_UNAVAILABLE", "evidence store unavailable", nil)
		}
		data, err = r.store.Get(r.ctx, *key)
		if err != nil {
			return nil, err
		}
	}
	r.Set("Content-Type", mime)
	return nil, r.Send(data)
}
func checkScores(r *request) error {
	var locked bool
	if err := r.tx.QueryRow(r.ctx, "SELECT (settings->>'scoresLocked')::boolean FROM camp_settings FOR UPDATE").Scan(&locked); err != nil {
		return err
	}
	if locked {
		return response.NewError(423, "SCORES_LOCKED", "scores locked", nil)
	}
	return nil
}
func review(r *request) (any, error) {
	var err error
	switch {
	case strings.HasSuffix(r.Route().Path, "/approve"):
		if err = checkScores(r); err != nil {
			return nil, err
		}
		var points int
		err = r.tx.QueryRow(r.ctx, `SELECT (a.content->>'points')::int FROM submissions b JOIN special_activities a ON a.id=b.activity_id WHERE b.id=$1 AND a.deleted_at IS NULL FOR UPDATE OF a,b`, r.id()).Scan(&points)
		if err != nil {
			return nil, err
		}
		if points < 1 {
			return nil, response.Conflict("POINTS_REQUIRED", "set activity points before approval", nil)
		}
		// Read after locking the activity, so all earlier completed uploads are visible.
		var waiting bool
		var bonus int
		var rank *int
		if err = r.tx.QueryRow(r.ctx, `SELECT waiting,bonus_points,speed_rank FROM mission_scores WHERE id=$1`, r.id()).Scan(&waiting, &bonus, &rank); err != nil {
			return nil, err
		}
		if waiting {
			return nil, response.Conflict("EARLIER_PENDING", "review earlier submissions first", nil)
		}
		err = r.exec(`WITH awarded AS (
 INSERT INTO score_events(group_id,points,reason,created_by)
 SELECT b.group_id,$3,a.content->>'title',$2 FROM submissions b JOIN special_activities a ON a.id=b.activity_id
 WHERE b.id=$1 AND b.status='pending' RETURNING id)
 UPDATE submissions SET award=awarded.id,status='approved',reviewed_at=now(),speed_rank=$4,bonus_points=$5
 FROM awarded WHERE submissions.id=$1 AND status='pending'`, r.id(), r.UserID, points+bonus, rank, bonus)
	case strings.HasSuffix(r.Route().Path, "/reject"):
		var body struct{ Reason string }
		if response.DecodeJSON(r, &body) != nil || strings.TrimSpace(body.Reason) == "" {
			return nil, invalid("reason")
		}
		err = r.exec("UPDATE submissions SET status='rejected',reason=$2,reviewed_at=now() WHERE id=$1 AND status='pending'", r.id(), body.Reason)
	default:
		err = r.exec("UPDATE submissions SET retry=true WHERE id=$1 AND status='rejected' AND NOT retry", r.id())
	}
	if err == pgx.ErrNoRows {
		return nil, response.Conflict("CONFLICT", "review state changed", nil)
	}
	if err != nil {
		return nil, err
	}
	return submission(r, r.id())
}

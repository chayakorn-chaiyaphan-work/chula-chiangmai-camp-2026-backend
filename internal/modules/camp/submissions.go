package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"io"
	"net/http"
	"slices"
	"strings"
)

const submissionFields = `jsonb_build_object('id',b.id,'specialActivity',jsonb_build_object('id',sa.id,'title',sa.content->>'title','points',sa.content->'points'),'group',` + groupJSON + `,
'submittedBy',jsonb_build_object('id',bu.id,'name',bu.display_name,'nickname',coalesce((SELECT profile->>'nickname' FROM camp_people WHERE user_id=b.author),bu.display_name)),'text',b.answer,'status',b.status,'rejectReason',b.reason,'canResubmit',b.retry AND NOT EXISTS(SELECT FROM submissions newer WHERE newer.activity_id=b.activity_id AND newer.group_id=b.group_id AND newer.created_at>b.created_at),
'createdAt',b.created_at,'reviewedAt',b.reviewed_at,'imageUrls',ARRAY(SELECT '/api/evidence/'||id FROM evidence_images WHERE submission_id=b.id))`
const submissionFrom = ` FROM submissions b JOIN special_activities sa ON sa.id=b.activity_id JOIN groups g ON g.id=b.group_id JOIN users bu ON bu.id=b.author `

func submissions(r *request) (any, error) {
	if err := r.department("ACTIVITY"); err != nil {
		return nil, err
	}
	if r.id() != "" {
		return submission(r, r.id())
	}
	return r.list("SELECT "+submissionFields+submissionFrom+" WHERE ($1::text='' OR b.status=$1) ORDER BY b.created_at", r.Query("status"))
}
func submission(r *request, id string) (object, error) {
	return r.one("SELECT "+submissionFields+submissionFrom+" WHERE b.id=$1", id)
}
func submit(r *request) (any, error) {
	if r.Role != "participant" {
		return nil, response.Forbidden("participant required")
	}
	var state, group string
	var activity activityInput
	if err := r.tx.QueryRow(r.ctx, `SELECT `+specialState+`,a.content,p.group_id::text FROM special_activities a JOIN camp_people p ON p.user_id=$2 CROSS JOIN camp_settings cfg WHERE a.id=$1 AND p.group_id IS NOT NULL AND a.deleted_at IS NULL AND (cfg.settings#>>'{features,specialActivities}')::boolean FOR UPDATE OF a`, r.id(), r.UserID).Scan(&state, &activity, &group); err != nil {
		return nil, err
	}
	if state == "draft" {
		return nil, response.Conflict("ACTIVITY_NOT_OPEN", "not open", nil)
	}
	if state != "open" {
		return nil, response.Conflict("ACTIVITY_CLOSED", "submission window closed", nil)
	}
	form, err := r.MultipartForm()
	if err != nil {
		return nil, invalid("multipart")
	}
	answer := strings.TrimSpace(r.FormValue("text"))
	images := form.File["images"]
	if (len(images) == 0 && slices.Contains(activity.Evidence, "IMAGE")) || len(images) > 4 || len([]rune(answer)) > 2000 || answer == "" && len(images) == 0 || answer != "" && !slices.Contains(activity.Evidence, "TEXT") || len(images) > 0 && !slices.Contains(activity.Evidence, "IMAGE") {
		return nil, invalid("evidence")
	}
	var id string
	err = r.tx.QueryRow(r.ctx, `INSERT INTO submissions(activity_id,group_id,author,answer) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING id::text`, r.id(), group, r.UserID, answer).Scan(&id)
	if err == pgx.ErrNoRows {
		return nil, response.Conflict("ALREADY_SUBMITTED", "already submitted", nil)
	}
	if err != nil {
		return nil, err
	}
	for _, header := range images {
		if header.Size > 10<<20 {
			return nil, invalid("images")
		}
		stream, err := header.Open()
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(stream)
		stream.Close()
		if err != nil {
			return nil, err
		}
		mime := http.DetectContentType(data)
		if len(data) >= 12 && string(data[4:12]) == "ftypheic" {
			mime = "image/heic"
		}
		if !slices.Contains([]string{"image/jpeg", "image/png", "image/webp", "image/heic"}, mime) {
			return nil, invalid("images")
		}
		if r.store != nil {
			key := "evidence/" + uuid.NewString()
			r.uploaded = append(r.uploaded, key)
			if err = r.store.Put(r.ctx, key, mime, data); err != nil {
				return nil, err
			}
			err = r.exec("INSERT INTO evidence_images(submission_id,mime,object_key) VALUES($1,$2,$3)", id, mime, key)
		} else {
			err = r.exec("INSERT INTO evidence_images(submission_id,mime,content) VALUES($1,$2,$3)", id, mime, data)
		}
		if err != nil {
			return nil, err
		}
	}
	return r.created(submission(r, id))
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
		err = r.tx.QueryRow(r.ctx, `SELECT (a.content->>'points')::int FROM submissions b JOIN special_activities a ON a.id=b.activity_id WHERE b.id=$1 FOR UPDATE OF a,b`, r.id()).Scan(&points)
		if err != nil {
			return nil, err
		}
		if points < 1 {
			return nil, response.Conflict("POINTS_REQUIRED", "set activity points before approval", nil)
		}
		err = r.exec(`WITH awarded AS (INSERT INTO score_events(group_id,points,reason,created_by) SELECT b.group_id,(a.content->>'points')::int,a.content->>'title',$2 FROM submissions b JOIN special_activities a ON a.id=b.activity_id WHERE b.id=$1 AND b.status='pending' RETURNING id)
 UPDATE submissions SET award=awarded.id,status='approved',reviewed_at=now() FROM awarded WHERE submissions.id=$1 AND status='pending'`, r.id(), r.UserID)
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

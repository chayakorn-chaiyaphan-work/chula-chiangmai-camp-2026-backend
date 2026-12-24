package camp

import (
	"io"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"

	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type pendingUpload struct {
	done      chan struct{}
	committed bool
}

func duplicateSubmission() error {
	return response.Conflict("ALREADY_SUBMITTED", "already submitted", nil)
}

// Coalesce competing uploads within one instance without holding a connection.
// The unique index remains authoritative across instances and retries.
func (r *request) reserveUpload(group string) error {
	key := [2]string{r.id(), group}
	pending := &pendingUpload{done: make(chan struct{})}
	for {
		other, busy := r.api.uploads.LoadOrStore(key, pending)
		if !busy {
			r.finishUpload = func(committed bool) {
				pending.committed = committed
				r.api.uploads.Delete(key)
				close(pending.done)
			}
			return nil
		}
		prev := other.(*pendingUpload)
		select {
		case <-prev.done:
			if prev.committed {
				return duplicateSubmission()
			}
		case <-r.ctx.Done():
			return r.ctx.Err()
		}
	}
}

type evidenceForm struct {
	answer string
	images []*multipart.FileHeader
}

func (r *request) submissionGroup(form evidenceForm, final bool) (string, error) {
	query := `SELECT ` + specialState + `,a.content,p.group_id::text,
 EXISTS(SELECT FROM submissions b WHERE b.activity_id=a.id AND b.group_id=p.group_id AND NOT b.retry)
 FROM special_activities a JOIN camp_people p ON p.user_id=$2 JOIN users u ON u.id=p.user_id CROSS JOIN camp_settings cfg
 WHERE a.id=$1 AND p.group_id IS NOT NULL AND p.kind='participant' AND NOT p.suspended AND p.purged_at IS NULL
 AND u.is_active AND u.session_version=$3 AND u.role='participant' AND cfg.closed_at IS NULL
 AND a.deleted_at IS NULL AND (cfg.settings#>>'{features,specialActivities}')::boolean`
	// Readers from different groups can proceed concurrently. A close or roster
	// change must serialize with the final, short insert only.
	if final {
		query += " FOR SHARE OF a,p,u,cfg"
	}
	var state, group string
	var activity activityInput
	var duplicate bool
	if err := r.tx.QueryRow(r.ctx, query, r.id(), r.UserID, r.SessionVersion).Scan(&state, &activity, &group, &duplicate); err != nil {
		return "", err
	}
	if state == "draft" {
		return "", response.Conflict("ACTIVITY_NOT_OPEN", "not open", nil)
	}
	if state != "open" {
		return "", response.Conflict("ACTIVITY_CLOSED", "submission window closed", nil)
	}
	if duplicate {
		return "", duplicateSubmission()
	}
	if (len(form.images) > 0) != slices.Contains(activity.Evidence, "IMAGE") || form.answer != "" && !slices.Contains(activity.Evidence, "TEXT") {
		return "", invalid("evidence")
	}
	return group, nil
}

type stagedImage struct {
	mime, key string
	data      []byte
}

func (r *request) stageImage(header *multipart.FileHeader) (stagedImage, error) {
	var file stagedImage
	select {
	case r.api.uploadSlots <- struct{}{}:
		defer func() { <-r.api.uploadSlots }()
	case <-r.ctx.Done():
		return file, r.ctx.Err()
	}
	stream, err := header.Open()
	if err != nil {
		return file, err
	}
	defer stream.Close()
	data := make([]byte, header.Size)
	_, err = io.ReadFull(stream, data)
	if err != nil {
		return file, err
	}
	file.mime = http.DetectContentType(data)
	if len(data) >= 12 && string(data[4:12]) == "ftypheic" {
		file.mime = "image/heic"
	}
	if !slices.Contains([]string{"image/jpeg", "image/png", "image/webp", "image/heic"}, file.mime) {
		return file, invalid("images")
	}
	if r.store == nil {
		file.data = data
		return file, nil
	}
	file.key = "evidence/" + uuid.NewString()
	r.uploaded = append(r.uploaded, file.key)
	return file, r.store.Put(r.ctx, file.key, file.mime, data)
}

func submit(r *request) (any, error) {
	if r.Role != "participant" {
		return nil, response.Forbidden("participant required")
	}
	body, err := r.MultipartForm()
	if err != nil {
		return nil, invalid("multipart")
	}
	form := evidenceForm{strings.TrimSpace(r.FormValue("text")), body.File["images"]}
	if len(form.images) > 4 || len([]rune(form.answer)) > 2000 || form.answer == "" && len(form.images) == 0 {
		return nil, invalid("evidence")
	}
	for _, h := range form.images {
		if h.Size > 10<<20 {
			return nil, invalid("images")
		}
	}
	group, err := r.submissionGroup(form, len(form.images) == 0)
	if err != nil {
		return nil, err
	}
	var files []stagedImage
	if len(form.images) > 0 {
		if err = r.tx.Rollback(r.ctx); err != nil {
			return nil, err
		}
		r.tx = nil
		if err = r.reserveUpload(group); err != nil {
			return nil, err
		}
		for _, h := range form.images {
			file, err := r.stageImage(h)
			if err != nil {
				return nil, err
			}
			files = append(files, file)
		}
		r.tx, err = r.api.Pool.Begin(r.ctx)
		if err != nil {
			return nil, err
		}
		current, err := r.submissionGroup(form, true)
		if err != nil {
			return nil, err
		}
		if current != group {
			return nil, response.Conflict("GROUP_CHANGED", "group changed during upload", nil)
		}
	}
	var id string
	err = r.tx.QueryRow(r.ctx, `INSERT INTO submissions(activity_id,group_id,author,answer,created_at) VALUES($1,$2,$3,$4,clock_timestamp()) ON CONFLICT DO NOTHING RETURNING id::text`, r.id(), group, r.UserID, form.answer).Scan(&id)
	if err == pgx.ErrNoRows {
		return nil, duplicateSubmission()
	}
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		if err = r.exec("INSERT INTO evidence_images(submission_id,mime,object_key,content) VALUES($1,$2,NULLIF($3,''),$4)", id, file.mime, file.key, file.data); err != nil {
			return nil, err
		}
	}
	return r.created(submission(r, id))
}

package camp

import (
	"bytes"
	"encoding/json"
	"github.com/google/uuid"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
)

func canViewInternalMaps(r *request) bool {
	return r.Role == "admin" || r.Role == "staff"
}

func mapInfo(r *request) (any, error) {
	return r.one(`SELECT jsonb_build_object('items',coalesce(jsonb_agg(jsonb_build_object(
 'id',version,'category',category,'imageUrl','/api/map/image?v='||version::text,'updatedAt',updated_at,
 'title',title,'location',location,'description',description,'staffOnly',staff_only,'sortOrder',sort_order,
 'activityIds',ARRAY(SELECT activity_id FROM map_activities ma JOIN activities a ON a.id=ma.activity_id
 WHERE ma.map_id=m.version AND $1 AND ($2 OR a.status='published') ORDER BY activity_id))
 ORDER BY sort_order,updated_at,version),'[]'::jsonb)) FROM camp_map m WHERE $1 OR NOT staff_only`, canViewInternalMaps(r), r.Role == "admin")
}

func mapImage(r *request) (any, error) {
	var mime string
	var data []byte
	if err := r.tx.QueryRow(r.ctx, "SELECT mime,content FROM camp_map WHERE version::text=$1 AND ($2 OR NOT staff_only)", r.Query("v"), canViewInternalMaps(r)).Scan(&mime, &data); err != nil {
		return nil, err
	}
	r.Set("Cache-Control", "private, no-store")
	r.Set("Content-Type", mime)
	r.Set("X-Content-Type-Options", "nosniff")
	return nil, r.Send(data)
}

type mapMetadata struct {
	Title, Location, Description string
	StaffOnly                    *bool
	SortOrder                    int
	ActivityIDs                  []string
}

func uploadMap(r *request) (any, error) {
	category, id := r.Query("category", "camp"), r.Query("id")
	if category != "activity" && category != "camp" {
		return nil, invalid("category")
	}
	var m mapMetadata
	if json.Unmarshal([]byte(r.FormValue("metadata")), &m) != nil || strings.TrimSpace(m.Title) == "" || len([]rune(m.Title)) > 120 || len(m.Description) > 8000 || len(m.Location) > 1000 || m.SortOrder < 0 || m.SortOrder > 99999 || len(m.ActivityIDs) > 500 || (category == "camp" && len(m.ActivityIDs) > 0) {
		return nil, invalid("metadata")
	}
	staffOnly := category == "activity"
	if m.StaffOnly != nil {
		staffOnly = *m.StaffOnly
	}
	if id != "" {
		if err := r.tx.QueryRow(r.ctx, "SELECT version::text FROM camp_map WHERE version::text=$1 AND category=$2 FOR UPDATE", id, category).Scan(&id); err != nil {
			return nil, err
		}
	}
	form, err := r.MultipartForm()
	if err != nil {
		return nil, invalid("image")
	}
	if id == "" || len(form.File["image"]) > 0 {
		mime, data, err := mapFile(r)
		if err != nil {
			return nil, err
		}
		if id == "" {
			err = r.tx.QueryRow(r.ctx, `INSERT INTO camp_map(mime,content,category) VALUES($1,$2,$3) RETURNING version::text`, mime, data, category).Scan(&id)
		} else {
			err = r.exec("UPDATE camp_map SET mime=$2,content=$3 WHERE version=$1", id, mime, data)
		}
		if err != nil {
			return nil, err
		}
	}
	if err := r.exec(`UPDATE camp_map SET title=$2,location=$3,description=$4,staff_only=$5,sort_order=$6,updated_at=now() WHERE version=$1`, id, strings.TrimSpace(m.Title), strings.TrimSpace(m.Location), strings.TrimSpace(m.Description), staffOnly, m.SortOrder); err != nil {
		return nil, err
	}
	if _, err := r.tx.Exec(r.ctx, "DELETE FROM map_activities WHERE map_id=$1", id); err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(m.ActivityIDs))
	for i, raw := range m.ActivityIDs {
		ids[i], err = uuid.Parse(raw)
		if err != nil {
			return nil, invalid("activityIds")
		}
	}
	result, err := r.tx.Exec(r.ctx, `INSERT INTO map_activities SELECT $1,id FROM activities WHERE id=ANY($2::uuid[])`, id, ids)
	if err != nil {
		return nil, err
	}
	if result.RowsAffected() != int64(len(ids)) {
		return nil, invalid("activityIds")
	}
	return mapInfo(r)
}

func mapFile(r *request) (string, []byte, error) {
	const limit = 8 << 20
	file, err := r.FormFile("image")
	if err != nil || file.Size > limit {
		return "", nil, invalid("image")
	}
	stream, err := file.Open()
	if err != nil {
		return "", nil, err
	}
	defer stream.Close()
	data, err := io.ReadAll(io.LimitReader(stream, limit+1))
	if err != nil {
		return "", nil, err
	}
	if len(data) > limit {
		return "", nil, invalid("image")
	}
	mime := http.DetectContentType(data)
	// Bound decoded memory and reject truncated or mislabeled files.
	config, decode := jpeg.DecodeConfig, jpeg.Decode
	if mime == "image/png" {
		config, decode = png.DecodeConfig, png.Decode
	} else if mime != "image/jpeg" {
		return "", nil, invalid("image")
	}
	size, err := config(bytes.NewReader(data))
	if err != nil || size.Height < 1 || size.Width < 1 || size.Width > 16000000/size.Height {
		return "", nil, invalid("image")
	}
	if _, err = decode(bytes.NewReader(data)); err != nil {
		return "", nil, invalid("image")
	}
	return mime, data, nil
}

func removeMap(r *request) (any, error) {
	id := r.Query("id")
	if id == "" {
		return nil, invalid("id")
	}
	return r.noContent(r.exec("DELETE FROM camp_map WHERE version::text=$1", id))
}

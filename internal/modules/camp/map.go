package camp

import (
	"bytes"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
)

func mapInfo(r *request) (any, error) {
	return r.one(`SELECT jsonb_build_object('items',coalesce(jsonb_agg(jsonb_build_object(
 'id',version,'category',category,'imageUrl','/api/map/image?v='||version::text,'updatedAt',updated_at)
 ORDER BY updated_at,version),'[]'::jsonb)) FROM camp_map`)
}

func mapImage(r *request) (any, error) {
	var mime string
	var data []byte
	if err := r.tx.QueryRow(r.ctx, "SELECT mime,content FROM camp_map WHERE version::text=$1", r.Query("v")).Scan(&mime, &data); err != nil {
		return nil, err
	}
	r.Set("Content-Type", mime)
	r.Set("X-Content-Type-Options", "nosniff")
	return nil, r.Send(data)
}

func uploadMap(r *request) (any, error) {
	category := r.Query("category", "camp")
	if category != "camp" && category != "activity" {
		return nil, invalid("category")
	}
	const limit = 8 << 20
	file, err := r.FormFile("image")
	if err != nil || file.Size > limit {
		return nil, invalid("image")
	}
	stream, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	data, err := io.ReadAll(io.LimitReader(stream, limit+1))
	if err != nil {
		return nil, err
	}
	if len(data) > limit {
		return nil, invalid("image")
	}
	mime := http.DetectContentType(data)
	// Bound decoded memory and reject truncated or mislabeled files.
	config, decode := jpeg.DecodeConfig, jpeg.Decode
	if mime == "image/png" {
		config, decode = png.DecodeConfig, png.Decode
	} else if mime != "image/jpeg" {
		return nil, invalid("image")
	}
	size, err := config(bytes.NewReader(data))
	if err != nil || size.Height < 1 || size.Width < 1 || size.Width > 16000000/size.Height {
		return nil, invalid("image")
	}
	if _, err = decode(bytes.NewReader(data)); err != nil {
		return nil, invalid("image")
	}
	if err = r.exec(`INSERT INTO camp_map(mime,content,category) VALUES($1,$2,$3)`, mime, data, category); err != nil {
		return nil, err
	}
	return mapInfo(r)
}

func removeMap(r *request) (any, error) {
	id := r.Query("id")
	if id == "" {
		return nil, invalid("id")
	}
	return r.noContent(r.exec("DELETE FROM camp_map WHERE version::text=$1", id))
}

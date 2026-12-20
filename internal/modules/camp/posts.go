package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"

	"slices"
	"strings"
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

func posts(r *request) (any, error) {
	if r.Method() == "GET" {
		return r.list(postQuery+`WHERE ($1::text='' OR a.content->>'status'=$1) AND ($2::text='' OR a.content->>'pinned'=$2) ORDER BY coalesce((a.content->>'pinned')::boolean,false) DESC,a.created_at DESC`, r.Query("status"), r.Query("pinned"))
	}
	b := announcement{Status: "published"}
	id := r.id()

	if id != "" {
		if err := r.tx.QueryRow(r.ctx, "SELECT content FROM camp_posts WHERE id=$1 FOR UPDATE", id).Scan(&b); err != nil {
			return nil, err
		}
	}
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	if strings.TrimSpace(b.Title) == "" || (b.Status == "published" && strings.TrimSpace(b.Message) == "") || !slices.Contains([]string{"published", "draft"}, b.Status) || !slices.Contains([]string{"staff", "all", "participants", "groups", "departments"}, b.Audience) || b.Audience == "groups" && len(b.Groups) == 0 || b.Audience == "departments" && len(b.Departments) == 0 {
		return nil, invalid("announcement")
	}
	// Ignore delivery flags from older clients.
	b.SendLine = false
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
	return r.one(postQuery+" WHERE a.id=$1", id)
}

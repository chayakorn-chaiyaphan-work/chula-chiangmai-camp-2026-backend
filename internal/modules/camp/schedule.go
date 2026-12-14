package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"slices"
	"strings"
	"time"
)

func editActivity(r *request) (any, error) {
	id := r.id()
	if r.Method() == "DELETE" {
		return r.noContent(r.exec("UPDATE activities SET status='cancelled' WHERE id=$1", id))
	}
	var b struct {
		Name, Status, Location, StaffNotes string
		StartsAt, EndsAt                   time.Time
		ResponsibleDepartments             []string
		CampDay                            int
	}
	b.Status = "draft"
	b.ResponsibleDepartments = []string{}
	if id != "" {
		err := r.tx.QueryRow(r.ctx, `SELECT a.name,a.status,a.location,coalesce(d.notes,a.description),a.starts_at,a.ends_at,coalesce(d.departments,'{}'),coalesce(d.camp_day,1) FROM activities a LEFT JOIN schedule_details d ON a.id=d.activity_id WHERE a.id=$1 FOR UPDATE OF a`, id).Scan(&b.Name, &b.Status, &b.Location, &b.StaffNotes, &b.StartsAt, &b.EndsAt, &b.ResponsibleDepartments, &b.CampDay)
		if err != nil {
			return nil, err
		}
	}
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	if strings.TrimSpace(b.Name) == "" || b.CampDay < 1 || b.StartsAt.IsZero() || !b.EndsAt.After(b.StartsAt) || !slices.Contains([]string{"draft", "published", "cancelled"}, b.Status) {
		return nil, invalid("activity")
	}
	for _, d := range b.ResponsibleDepartments {
		if !slices.Contains(departments, d) {
			return nil, invalid("responsibleDepartments")
		}
	}
	if id == "" {
		err := r.tx.QueryRow(r.ctx, "INSERT INTO activities(name,location,starts_at,ends_at,status,created_by) VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text", b.Name, b.Location, b.StartsAt, b.EndsAt, b.Status, r.UserID).Scan(&id)
		if err != nil {
			return nil, err
		}
		r.Status(201)
	} else if err := r.exec("UPDATE activities SET name=$1,location=$2,starts_at=$3,ends_at=$4,status=$5 WHERE id=$6", b.Name, b.Location, b.StartsAt, b.EndsAt, b.Status, id); err != nil {
		return nil, err
	}
	err := r.exec(`INSERT INTO schedule_details VALUES($1,$2,$3,$4) ON CONFLICT(activity_id) DO UPDATE SET camp_day=excluded.camp_day,departments=excluded.departments,notes=excluded.notes`, id, b.CampDay, b.ResponsibleDepartments, b.StaffNotes)
	if err != nil {
		return nil, err
	}
	return r.one(mainQuery+" WHERE a.id=$1", id)
}

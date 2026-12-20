package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"strings"
	"time"
)

const facultyJoin = `LEFT JOIN faculty_results f ON p.id=f.person_id AND concat(f.results->>'faculty1',f.results->>'faculty2',f.results->>'faculty3') ~ '[^[:space:]]'`

func myResults(r *request) (any, error) {
	if r.Role == "staff" {
		return nil, response.Forbidden("participants only")
	}
	return r.one(`SELECT CASE WHEN s.reveal_at IS NULL OR s.reveal_at>now() THEN jsonb_build_object('status','pending','revealAt',s.reveal_at)
 ELSE jsonb_build_object('status','revealed','revealedAt',s.reveal_at,'results',f.results) END
 FROM camp_people p CROSS JOIN camp_settings s `+facultyJoin+` WHERE p.user_id=$1 AND p.kind='participant'`, r.UserID)
}
func facultyList(r *request) (any, error) {
	return r.one(`SELECT jsonb_build_object('reveal',(SELECT jsonb_build_object('revealAt',reveal_at,'revealed',coalesce(now()>=reveal_at,false)) FROM camp_settings),
 'summary',jsonb_build_object('missing',count(*)-count(f.person_id),'withResults',count(f.person_id),'total',count(*)),
 'items',coalesce(jsonb_agg(jsonb_build_object('participant',`+personRef+`,'results',f.results,'camperCode',p.code) ORDER BY p.full_name)
 FILTER(WHERE CASE $1::text WHEN 'missing' THEN f.person_id IS NULL WHEN 'with' THEN f.person_id IS NOT NULL ELSE true END),'[]'))
 FROM people_status p `+facultyJoin+` WHERE p.kind='participant' AND NOT p.suspended AND ($2::text='' OR p.group_id::text=$2) AND concat_ws(' ',p.full_name,p.profile->>'nickname',p.group_name,p.code) ILIKE '%'||$3::text||'%'`, r.Query("has"), r.Query("groupId"), r.Query("q"))
}
func editResult(r *request) (any, error) {
	var result struct {
		First  *string `json:"faculty1"`
		Second *string `json:"faculty2"`
		Third  *string `json:"faculty3"`
	}
	if err := response.DecodeJSON(r, &result); err != nil {
		return nil, err
	}
	hasResult := false
	for _, field := range []**string{&result.First, &result.Second, &result.Third} {
		if *field != nil {
			v := strings.TrimSpace(**field)
			if v == "" {
				*field = nil
			} else {
				*field = &v
				hasResult = true
			}
		}
	}
	if !hasResult {
		_, err := r.tx.Exec(r.ctx, "DELETE FROM faculty_results WHERE person_id=$1", r.Params("participantId"))
		return result, err
	}
	return result, r.exec(`INSERT INTO faculty_results(person_id,results) SELECT id,$2::jsonb FROM camp_people WHERE id=$1 AND kind='participant' ON CONFLICT(person_id) DO UPDATE SET results=excluded.results`, r.Params("participantId"), result)
}
func reveal(r *request) (any, error) {
	var b struct{ RevealAt *time.Time }
	if strings.HasSuffix(r.Route().Path, "/now") {
		// Use the same clock as the visibility checks in myResults and facultyList.
		return r.one("UPDATE camp_settings SET reveal_at=now() RETURNING jsonb_build_object('revealAt',reveal_at)")
	}
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	return r.one("UPDATE camp_settings SET reveal_at=$1 RETURNING jsonb_build_object('revealAt',reveal_at)", b.RevealAt)
}

func hasFaculty(fields map[string]any) bool {
	for _, key := range []string{"faculty1", "faculty2", "faculty3"} {
		if v, ok := fields[key].(string); ok && strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

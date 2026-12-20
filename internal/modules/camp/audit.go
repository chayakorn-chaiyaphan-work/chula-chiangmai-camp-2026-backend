package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/session"

	"sort"
)

func (api *API) viewAs(r *request) (any, error) {
	if r.Method() == "POST" {
		return nil, response.Forbidden("real account preview is disabled")
	}
	token, expires, err := api.Tokens.SwitchView(session.Token(r), nil)
	if err != nil {
		return nil, response.Unauthorized("invalid session")
	}
	api.Cookies.Set(r, token, expires)
	return r.noContent(nil)
}
func auditLog(r *request) (any, error) {
	return r.list(`SELECT jsonb_build_object('id',a.id,'kind',a.kind,'action',a.action,'actorName',u.display_name,'actorRole',u.role,'impersonatingName',v.display_name,'targetType',a.action,'targetName',coalesce(p.profile->>'nickname',a.target),'category',a.category,'createdAt',a.created_at)
 FROM camp_audit a LEFT JOIN users u ON u.id=a.actor LEFT JOIN users v ON v.id=a.viewing_as LEFT JOIN camp_people p ON p.id::text=a.target
 WHERE ($1::text='' OR a.kind=$1) AND ($2::text='' OR a.category=$2) AND concat_ws(' ',u.display_name,p.profile->>'nickname',a.target) ILIKE '%'||$3::text||'%'
 AND ($4::text='' OR (a.created_at,a.id)<(SELECT created_at,id FROM camp_audit WHERE id::text=$4)) ORDER BY a.created_at DESC,a.id DESC LIMIT 100`, r.Query("kind"), r.Query("category"), r.Query("q"), r.Query("cursor"))
}
func reports(r *request) (any, error) {
	kind := r.Params("type")
	queries := map[string]string{
		"medical":  `SELECT jsonb_build_object('name',full_name,'group',group_name,'medicalConditions',profile->>'medicalConditions','drugAllergies',profile->>'drugAllergies','foodAllergies',profile->>'foodAllergies') FROM people_status WHERE NOT suspended`,
		"meals":    `SELECT jsonb_build_object('dietType',coalesce(profile->>'dietType','none'),'type',kind,'count',count(*)) FROM people_status WHERE NOT suspended AND presence='in_camp' GROUP BY kind,profile->>'dietType'`,
		"scores":   `SELECT jsonb_build_object('group',g.name,'rank',s.rank,'totalScore',s.total) FROM camp_rank s JOIN groups g ON s.id=g.id ORDER BY s.rank,` + groupOrder,
		"roster":   `SELECT jsonb_build_object('name',full_name,'nickname',profile->>'nickname','type',kind,'code',code,'group',group_name,'phone',profile->>'phone') FROM people_status WHERE NOT suspended`,
		"checkins": `SELECT jsonb_build_object('name',p.full_name,'type',p.kind,'group',p.group_name,'status',p.presence,'round',d.label,'checkedInAt',c.created_at) FROM people_status p LEFT JOIN rounds d ON true LEFT JOIN checkins c ON c.person=p.id AND c.round_id=d.id AND c.cancelled_at IS NULL WHERE NOT p.suspended`,
	}
	query, ok := queries[kind]
	if !ok {
		return nil, invalid("type")
	}
	items, err := r.list(query)
	if err != nil {
		return nil, err
	}
	r.Set("Cache-Control", "private, no-store")
	switch r.Query("format", "json") {
	case "json":
		return items, r.audit("export", "report", kind, "json")
	case "xlsx":
		if err = r.audit("export", "report", kind, "export"); err != nil {
			return nil, err
		}
		headers := []string{}
		if len(items) > 0 {
			for field := range items[0] {
				headers = append(headers, field)
			}
		}
		sort.Strings(headers)
		rows := [][]any{}
		for _, item := range items {
			row := []any{}
			for _, key := range headers {
				row = append(row, item[key])
			}
			rows = append(rows, row)
		}
		return workbook(r, kind, headers, rows)
	default:
		return nil, invalid("format")
	}
}

func previewLog(r *request) (any, error) {
	switch r.Params("event") {
	case "enter", "exit":
	default:
		return nil, invalid("event")
	}
	switch r.Params("role") {
	case "participant", "mentor", "activity", "staff":
	default:
		return nil, invalid("role")
	}
	return r.noContent(r.audit("view", "preview/"+r.Params("event"), r.Params("role"), "preview"))
}

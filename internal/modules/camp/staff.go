package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"slices"
	"strings"
)

const mainQuery = `SELECT jsonb_build_object('id',a.id,'name',a.name,'campDay',coalesce(d.camp_day,1),'startsAt',a.starts_at,'endsAt',a.ends_at,'location',a.location,'responsibleDepartments',coalesce(d.departments,'{}'),'staffNotes',coalesce(d.notes,a.description),'status',a.status) FROM activities a LEFT JOIN schedule_details d ON a.id=d.activity_id `

func schedule(r *request) (any, error) {
	if r.Role == "participant" {
		return nil, response.Forbidden("staff required")
	}
	return r.list(mainQuery+` WHERE ($1::boolean OR a.status='published') AND ($2::text='' OR coalesce(d.camp_day,1)::text=$2) ORDER BY a.starts_at`, strings.HasPrefix(r.Route().Path, "/admin/"), r.Query("day"))
}
func staffHome(r *request) (any, error) {
	if r.Role == "participant" {
		return nil, response.Forbidden("staff required")
	}
	return r.one(`SELECT jsonb_build_object('greetingName',coalesce(p.profile->>'nickname',u.display_name),
 'myGroup',CASE WHEN 'GROUP'=ANY(p.departments) AND g.id IS NOT NULL THEN jsonb_build_object('group',`+groupJSON+`,'rank',s.rank,'totalScore',s.total,'attentionCount',(SELECT count(*) FROM camp_people c WHERE c.group_id=g.id AND c.kind='participant' AND NOT c.suspended AND (c.profile->>'dietType' IN ('halal','vegetarian','jay') OR concat(c.profile->>'medicalConditions',c.profile->>'foodAllergies',c.profile->>'drugAllergies')<>'')),'memberCount',(SELECT count(*) FROM camp_people WHERE group_id=g.id AND kind='participant' AND NOT suspended)) END,
 'special',CASE WHEN 'ACTIVITY'=ANY(p.departments) THEN (SELECT jsonb_build_object('open',count(*) FILTER(WHERE closes_at>now()),'draft',count(*) FILTER(WHERE opened_at IS NULL),'groupsSubmitted',(SELECT count(distinct group_id) FROM submissions)) FROM special_activities WHERE deleted_at IS NULL) END,
 'presenceSummary',(SELECT jsonb_build_object('participants',count(*) FILTER(WHERE kind='participant' AND presence='in_camp'),'staff',count(*) FILTER(WHERE kind='staff' AND presence='in_camp')) FROM people_status WHERE NOT suspended),
 'nextActivity',(`+mainQuery+` WHERE a.starts_at>now() AND a.status='published' ORDER BY a.starts_at LIMIT 1))
 FROM users u LEFT JOIN camp_people p ON p.user_id=u.id LEFT JOIN groups g ON g.id=p.group_id LEFT JOIN camp_rank s ON s.id=g.id WHERE u.id=$1`, r.UserID)
}

const directoryItem = `jsonb_build_object('id',p.id,'name',p.full_name,'nickname',p.profile->>'nickname','type',p.kind,'groupName',p.group_name,'departments',p.departments,'pictureUrl',p.picture,
'tags',array_remove(ARRAY[
CASE WHEN p.profile->>'dietType' IN ('halal','vegetarian','jay') THEN p.profile->>'dietType' END,
CASE WHEN coalesce(p.profile->>'foodAllergies','')<>'' THEN 'food_allergy' END,
CASE WHEN p.profile->>'foodAllergies' ~* '(seafood|shrimp|อาหารทะเล|กุ้ง|ปู)' THEN 'seafood_allergy' END,
CASE WHEN p.profile->>'foodAllergies' ~* '(nut|ถั่ว)' THEN 'nut_allergy' END,
CASE WHEN coalesce(p.profile->>'medicalConditions','')<>'' THEN 'medical_condition' END,
CASE WHEN coalesce(p.profile->>'drugAllergies','')<>'' THEN 'drug_allergy' END],NULL))`

func directory(r *request) (any, error) {
	own := strings.HasPrefix(r.Route().Path, "/staff/my-group/")
	kind := r.Query("type", "all")
	group := r.Query("groupId")
	if own {
		if err := r.department("GROUP"); err != nil {
			return nil, err
		}
		if err := r.tx.QueryRow(r.ctx, "SELECT group_id::text FROM camp_people WHERE user_id=$1 AND group_id IS NOT NULL", r.UserID).Scan(&group); err != nil {
			return nil, err
		}
		kind = "participant"
	} else if r.Role == "participant" {
		return nil, response.Forbidden("staff required")
	} else if r.Role == "staff" {
		var detailed bool
		if err := r.tx.QueryRow(r.ctx, "SELECT EXISTS(SELECT FROM camp_people WHERE user_id=$1 AND kind='staff' AND departments && ARRAY['GROUP','ACTIVITY'] AND NOT suspended AND purged_at IS NULL)", r.UserID).Scan(&detailed); err != nil {
			return nil, err
		}
		if !detailed {
			items, err := r.list(`SELECT jsonb_build_object('id',p.id,'name',p.full_name,'nickname',p.profile->>'nickname','type',p.kind,'groupName',p.group_name,'departments',p.departments,'pictureUrl',p.picture) FROM people_status p`+personFilter+" ORDER BY p.full_name", kind, group, r.Query("department"), r.Query("q"))
			return object{"items": items, "total": len(items)}, err
		}
	}
	rows, err := r.list("SELECT "+directoryItem+" FROM people_status p"+personFilter+" ORDER BY p.full_name", kind, group, r.Query("department"), r.Query("q"))
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	meals := map[string]map[string]int{}
	items := []object{}
	for _, row := range rows {
		tags, _ := row["tags"].([]any)
		if own && r.Query("attention") == "true" && len(tags) == 0 {
			continue
		}
		match := true
		for _, filter := range r.Request().URI().QueryArgs().PeekMulti("tags") {
			for _, tag := range strings.Split(string(filter), ",") {
				if tag != "" && !slices.Contains(tags, any(tag)) {
					match = false
				}
			}
		}
		for _, tag := range tags {
			counts[tag.(string)]++
		}
		if !match {
			continue
		}
		items = append(items, row)
		diet := "none"
		for _, tag := range tags {
			if tag == "halal" || tag == "vegetarian" || tag == "jay" {
				diet = tag.(string)
			}
		}
		if meals[diet] == nil {
			meals[diet] = map[string]int{"total": 0, "participants": 0, "staff": 0}
		}
		meals[diet]["total"]++
		if row["type"] == "staff" {
			meals[diet]["staff"]++
		} else {
			meals[diet]["participants"]++
		}
	}
	if own {
		return items, nil
	}
	if kind != "all" {
		meals = nil
	}
	return object{"items": items, "counts": counts, "total": len(items), "mealSummary": meals}, nil
}
func personDetail(r *request) (any, error) {
	if err := r.department("GROUP", "ACTIVITY"); err != nil {
		return nil, err
	}
	kind := "participant"
	if strings.Contains(r.Route().Path, "/staff/") {
		kind = "staff"
	}
	data, err := r.one(`SELECT p.profile || jsonb_build_object('id',p.id,'departments',p.departments,'group',CASE WHEN g.id IS NOT NULL THEN `+groupJSON+` END,'presence',`+presenceItem+`)
 ||CASE WHEN $3::boolean AND p.kind='participant' THEN jsonb_build_object('camperCode',p.code,'lineLinkedAt',p.linked_at) WHEN ($3 OR p.user_id=$4) AND p.kind='staff' THEN jsonb_build_object('staffCode',p.code) ELSE '{}'::jsonb END
 FROM people_status p LEFT JOIN groups g ON g.id=p.group_id WHERE p.id=$1 AND p.kind=$2 AND ($3 OR NOT p.suspended)`, r.id(), kind, r.Role == "admin", r.UserID)
	if err == nil && r.ActorID == r.UserID {
		err = r.audit("view", kind+".detail", r.id(), "health")
	}
	return data, err
}

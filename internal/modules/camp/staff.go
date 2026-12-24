package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"strings"
)

const mainFields = `jsonb_build_object('id',a.id,'name',a.name,'campDay',coalesce(d.camp_day,1),'startsAt',a.starts_at,'endsAt',CASE WHEN d.open_end THEN NULL ELSE a.ends_at END,'targetEnd',d.target_end,'support',d.support,'location',a.location,'responsibleDepartments',coalesce(d.departments,'{}'),'staffNotes',coalesce(d.notes,a.description),'status',a.status)`
const mainFrom = ` FROM activities a LEFT JOIN schedule_details d ON a.id=d.activity_id `
const mainQuery = `SELECT ` + mainFields + mainFrom

func schedule(r *request) (any, error) {
	if r.Role == "participant" {
		return nil, response.Forbidden("staff required")
	}
	return r.jsonList(`SELECT `+mainFields+` || jsonb_build_object('departmentPlans', coalesce((
 SELECT jsonb_object_agg(plan.key,plan.value)
 FROM jsonb_each(d.department_plans) plan
 WHERE plan.key IN (SELECT unnest(departments) FROM camp_people WHERE user_id=$3 AND kind='staff' AND NOT suspended)
 ),'{}'::jsonb))`+mainFrom+` WHERE ($1::boolean OR a.status='published') AND ($2::text='' OR coalesce(d.camp_day,1)::text=$2) ORDER BY a.starts_at`, strings.HasPrefix(r.Route().Path, "/admin/"), r.Query("day"), r.UserID)
}
func staffHome(r *request) (any, error) {
	if r.Role == "participant" {
		return nil, response.Forbidden("staff required")
	}
	return r.one(`SELECT jsonb_build_object('greetingName',coalesce(p.profile->>'nickname',u.display_name),
 'myGroup',CASE WHEN 'GROUP'=ANY(p.departments) AND g.id IS NOT NULL THEN jsonb_build_object('group',`+groupJSON+`,'rank',s.rank,'totalScore',s.total,'attentionCount',(SELECT count(*) FROM camp_people c WHERE c.group_id=g.id AND c.kind='participant' AND NOT c.suspended AND (c.profile->>'dietType' IN ('halal','vegetarian','jay') OR concat(c.profile->>'medicalConditions',c.profile->>'foodAllergies',c.profile->>'drugAllergies')<>'')),'memberCount',(SELECT count(*) FROM camp_people WHERE group_id=g.id AND kind='participant' AND NOT suspended)) END,
 'special',CASE WHEN 'ACTIVITY'=ANY(p.departments) THEN (SELECT jsonb_build_object('open',count(*) FILTER(WHERE closes_at>now()),'draft',count(*) FILTER(WHERE opened_at IS NULL),'groupsSubmitted',(SELECT count(distinct group_id) FROM submissions)) FROM special_activities WHERE deleted_at IS NULL) END,
 'presenceSummary',(`+presenceSummary+`),
 'openActivities',(SELECT coalesce(jsonb_agg(jsonb_build_object('id',a.id,'title',a.content->>'title','closesAt',a.closes_at,
 'submitted',EXISTS(SELECT FROM submissions b WHERE b.activity_id=a.id AND b.group_id=g.id AND b.status IN ('pending','approved'))) ORDER BY a.closes_at),'[]')
 FROM special_activities a WHERE a.deleted_at IS NULL AND a.opened_at IS NOT NULL AND a.closes_at>now()
 AND p.departments && ARRAY['GROUP','ACTIVITY']::text[] AND (SELECT (settings#>>'{features,specialActivities}')::boolean FROM camp_settings)),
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
		if err := r.db().QueryRow(r.ctx, "SELECT group_id::text FROM camp_people WHERE user_id=$1 AND group_id IS NOT NULL", r.UserID).Scan(&group); err != nil {
			return nil, err
		}
		kind = "participant"
	} else if r.Role != "staff" && r.Role != "admin" {
		return nil, response.Forbidden("staff required")
	}
	query, err := r.rosterSearch()
	if err != nil {
		return nil, err
	}
	// The presence marker is internal to meal counting. Keep the shared directory projection unchanged.
	rows, err := r.list("SELECT "+directoryItem+` || jsonb_build_object('_inCamp',p.presence='in_camp') FROM people_status p`+personFilter+" ORDER BY p.full_name", kind, group, r.Query("department"), query)
	if err != nil {
		return nil, err
	}
	filters := directoryTags(r.Request().URI().QueryArgs().PeekMulti("tags"))
	result := filterDirectory(rows, filters, own && r.Query("attention") == "true", !own && kind == "all")
	if own {
		return result.Items, nil
	}
	return result, nil
}

func personDetail(r *request) (any, error) {
	if r.Role != "staff" && r.Role != "admin" {
		return nil, response.Forbidden("staff required")
	}
	kind := "participant"
	if strings.Contains(r.Route().Path, "/staff/") {
		kind = "staff"
	}
	data, err := r.one(`SELECT p.profile || jsonb_build_object('id',p.id,'room',`+roomJSON+`,'pictureUrl',p.picture,'departments',p.departments,'group',CASE WHEN g.id IS NOT NULL THEN `+groupJSON+` END,'presence',`+presenceItem+`)
 ||CASE WHEN $3::boolean AND p.kind='participant' THEN jsonb_build_object('camperCode',p.code,'lineLinkedAt',p.linked_at,'linkedUserId',p.user_id) WHEN ($3 OR p.user_id=$4) AND p.kind='staff' THEN jsonb_build_object('staffCode',p.code) ELSE '{}'::jsonb END
 FROM people_status p LEFT JOIN groups g ON g.id=p.group_id WHERE p.id=$1 AND p.kind=$2 AND ($3 OR NOT p.suspended)`, r.id(), kind, r.Role == "admin", r.UserID)
	if err == nil && r.ActorID == r.UserID {
		err = r.audit("view", kind+".detail", r.id(), "health")
		if err == nil && (text(data, "phone") != "" || text(data, "emergencyContactPhone") != "") {
			err = r.audit("view", kind+".detail", r.id(), "contact")
		}
	}
	return data, err
}

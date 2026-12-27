package camp

import "github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"

const friend = `jsonb_build_object('userId',coalesce(p.user_id,p.id),'firstName',p.profile->>'firstName','nickname',p.profile->>'nickname',
'school',p.profile->>'school','grade',p.profile->>'grade','pictureUrl',coalesce(u.picture_url,''))`
const peers = ` FROM camp_people p LEFT JOIN users u ON u.id=p.user_id WHERE p.group_id=(SELECT group_id FROM camp_people WHERE user_id=$1)
 AND p.kind='participant' AND NOT p.suspended AND p.user_id IS DISTINCT FROM $1`

const emergencyFields = `'emergencyPhones',CASE WHEN (cfg.settings#>>'{features,emergencyButton}')::boolean THEN array_remove(ARRAY[nullif(cfg.settings->>'emergencyPhone',''),nullif(cfg.settings->>'emergencyPhone2','')],NULL) END,
 'emergencyNurses',CASE WHEN (cfg.settings#>>'{features,emergencyButton}')::boolean THEN (
   SELECT jsonb_agg(jsonb_build_object('name',n.profile->>'nickname','phone',n.profile->>'phone','label',contact.label) ORDER BY n.code)
   FROM (VALUES ('P076','ชาย'),('P078','หญิง')) contact(code,label)
   JOIN camp_people n ON n.code=contact.code
   WHERE n.kind='staff' AND 'NURSE'=ANY(n.departments) AND NOT n.suspended AND n.purged_at IS NULL
     AND n.profile->>'phone' ~ '^0[0-9]{9}$'
 ) END`

func staffEmergency(r *request) (any, error) {
	if r.Role != "staff" && r.Role != "admin" {
		return nil, response.Forbidden("staff only")
	}
	return r.one(`SELECT jsonb_build_object(` + emergencyFields + `) FROM camp_settings cfg`)
}

func myGroup(r *request) (any, error) {
	if r.Role == "staff" {
		return nil, response.Forbidden("participants only")
	}
	return r.one(`SELECT jsonb_build_object('group',`+groupJSON+`,'totalScore',s.total,'rank',CASE WHEN (cfg.settings->>'scoreboardVisible')::boolean THEN s.rank END,
 `+emergencyFields+`,
 'mentor',team.members->0,'mentors',coalesce(team.members,'[]'),
 'participantCount',(SELECT count(*) FROM camp_people p WHERE p.group_id=g.id AND p.kind='participant' AND NOT p.suspended), 'members',coalesce((SELECT jsonb_agg(`+friend+` ORDER BY p.id) `+peers+`),'[]'))
 FROM camp_people self JOIN groups g ON self.group_id=g.id JOIN camp_rank s ON s.id=g.id CROSS JOIN camp_settings cfg
 CROSS JOIN LATERAL (
   SELECT jsonb_agg(jsonb_build_object(
     'userId',m.user_id,'pictureUrl',coalesce(mu.picture_url,''),'nickname',m.profile->>'nickname',
     'phone',CASE WHEN (cfg.settings#>>'{features,emergencyButton}')::boolean THEN m.profile->>'phone' END
   ) ORDER BY m.code,m.id) AS members
   FROM camp_people m LEFT JOIN users mu ON mu.id=m.user_id
   WHERE m.kind='staff' AND NOT m.suspended AND m.group_id=g.id
 ) team WHERE self.user_id=$1`, r.UserID)
}
func member(r *request) (any, error) {
	if r.Role == "staff" {
		return nil, response.Forbidden("participants only")
	}
	return r.one("SELECT "+friend+peers+` AND coalesce(p.user_id,p.id)=$2 AND (SELECT (settings#>>'{features,friendProfiles}')::boolean FROM camp_settings)`, r.UserID, r.Params("userId"))
}
func scoreboard(r *request) (any, error) {
	return r.one(`SELECT jsonb_build_object('visible',v,'entries',CASE WHEN v THEN coalesce((SELECT jsonb_agg(jsonb_build_object('group',`+groupJSON+`,'totalScore',s.total,'rank',s.rank) ORDER BY s.rank,`+groupOrder+`) FROM groups g JOIN camp_rank s ON s.id=g.id),'[]') ELSE '[]'::jsonb END)
 FROM (SELECT $1::boolean OR (settings->>'scoreboardVisible')::boolean AS v FROM camp_settings) cfg`, r.Role != "participant")
}

const postFields = `a.content||jsonb_build_object('id',a.id,'createdByName',author.display_name,'publishedAt',a.published_at,'deliveryStatus',a.delivery,'recipientCount',a.recipient_count)`
const audience = `(CASE a.content->>'audience' WHEN 'all' THEN true WHEN 'participants' THEN p.kind='participant' WHEN 'staff' THEN p.kind='staff'
 WHEN 'groups' THEN a.content->'audienceGroupIds' ? p.group_id::text WHEN 'departments' THEN a.content->'audienceDepartments' ?| p.departments ELSE false END)`

func announcements(r *request) (any, error) {
	return r.jsonList("SELECT "+postFields+` FROM camp_posts a JOIN users author ON author.id=a.author LEFT JOIN camp_people p ON p.user_id=$1
 WHERE a.published_at IS NOT NULL AND `+audience+` ORDER BY coalesce((a.content->>'pinned')::boolean,false) DESC,a.published_at DESC`, r.UserID)
}

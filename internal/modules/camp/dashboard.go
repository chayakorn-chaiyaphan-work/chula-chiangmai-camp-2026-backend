package camp

import "strings"

func dashboard(r *request) (any, error) {
	return r.one(`WITH current AS (SELECT id,camp_day FROM rounds` + currentRound + `),
 missing AS (SELECT p.* FROM camp_people p CROSS JOIN current d WHERE NOT p.suspended AND NOT EXISTS(SELECT FROM checkins c WHERE c.person=p.id AND c.round_id=d.id AND cancelled_at IS NULL))
 SELECT jsonb_build_object('campDay',(SELECT camp_day FROM current),
 'currentCheckinRound',(` + roundQuery + ` WHERE d.id=(SELECT id FROM current)),
 'missingStaff',(SELECT count(*) FROM missing WHERE kind='staff'),
 'missingByGroup',(SELECT coalesce(jsonb_agg(jsonb_build_object('groupId',group_id,'count',n)),'[]') FROM (SELECT group_id,count(*) n FROM missing WHERE kind='participant' GROUP BY group_id) totals),
 'presence',(SELECT jsonb_object_agg(kind,stats) FROM (SELECT kind,jsonb_build_object('total',count(*),'inCamp',count(*) FILTER(WHERE presence='in_camp')) stats FROM people_status WHERE NOT suspended GROUP BY kind) summaries),
 'currentActivity',(` + mainQuery + ` WHERE a.status='published' AND now()>=a.starts_at AND now()<a.ends_at ORDER BY starts_at LIMIT 1),
 'pendingSubmissions',count(*),'oldestPendingAt',min(created_at)) FROM submissions WHERE status='pending'`)
}
func search(r *request) (any, error) {
	q := strings.TrimSpace(r.Query("q"))
	if q == "" {
		return []object{}, nil
	}
	return r.list(`SELECT jsonb_build_object('id',id,'type',kind,'title',title,'subtitle',subtitle) FROM (
 SELECT id,kind,concat_ws(' ',profile->>'nickname',full_name) title,concat_ws(' ',group_name,array_to_string(departments,' ')) subtitle,code FROM people_status
 UNION ALL SELECT id,'group',name,code,code FROM groups) hits WHERE concat_ws(' ',title,subtitle,code) ILIKE '%'||$1::text||'%' ORDER BY title LIMIT 100`, q)
}

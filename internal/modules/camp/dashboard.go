package camp

import "strings"

const presenceSummary = `SELECT jsonb_build_object(
 'participantsInCamp',count(*) FILTER(WHERE kind='participant' AND presence='in_camp'),
 'participantsTotal',count(*) FILTER(WHERE kind='participant'),
 'staffInCamp',count(*) FILTER(WHERE kind='staff' AND presence='in_camp'),
 'staffTotal',count(*) FILTER(WHERE kind='staff'),
 'temporarilyOut',count(*) FILTER(WHERE presence='temporarily_out'))
 FROM people_status WHERE NOT suspended AND purged_at IS NULL`

func dashboard(r *request) (any, error) {
	return r.one(`WITH current AS (SELECT id,camp_day FROM rounds` + currentRound + `),
 missing AS (SELECT p.* FROM camp_people p CROSS JOIN current d WHERE NOT p.suspended AND NOT EXISTS(SELECT FROM checkins c WHERE c.person=p.id AND c.round_id=d.id AND cancelled_at IS NULL))
 SELECT jsonb_build_object('campDay',(SELECT camp_day FROM current),
 'currentCheckinRound',(` + roundQuery + ` WHERE d.id=(SELECT id FROM current)),
 'missingStaff',(SELECT count(*) FROM missing WHERE kind='staff'),
 'missingByGroup',(SELECT coalesce(jsonb_agg(jsonb_build_object('group',jsonb_build_object('id',group_id,'name',coalesce(g.name,'ยังไม่มีกลุ่ม')),'count',n)),'[]') FROM (SELECT group_id,count(*) n FROM missing WHERE kind='participant' GROUP BY group_id) totals LEFT JOIN groups g ON g.id=totals.group_id),
 'presence',(` + presenceSummary + `),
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

package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"
)

const personRef = `jsonb_build_object('id',p.id,'type',p.kind,'name',p.full_name,'nickname',p.profile->>'nickname','groupName',p.group_name,'department',p.departments[1],'pictureUrl',p.picture)`
const presenceItem = `jsonb_build_object('subject',` + personRef + `,'status',coalesce(p.presence,'not_arrived'),'note',p.note,'updatedAt',p.presence_time,'updatedByName',p.updated_by,'source',CASE WHEN p.checkin IS NOT NULL THEN 'checkin' WHEN p.presence_time IS NOT NULL THEN 'admin' END)`
const personFilter = ` WHERE NOT p.suspended AND ($1::text='all' OR p.kind=$1) AND ($2::text='' OR p.group_id::text=$2) AND ($3::text='' OR $3=ANY(p.departments)) AND concat_ws(' ',p.full_name,p.profile->>'nickname',p.group_name,array_to_string(p.departments,' ')) ILIKE '%'||$4::text||'%' `

func presence(r *request) (any, error) {
	if r.Role == "participant" {
		return nil, response.Forbidden("staff required")
	}
	kind := r.Query("type")
	if kind != "staff" && kind != "participant" {
		return nil, invalid("type")
	}
	query, err := r.rosterSearch()
	if err != nil {
		return nil, err
	}
	items, err := r.list("SELECT "+presenceItem+" FROM people_status p"+personFilter+" AND ($5::text='' OR coalesce(p.presence,'not_arrived')=$5) ORDER BY p.full_name", kind, r.Query("groupId"), r.Query("department"), query, r.Query("status"))
	counts := map[string]int{"in_camp": 0, "temporarily_out": 0, "left_camp": 0, "not_arrived": 0}
	for _, v := range items {
		if status := text(v, "status"); status != "" {
			counts[status]++
		}
	}
	return object{"summary": counts, "items": items}, err
}
func setPresence(r *request) (any, error) {
	var b struct{ SubjectType, SubjectID, Status, Note string }
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	switch b.Status {
	case "temporarily_out", "left_camp":
		if strings.TrimSpace(b.Note) == "" {
			return nil, response.Unprocessable("NOTE_REQUIRED", "note required")
		}
	case "not_arrived":
		if b.SubjectType != "participant" {
			return nil, invalid("status")
		}
	case "in_camp":
	default:
		return nil, invalid("status")
	}
	if err := r.exec("INSERT INTO presence_events(person,actor,status,note) SELECT id,$2,$3,$4 FROM camp_people WHERE id=$1 AND kind=$5", b.SubjectID, r.UserID, b.Status, b.Note, b.SubjectType); err != nil {
		return nil, err
	}
	return r.created(r.one("SELECT "+presenceItem+" FROM people_status p WHERE p.id=$1", b.SubjectID))
}
func history(r *request) (any, error) {
	return r.list(`SELECT jsonb_build_object('status',e.status,'note',e.note,'source',CASE WHEN e.checkin IS NULL THEN 'admin' ELSE 'checkin' END,'createdByName',u.display_name,'createdAt',e.created_at,'cancelledAt',ch.cancelled_at) FROM presence_events e JOIN camp_people p ON p.id=e.person JOIN users u ON u.id=e.actor LEFT JOIN checkins ch ON ch.id=e.checkin WHERE p.id=$1 AND p.kind=$2 ORDER BY e.id DESC`, r.id(), r.Params("type"))
}

const roundQuery = `SELECT jsonb_build_object('id',d.id,'campDay',d.camp_day,'label',d.label,'startsAt',d.starts_at,
'participants',(SELECT jsonb_build_object('checkedIn',count(ch.id),'total',count(*)) FROM camp_people p LEFT JOIN checkins ch ON ch.person=p.id AND ch.round_id=d.id AND ch.cancelled_at IS NULL WHERE NOT p.suspended AND p.kind='participant'),
'staff',(SELECT jsonb_build_object('checkedIn',count(ch.id),'total',count(*)) FROM camp_people p LEFT JOIN checkins ch ON ch.person=p.id AND ch.round_id=d.id AND ch.cancelled_at IS NULL WHERE NOT p.suspended AND p.kind='staff')) FROM rounds d `

// Only today's latest started round can be active. Closing it must not reopen an earlier round.
const todayRounds = ` (starts_at AT TIME ZONE 'Asia/Bangkok')::date=(now() AT TIME ZONE 'Asia/Bangkok')::date`
const currentRound = ` WHERE id=(SELECT id FROM rounds WHERE ` + todayRounds + `
 AND starts_at<=now() ORDER BY starts_at DESC,id LIMIT 1)
 AND id::text IS DISTINCT FROM (SELECT settings->>'lastClosedRound' FROM camp_settings)`

// Serialize round transitions with each other while allowing concurrent check-ins.
func activeRoundID(r *request, expected string) (string, error) {
	var id string
	err := r.tx.QueryRow(r.ctx, "SELECT id::text FROM rounds"+currentRound).Scan(&id)
	if err == pgx.ErrNoRows || (err == nil && expected != "" && id != expected) {
		return "", response.Conflict("ROUND_CHANGED", "round changed", nil)
	}
	return id, err
}

func closeRound(r *request) (any, error) {
	if err := r.exec("SELECT 1 FROM camp_settings FOR UPDATE"); err != nil {
		return nil, err
	}
	id, err := activeRoundID(r, r.id())
	if err != nil {
		return nil, err
	}
	return r.noContent(r.exec(`UPDATE camp_settings SET settings=jsonb_set(settings,'{lastClosedRound}',to_jsonb($1::text))`, id))
}

func rounds(r *request) (any, error) {
	if r.Method() == "POST" {
		var b struct {
			CampDay  int
			Label    string
			StartsAt *time.Time
		}
		if response.DecodeJSON(r, &b) != nil || b.CampDay < 1 || strings.TrimSpace(b.Label) == "" {
			return nil, invalid("round")
		}
		if err := r.exec("SELECT 1 FROM camp_settings FOR UPDATE"); err != nil {
			return nil, err
		}
		var active, limit bool
		if err := r.tx.QueryRow(r.ctx, `SELECT EXISTS(SELECT FROM rounds`+currentRound+`),
 (SELECT count(*) FROM rounds WHERE (starts_at AT TIME ZONE 'Asia/Bangkok')::date=(coalesce($1::timestamptz,now()) AT TIME ZONE 'Asia/Bangkok')::date)
 >= coalesce((settings->>'checkinRoundsPerDay')::int,2) FROM camp_settings`, b.StartsAt).Scan(&active, &limit); err != nil {
			return nil, err
		}
		if active {
			return nil, response.Conflict("ROUND_ACTIVE", "close the current round first", nil)
		}
		if limit {
			return nil, response.Conflict("ROUND_LIMIT", "daily round limit reached", nil)
		}
		var id string
		if err := r.tx.QueryRow(r.ctx, "INSERT INTO rounds(camp_day,label,starts_at) VALUES($1,$2,coalesce($3,now())) RETURNING id::text", b.CampDay, b.Label, b.StartsAt).Scan(&id); err != nil {
			return nil, err
		}
		return r.created(r.one(roundQuery+" WHERE d.id=$1", id))
	}
	if strings.HasSuffix(r.Route().Path, "/current") {
		return r.one("SELECT coalesce((" + roundQuery + currentRound + "),'{}'::jsonb)")
	}
	return r.list(roundQuery + " ORDER BY starts_at DESC")
}
func missing(r *request) (any, error) {
	return r.list("SELECT "+personRef+" FROM people_status p"+personFilter+" AND NOT EXISTS(SELECT FROM checkins WHERE person=p.id AND round_id=$5 AND cancelled_at IS NULL)", r.Query("type", "participant"), r.Query("groupId"), r.Query("department"), "", r.id())
}
func checkin(r *request) (any, error) {
	if r.Method() == "DELETE" {
		return r.noContent(r.exec("UPDATE checkins SET cancelled_at=now(),cancelled_by=$2 WHERE id=$1 AND cancelled_at IS NULL", r.id(), r.UserID))
	}
	var b struct{ Code, ParticipantID, StaffID, RoundID, ExpectedPersonID string }
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	count := 0
	for _, v := range []string{b.Code, b.ParticipantID, b.StaffID} {
		if v != "" {
			count++
		}
	}
	if count != 1 {
		return nil, invalid("subject")
	}
	if err := r.exec("SELECT 1 FROM camp_settings FOR SHARE"); err != nil {
		return nil, err
	}
	active, roundErr := activeRoundID(r, b.RoundID)
	if roundErr != nil {
		return nil, roundErr
	}
	b.RoundID = active
	var person string
	if err := r.tx.QueryRow(r.ctx, `SELECT id::text FROM camp_people WHERE NOT suspended AND (code=$1 OR (kind='participant' AND id::text=$2) OR (kind='staff' AND id::text=$3)) FOR UPDATE`, strings.ToUpper(b.Code), b.ParticipantID, b.StaffID).Scan(&person); err != nil {
		return nil, err
	}
	var id string
	if b.ExpectedPersonID != "" && b.ExpectedPersonID != person {
		return nil, response.Conflict("PERSON_CHANGED", "check the code again", nil)
	}
	err := r.tx.QueryRow(r.ctx, "INSERT INTO checkins(round_id,person,actor) VALUES($1,$2,$3) ON CONFLICT DO NOTHING RETURNING id::text", b.RoundID, person, r.UserID).Scan(&id)
	if err == pgx.ErrNoRows {
		info, e := r.one("SELECT jsonb_build_object('createdAt',created_at) FROM checkins WHERE round_id=$1 AND person=$2 AND cancelled_at IS NULL", b.RoundID, person)
		if e != nil {
			return nil, e
		}
		return nil, &response.APIError{Status: 409, Code: "ALREADY_CHECKED_IN", Message: "already checked in", Details: info}
	}
	if err != nil {
		return nil, err
	}
	if err = r.exec("INSERT INTO presence_events(person,actor,status,checkin) VALUES($1,$2,'in_camp',$3)", person, r.UserID, id); err != nil {
		return nil, err
	}
	return r.created(r.one("SELECT jsonb_build_object('id',ch.id,'roundId',ch.round_id,'subject',"+personRef+",'createdAt',ch.created_at) FROM checkins ch JOIN people_status p ON p.id=ch.person WHERE ch.id=$1", id))
}

func checkinPreview(r *request) (any, error) {
	var body struct{ Code string }
	if response.DecodeJSON(r, &body) != nil || strings.TrimSpace(body.Code) == "" {
		return nil, invalid("code")
	}
	return r.one("SELECT "+personRef+" FROM people_status p WHERE NOT p.suspended AND p.code=$1", strings.ToUpper(strings.TrimSpace(body.Code)))
}

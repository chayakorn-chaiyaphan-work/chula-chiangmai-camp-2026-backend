package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/google/uuid"
	"slices"
	"strings"
)

func (r *request) department(codes ...string) error {
	if r.Role == "admin" {
		return nil
	}
	if r.Role == "staff" {
		var ok bool
		err := r.db().QueryRow(r.ctx, `SELECT EXISTS(SELECT FROM camp_people WHERE user_id=$1 AND departments && $2::text[] AND NOT suspended)`, r.UserID, codes).Scan(&ok)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	return response.Forbidden("department required")
}

const activityOwner = `EXISTS(SELECT FROM camp_people creator WHERE creator.user_id=a.owner_id AND 'ACTIVITY'=ANY(creator.departments))`
const specialState = `CASE WHEN a.opened_at IS NULL THEN 'draft' WHEN a.closes_at<=clock_timestamp() THEN 'closed' ELSE 'open' END`
const specialFields = `a.content||jsonb_build_object('id',a.id,'status',` + specialState + `,'openedAt',a.opened_at,'closesAt',a.closes_at,'createdBy',jsonb_build_object('id',a.owner_id,'name',u.display_name))`

func special(r *request) (any, error) {
	manage := strings.HasPrefix(r.Route().Path, "/staff/") || strings.HasPrefix(r.Route().Path, "/admin/")
	if manage {
		if err := r.department("ACTIVITY"); err != nil {
			return nil, err
		}
	}
	fields := specialFields
	source := ` FROM special_activities a JOIN users u ON u.id=a.owner_id`
	where := " WHERE a.deleted_at IS NULL"
	if r.Role == "participant" {
		where += ` AND a.opened_at IS NOT NULL AND (SELECT (settings#>>'{features,specialActivities}')::boolean FROM camp_settings)`
		fields += `||jsonb_build_object('mySubmission',(SELECT ` + submissionFields + submissionFrom + ` WHERE b.activity_id=a.id AND b.group_id=(SELECT group_id FROM camp_people WHERE user_id=$1) ORDER BY b.created_at DESC LIMIT 1))`
	} else {
		if r.Role == "staff" && !manage {
			where += ` AND (a.opened_at IS NOT NULL OR EXISTS(
				SELECT FROM camp_people WHERE user_id=$1 AND kind='staff'
				AND 'ACTIVITY'=ANY(departments) AND NOT suspended AND purged_at IS NULL))`
		}
		if manage && r.Role == "staff" {
			fields += `||jsonb_build_object('canManage',a.owner_id=$1 OR ` + activityOwner + `)`
		}
		count := "(SELECT count(distinct group_id) FROM submissions WHERE activity_id=a.id)"
		if r.id() == "" {
			source += " LEFT JOIN (SELECT activity_id,count(distinct group_id) AS n FROM submissions GROUP BY activity_id) counts ON counts.activity_id=a.id"
			count = "coalesce(counts.n,0)"
		}
		fields += `||jsonb_build_object('submittedGroups',` + count + `,'totalGroups',(SELECT count(*) FROM groups))`
		where += " AND $1::uuid IS NOT NULL"
	}
	if r.id() != "" {
		return r.one("SELECT "+fields+source+where+" AND a.id=$2", r.UserID, r.id())
	}
	return r.jsonList("SELECT "+fields+source+where+" AND ($2::text='' OR "+specialState+"=$2) AND ($3::text='' OR a.owner_id::text=$3) ORDER BY a.opened_at DESC,a.id", r.UserID, r.Query("status"), r.Query("createdBy"))
}

type activityInput struct {
	Title    string   `json:"title"`
	Details  string   `json:"details"`
	Points   int      `json:"points"`
	Duration int      `json:"durationMinutes"`
	Evidence []string `json:"evidenceTypes"`
}

func changeSpecial(r *request) (any, error) {
	if err := r.department("ACTIVITY"); err != nil {
		return nil, err
	}
	id := r.id()
	var input activityInput
	var opened, active, team bool
	var owner uuid.UUID
	if id != "" {
		err := r.tx.QueryRow(r.ctx, `SELECT owner_id,opened_at IS NOT NULL,coalesce(closes_at>now(),false),content,`+activityOwner+` FROM special_activities a WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, id).Scan(&owner, &opened, &active, &input, &team)
		if err != nil {
			return nil, err
		}
		if r.Role != "admin" && owner != r.UserID && !(team && (r.Method() == "PATCH" || r.Method() == "DELETE")) {
			return nil, response.Forbidden("creator required")
		}
	}
	var err error
	switch {
	case r.Method() == "DELETE":
		return r.noContent(r.exec("UPDATE special_activities SET deleted_at=now() WHERE id=$1", id))
	case strings.HasSuffix(r.Route().Path, "/open"):
		if active {
			return nil, response.Conflict("ACTIVITY_NOT_OPEN", "already opened", nil)
		}
		err = r.exec(`UPDATE special_activities SET opened_at=now(),closes_at=now()+make_interval(mins=>$2) WHERE id=$1`, id, input.Duration)
	case strings.HasSuffix(r.Route().Path, "/close"):
		err = r.exec("UPDATE special_activities SET closes_at=now() WHERE id=$1 AND closes_at>now()", id)
	case strings.HasSuffix(r.Route().Path, "/extend"):
		var body struct{ Minutes int }
		if response.DecodeJSON(r, &body) != nil || body.Minutes < 1 {
			return nil, invalid("minutes")
		}
		err = r.exec("UPDATE special_activities SET closes_at=closes_at+make_interval(mins=>$2) WHERE id=$1 AND opened_at IS NOT NULL", id, body.Minutes)
	default:
		before := input
		before.Evidence = slices.Clone(input.Evidence)
		if err := response.DecodeJSON(r, &input); err != nil {
			return nil, err
		}
		if opened && r.Role != "admin" && (before.Points != input.Points || before.Duration != input.Duration || !slices.Equal(before.Evidence, input.Evidence)) {
			return nil, response.Forbidden("only title and details may change")
		}
		// Staff may still edit the title of an older, unscored live activity.
		legacyUnscored := opened && r.Role != "admin" && before.Points == 0 && input.Points == 0
		if strings.TrimSpace(input.Title) == "" || len([]rune(input.Title)) > 120 || len([]rune(input.Details)) > 2000 || (input.Points < 1 && !legacyUnscored) || input.Points > 1000000 || input.Duration < 1 || len(input.Evidence) == 0 {
			return nil, invalid("activity")
		}
		for _, v := range input.Evidence {
			if v != "TEXT" && v != "IMAGE" {
				return nil, invalid("evidenceTypes")
			}
		}
		if id == "" {
			return r.created(r.one(`WITH inserted AS (INSERT INTO special_activities(owner_id,content) VALUES($1,$2::jsonb) RETURNING *) SELECT `+specialFields+` FROM inserted a JOIN users u ON u.id=a.owner_id`, r.UserID, input))
		}
		err = r.exec("UPDATE special_activities SET content=$2::jsonb WHERE id=$1", id, input)
	}
	if err != nil {
		return nil, err
	}
	return special(r)
}

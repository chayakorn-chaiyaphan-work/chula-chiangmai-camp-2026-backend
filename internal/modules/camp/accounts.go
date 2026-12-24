package camp

import (
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"slices"
	"strings"
)

const groupQuery = `SELECT jsonb_build_object('group',` + groupJSON + `,'rank',s.rank,'totalScore',s.total,
 'mentor',(SELECT ` + directoryItem + ` FROM people_status p WHERE p.group_id=g.id AND p.kind='staff' AND NOT p.suspended ORDER BY p.code,p.id LIMIT 1),
 'mentors',coalesce((SELECT jsonb_agg(` + directoryItem + ` ORDER BY p.code,p.id) FROM people_status p WHERE p.group_id=g.id AND p.kind='staff' AND NOT p.suspended),'[]'),
 'participantCount',(SELECT count(*) FROM camp_people WHERE group_id=g.id AND kind='participant'),
 'inCampCount',(SELECT count(*) FROM people_status WHERE group_id=g.id AND kind='participant' AND presence='in_camp'))`
const groupFrom = " FROM groups g JOIN camp_rank s ON s.id=g.id "

const groupOrder = `substring(g.name from '[0-9]+')::numeric NULLS LAST,g.name,g.code`

func deleteGroup(r *request) (any, error) {
	id := r.id()
	// Lock before checking references so a concurrent assignment cannot be lost.
	var code string
	if err := r.tx.QueryRow(r.ctx, "SELECT code FROM groups WHERE id=$1 FOR UPDATE", id).Scan(&code); err != nil {
		return nil, err
	}
	var used bool
	err := r.tx.QueryRow(r.ctx, `SELECT
		EXISTS(SELECT 1 FROM camp_people WHERE group_id=$1 AND kind='participant') OR
		EXISTS(SELECT 1 FROM group_members WHERE group_id=$1) OR
		EXISTS(SELECT 1 FROM score_events WHERE group_id=$1) OR
		EXISTS(SELECT 1 FROM submissions WHERE group_id=$1) OR
		EXISTS(SELECT 1 FROM activity_checkins WHERE group_id=$1) OR
		EXISTS(SELECT 1 FROM announcements WHERE target_group_id=$1) OR
		EXISTS(SELECT 1 FROM camp_posts WHERE content->>'audience'='groups' AND (content->'audienceGroupIds') ? ($1::uuid)::text)`, id).Scan(&used)
	if err != nil {
		return nil, err
	}
	if used {
		return nil, response.Conflict("GROUP_IN_USE", "group has participants or history", nil)
	}
	if _, err := r.tx.Exec(r.ctx, "UPDATE camp_people SET group_id=NULL WHERE group_id=$1 AND kind='staff'", id); err != nil {
		return nil, err
	}
	return object{"code": code}, r.exec("DELETE FROM groups WHERE id=$1", id)
}

func groups(r *request) (any, error) {
	if r.Method() == "GET" {
		if r.id() == "" {
			return r.list(groupQuery + groupFrom + " ORDER BY " + groupOrder)
		}
		return r.one(groupQuery+"||jsonb_build_object('members',coalesce((SELECT jsonb_agg("+directoryItem+") FROM people_status p WHERE p.group_id=g.id AND p.kind='participant'),'[]'))"+groupFrom+" WHERE g.id=$1", r.id())
	}
	var b struct {
		Name, Code, UserID, GroupID, ReplaceID string
		Color                                  *string
	}
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	switch r.Method() {
	case "POST":
		if strings.HasSuffix(r.Route().Path, "/move") {
			return object{}, r.exec("UPDATE camp_people SET group_id=$1 WHERE id=$2 AND kind='participant'", b.GroupID, r.id())
		}
		if strings.TrimSpace(b.Name) == "" || strings.TrimSpace(b.Code) == "" {
			return nil, invalid("name or code")
		}
		return r.created(r.one(`INSERT INTO groups(code,name,color,created_by) VALUES($1,$2,coalesce($3,''),$4) RETURNING jsonb_build_object('id',id)`, b.Code, b.Name, b.Color, r.UserID))
	case "PATCH":
		return object{}, r.exec("UPDATE groups SET name=coalesce(nullif($1,''),name),color=coalesce($2,color) WHERE id=$3", b.Name, b.Color, r.id())
	default:
		if b.ReplaceID != "" {
			return object{}, replaceMentor(r, b.ReplaceID, b.UserID)
		}
		return object{}, r.exec(`UPDATE camp_people SET group_id=$1 WHERE coalesce(user_id,id)=$2 AND kind='staff' AND 'GROUP'=ANY(departments) AND NOT suspended`, r.id(), b.UserID)
	}
}

const graduateYear = "บัณฑิต"

func validAcademicYear(value any) bool {
	n, ok := value.(float64)
	return value == graduateYear || (ok && n == float64(int(n)) && n >= 1 && n <= 10)
}

type profileInput struct {
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
	Nickname  string `json:"nickname,omitempty"`
	Phone     string `json:"phone,omitempty"`
	Contact   string `json:"emergencyContactName,omitempty"`
	Emergency string `json:"emergencyContactPhone,omitempty"`
	Religion  string `json:"religion,omitempty"`
	Diet      string `json:"dietType,omitempty"`
	Food      string `json:"foodAllergies,omitempty"`
	Medical   string `json:"medicalConditions,omitempty"`
	Drugs     string `json:"drugAllergies,omitempty"`
	School    string `json:"school,omitempty"`
	Grade     string `json:"grade,omitempty"`
	Faculty   string `json:"faculty,omitempty"`
	Year      any    `json:"academicYear,omitempty"`
}

func editPerson(r *request) (any, error) {
	kind := "participant"
	allowed := columns("participants")
	if strings.Contains(r.Route().Path, "/staff/") {
		kind = "staff"
		allowed = columns("staff")
	}
	if r.Method() == "POST" {
		code, err := r.newCode(false, nil)
		if err != nil {
			return nil, err
		}
		return object{"camperCode": code}, r.exec("UPDATE camp_people SET code=$1 WHERE id=$2 AND kind='participant' AND code IS DISTINCT FROM $1", code, r.id())
	}
	var fields object
	if err := response.DecodeJSON(r, &fields); err != nil {
		return nil, err
	}
	for key, val := range fields {
		if !slices.Contains(allowed, key) || key == "code" || key == "groupCode" || key == "departments" {
			return nil, invalid(key)
		}
		if key == "phone" || key == "emergencyContactPhone" {
			raw, ok := val.(string)
			phone, valid := normalizePhone(raw)
			if !ok || !valid {
				return nil, invalid(key)
			}
			fields[key] = phone
		}
		if key == "dietType" && val != "none" && val != "halal" && val != "vegetarian" && val != "jay" {
			return nil, invalid(key)
		}
		if key == "academicYear" {
			if !validAcademicYear(val) {
				return nil, invalid(key)
			}
		} else if _, ok := val.(string); !ok {
			return nil, invalid(key)
		}
	}
	return object{}, r.exec("UPDATE camp_people SET profile=profile||$1::jsonb WHERE id=$2 AND kind=$3 AND purged_at IS NULL", fields, r.id(), kind)
}
func accounts(r *request) (any, error) {
	if r.Method() == "GET" {
		// Participant links open the roster editor. Staff links open account management.
		return r.list(`SELECT jsonb_build_object('id',CASE WHEN p.kind='participant' THEN p.id ELSE coalesce(p.user_id,p.id) END,'name',p.full_name,'role',coalesce(u.role,cp.account_role,p.kind),'departments',p.departments,'group',CASE WHEN g.id IS NOT NULL THEN `+groupJSON+` END,'lineLinked',p.user_id IS NOT NULL,'pictureUrl',p.picture,'lineDisplayName',u.display_name,'suspended',p.suspended)
 FROM people_status p JOIN camp_people cp ON cp.id=p.id LEFT JOIN users u ON u.id=p.user_id LEFT JOIN groups g ON g.id=p.group_id `+strings.Replace(personFilter, "NOT p.suspended", "true", 1)+`AND CASE $5::text WHEN 'admin' THEN coalesce(u.role,cp.account_role)='admin' WHEN 'unlinked' THEN p.user_id IS NULL WHEN 'suspended' THEN p.suspended ELSE true END ORDER BY p.full_name`, r.Query("type", "all"), "", r.Query("department"), r.Query("q"), r.Query("filter"))
	}
	if strings.HasSuffix(r.Route().Path, "/unlink-line") {
		if r.id() == r.UserID.String() {
			return nil, invalid("userId")
		}
		// The original users_role_change_guard requires legacy membership removal.
		// The roster keeps its current group for the next link.
		if _, err := r.tx.Exec(r.ctx, "DELETE FROM group_members WHERE user_id=$1 AND EXISTS(SELECT FROM camp_people WHERE user_id=$1)", r.id()); err != nil {
			return nil, err
		}
		err := r.exec(`WITH detached AS (UPDATE camp_people SET user_id=NULL,linked_at=NULL WHERE user_id=$1 RETURNING id) UPDATE users SET session_version=session_version+1,is_active=false,line_user_id='detached:'||id::text WHERE id=$1 AND EXISTS(SELECT FROM detached)`, r.id())
		return object{}, err
	}
	var b struct {
		profileInput
		Departments []string
		Role        string
		GroupID     *string
		Suspended   *bool
	}
	if err := response.DecodeJSON(r, &b); err != nil {
		return nil, err
	}
	for _, item := range []struct {
		key   string
		field *string
	}{{"phone", &b.Phone}, {"emergencyContactPhone", &b.Emergency}} {
		n, valid := normalizePhone(*item.field)
		if !valid {
			return nil, invalid(item.key)
		}
		*item.field = n
	}
	if b.Year != nil && !validAcademicYear(b.Year) {
		return nil, invalid("academicYear")
	}
	for _, d := range b.Departments {
		if !slices.Contains(departments, d) {
			return nil, invalid("departments")
		}
	}
	if b.Role != "" && b.Role != "staff" && b.Role != "admin" {
		return nil, invalid("role")
	}
	if r.Method() == "POST" {
		if len(b.Departments) == 0 || b.FirstName == "" {
			return nil, invalid("staff")
		}
		code, err := r.newCode(true, nil)
		if err != nil {
			return nil, err
		}
		return r.created(r.one(`INSERT INTO camp_people(kind,code,profile,departments,account_role) VALUES('staff',$1,$2,$3,coalesce(nullif($4,''),'staff')) RETURNING jsonb_build_object('id',id,'staffCode',code)`, code, b.profileInput, b.Departments, b.Role))
	}
	var fields object
	if err := response.DecodeJSON(r, &fields); err != nil {
		return nil, err
	}
	_, changeGroup := fields["groupId"]
	var linked *string
	err := r.tx.QueryRow(r.ctx, `UPDATE camp_people SET departments=coalesce($2::text[],departments),account_role=coalesce(nullif($3,''),account_role),suspended=coalesce($4,suspended),group_id=CASE WHEN $5::boolean THEN $6::uuid ELSE group_id END
 WHERE coalesce(user_id,id)=$1 AND (kind='staff' OR ($2::text[] IS NULL AND $3='' AND NOT $5)) AND (kind='participant' OR (CASE WHEN $5 THEN $6 ELSE group_id END) IS NULL OR 'GROUP'=ANY(coalesce($2,departments))) RETURNING user_id::text`, r.id(), b.Departments, b.Role, b.Suspended, changeGroup, b.GroupID).Scan(&linked)
	if err != nil {
		return nil, err
	}
	if linked != nil {
		err = r.exec("UPDATE users SET role=coalesce(nullif($1,''),role),session_version=session_version+1 WHERE id=$2", b.Role, *linked)
	}
	return object{}, err
}

func replaceMentor(r *request, outgoing, incoming string) error {
	if err := r.lock("mentor-swap"); err != nil {
		return err
	}
	var incomingID string
	var source *string
	err := r.tx.QueryRow(r.ctx, `SELECT id::text,group_id::text FROM camp_people WHERE coalesce(user_id,id)=$1 AND kind='staff' AND 'GROUP'=ANY(departments) AND NOT suspended FOR UPDATE`, incoming).Scan(&incomingID, &source)
	if err != nil {
		return err
	}
	if source != nil && *source == r.id() {
		return invalid("userId")
	}
	// Release each slot before assigning the other mentor. The request transaction covers both groups.
	if err = r.exec("UPDATE camp_people SET group_id=NULL WHERE id=$1 AND group_id=$2 AND kind='staff' AND 'GROUP'=ANY(departments)", outgoing, r.id()); err != nil {
		return err
	}
	if err = r.exec("UPDATE camp_people SET group_id=$1 WHERE id=$2", r.id(), incomingID); err != nil {
		return err
	}
	if source != nil {
		return r.exec("UPDATE camp_people SET group_id=$1 WHERE id=$2", *source, outgoing)
	}
	return nil
}

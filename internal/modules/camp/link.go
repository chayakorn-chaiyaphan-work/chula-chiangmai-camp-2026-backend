package camp

import (
	"errors"
	"github.com/chayakorn-chaiyaphan-work/chula-chiangmai-camp-2026-backend/internal/response"
	"github.com/jackc/pgx/v5"
	"strings"
)

const groupJSON = `jsonb_build_object('id',g.id,'code',g.code,'name',g.name,'color',g.color)`

func me(r *request) (any, error) {
	return r.one(`SELECT jsonb_build_object('user',jsonb_build_object('id',u.id,'displayName',u.display_name,'pictureUrl',u.picture_url,'role',u.role),
 'pendingStaffCode',CASE WHEN p.id IS NULL AND u.role='participant' THEN (
 SELECT cp.code FROM (SELECT target,category FROM camp_audit WHERE actor=u.id AND action='staff-link.request'
 AND created_at>now()-interval '24 hours' ORDER BY created_at DESC LIMIT 1) a
 JOIN camp_people cp ON cp.id::text=a.target AND cp.code=a.category
 WHERE cp.kind='staff' AND cp.user_id IS NULL AND NOT cp.suspended AND cp.purged_at IS NULL) END,
 'linked',p.id IS NOT NULL OR u.role<>'participant','features',s.settings->'features','impersonating',CASE WHEN $2::uuid<>u.id THEN jsonb_build_object('userId',u.id,'displayName',u.display_name,'role',u.role) END,
 'participant',CASE WHEN p.kind='participant' THEN p.profile||jsonb_build_object('id',p.id,'info',p.profile,'camperCode',p.code,'group',CASE WHEN g.id IS NOT NULL THEN `+groupJSON+` END) END,
 'staff',CASE WHEN u.role<>'participant' THEN coalesce(p.profile,'{}')||jsonb_build_object('id',p.id,'profile',p.profile||jsonb_build_object('id',p.id,'departments',p.departments,'group',CASE WHEN g.id IS NOT NULL THEN `+groupJSON+` END),'presence',CASE WHEN p.id IS NOT NULL THEN `+presenceItem+` END,'staffCode',p.code,'departments',coalesce(p.departments,'{}'),'groupId',g.id,'lineLinkedAt',p.linked_at) END)
 FROM users u LEFT JOIN people_status p ON p.user_id=u.id LEFT JOIN groups g ON g.id=p.group_id CROSS JOIN camp_settings s WHERE u.id=$1`, r.UserID, r.ActorID)
}

func link(r *request) (any, error) {
	if r.Role != "participant" {
		return nil, response.Forbidden("participant required")
	}
	var input struct{ Code string }
	if err := response.DecodeJSON(r, &input); err != nil {
		return nil, err
	}
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if err := r.lock("link:" + r.UserID.String()); err != nil {
		return nil, err
	}
	if err := r.lock("link-ip:" + r.IP()); err != nil {
		return nil, err
	}
	var linked bool
	var tries int
	err := r.tx.QueryRow(r.ctx, `SELECT EXISTS(SELECT FROM camp_people WHERE user_id=$1), (SELECT count(*) FROM link_attempts WHERE (account=$1 OR ip=$2) AND (ip<>'' OR $3::boolean) AND attempted_at>now()-interval '15 minutes')`, r.UserID, r.IP(), r.Route().Path == "/link/preview").Scan(&linked, &tries)
	if err != nil {
		return nil, err
	}
	if linked {
		return nil, response.Conflict("ALREADY_LINKED", "account already linked", nil)
	}
	if tries >= 5 {
		return nil, &response.APIError{Status: 429, Code: "TOO_MANY_ATTEMPTS", Message: "try again later", Details: object{"retryAfterSeconds": 900}}
	}
	var taken bool
	var info object
	err = r.tx.QueryRow(r.ctx, `SELECT p.user_id IS NOT NULL,CASE WHEN p.kind='staff' THEN
 jsonb_build_object('nickname',profile->>'nickname','maskedCode','P**'||right(p.code,1))
 ELSE jsonb_build_object('firstName',profile->>'firstName','lastName',profile->>'lastName','nickname',profile->>'nickname','school',profile->>'school','groupName',g.name,'maskedCode','N**'||right(p.code,1)) END
 FROM camp_people p LEFT JOIN groups g ON g.id=p.group_id WHERE p.code=$1
 AND ((p.kind='participant' AND left(p.code,1)='N') OR (p.kind='staff' AND left(p.code,1)='P')) AND NOT suspended AND purged_at IS NULL FOR UPDATE OF p`, code).Scan(&taken, &info)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err != nil || taken {
		if err = r.exec("INSERT INTO link_attempts(account,ip) VALUES($1,$2)", r.UserID, r.IP()); err != nil {
			return nil, err
		}
		if err = r.tx.Commit(r.ctx); err != nil {
			return nil, err
		}
		if taken {
			return nil, response.Conflict("CODE_ALREADY_LINKED", "code already linked", nil)
		}
		return nil, response.NotFound("CODE_NOT_FOUND", "unknown code")
	}
	if r.Route().Path == "/link/preview" {
		// Sequential roster numbers are easy to enumerate. Count successful
		// previews per account without penalizing other campers on shared Wi-Fi.
		if err = r.exec("INSERT INTO link_attempts(account,ip) VALUES($1,'')", r.UserID); err != nil {
			return nil, err
		}
		err = r.exec(`INSERT INTO link_previews(account,person,code) SELECT $1,id,code FROM camp_people WHERE code=$2
 ON CONFLICT(account) DO UPDATE SET person=excluded.person,code=excluded.code,viewed_at=now()`, r.UserID, code)
		return info, err
	}
	err = r.exec(`DELETE FROM link_previews v USING camp_people p WHERE v.account=$1 AND v.code=$2 AND v.person=p.id AND p.code=v.code AND v.viewed_at>now()-interval '15 minutes'`, r.UserID, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, response.Conflict("PREVIEW_REQUIRED", "preview this code first", nil)
	}
	if err != nil {
		return nil, err
	}
	// Public P numbers identify a roster entry but never authorize staff access.
	if strings.HasPrefix(code, "P") {
		if err = r.exec(`INSERT INTO camp_audit(actor,kind,action,target,category)
    SELECT $1,'operator','staff-link.request',id::text,code FROM camp_people WHERE code=$2 AND kind='staff' AND user_id IS NULL`, r.UserID, code); err != nil {
			return nil, err
		}
		return me(r)
	}
	if err = r.exec("UPDATE camp_people SET user_id=$1,linked_at=now() WHERE code=$2 AND kind='participant' AND user_id IS NULL", r.UserID, code); err != nil {
		return nil, err
	}
	return me(r)
}

package camp

// Select the latest request before filtering decisions so old requests cannot resurface.
const pendingStaffSQL = `
SELECT a.id,a.actor,a.created_at,p.id person,p.code,p.profile,p.departments,u.display_name,
 coalesce(p.account_role,'staff') AS requested_role
FROM (SELECT DISTINCT ON (actor) id,actor,target,category,created_at FROM camp_audit
 WHERE action='staff-link.request' AND created_at>now()-interval '24 hours'
 ORDER BY actor,created_at DESC,id DESC) a
JOIN users u ON u.id=a.actor AND u.is_active AND u.role='participant' AND u.line_user_id NOT LIKE 'detached:%'
JOIN camp_people p ON p.id::text=a.target AND p.code=a.category
WHERE p.kind='staff' AND p.user_id IS NULL AND NOT p.suspended AND p.purged_at IS NULL
 AND (coalesce(p.account_role,'staff')='staff' OR (p.account_role='admin' AND p.departments && ARRAY['REGISTRATION','CHAIR']))
 AND NOT EXISTS(SELECT FROM camp_people WHERE user_id=a.actor)
 AND NOT EXISTS(SELECT FROM camp_audit d WHERE d.target=a.id::text AND d.action IN ('staff-link.approved','staff-link.rejected'))`

func staffRequests(r *request) (any, error) {
	return r.list(`SELECT jsonb_build_object('id',id,'code',code,'displayName',display_name,
 'name',concat_ws(' ',profile->>'firstName',profile->>'lastName',profile->>'nickname'),
 'departments',departments,'role',requested_role,'createdAt',created_at)
 FROM (` + pendingStaffSQL + `) q ORDER BY created_at`)
}

func decideStaff(approve bool) func(*request) (any, error) {
	return func(r *request) (any, error) {
		var actor, person, role, code string
		err := r.tx.QueryRow(r.ctx, `SELECT actor::text,target FROM camp_audit WHERE id=$1 AND action='staff-link.request' AND actor<>$2`, r.id(), r.ActorID).Scan(&actor, &person)
		if err != nil {
			return nil, err
		}
		if err = r.lock("link:" + actor); err != nil {
			return nil, err
		}
		// Recheck eligibility in a fresh snapshot after waiting for competing decisions.
		if err = r.tx.QueryRow(r.ctx, `SELECT p.code FROM users u,camp_people p WHERE u.id=$1 AND p.id=$2 FOR UPDATE OF u,p`, actor, person).Scan(&code); err != nil {
			return nil, err
		}
		if err = r.tx.QueryRow(r.ctx, `SELECT requested_role FROM (`+pendingStaffSQL+`) q WHERE id=$1`, r.id()).Scan(&role); err != nil {
			return nil, err
		}
		action := "staff-link.rejected"
		if approve {
			action = "staff-link.approved"
			if err = r.exec(`UPDATE users SET role=$2,session_version=session_version+1 WHERE id=$1 AND is_active AND role='participant'`, actor, role); err != nil {
				return nil, err
			}
			if err = r.exec(`UPDATE camp_people SET user_id=$1,linked_at=now() WHERE id=$2 AND user_id IS NULL`, actor, person); err != nil {
				return nil, err
			}
			if _, err = r.tx.Exec(r.ctx, `DELETE FROM link_previews WHERE account=$1 OR person=$2`, actor, person); err != nil {
				return nil, err
			}
		}
		return r.noContent(r.audit("operator", action, r.id(), code))
	}
}

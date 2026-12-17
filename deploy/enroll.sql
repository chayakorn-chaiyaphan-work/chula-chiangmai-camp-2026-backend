-- Load in an operator's psql session. No persistent function or HTTP endpoint.
CREATE OR REPLACE FUNCTION pg_temp.camp_enroll(
    operation text, account uuid, verified_subject text, roster uuid DEFAULT NULL
) RETURNS text LANGUAGE plpgsql SECURITY INVOKER AS $$
DECLARE
    current_role_name text;
    linked uuid;
    next_role text;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('camp:operator:enrollment'));
    SELECT role INTO STRICT current_role_name FROM users
    WHERE id=account AND line_user_id=verified_subject AND is_active
      AND line_user_id NOT LIKE 'detached:%' FOR UPDATE;
    IF operation='disable-admin' AND roster IS NULL AND current_role_name='admin' THEN
        IF NOT EXISTS(SELECT FROM users WHERE role='admin' AND is_active AND id<>account)
        THEN RAISE EXCEPTION 'recover a second admin first'; END IF;
        UPDATE users SET is_active=false,session_version=session_version+1 WHERE id=account;
        INSERT INTO camp_audit(kind,action,target,category)
        VALUES('operator','disable-admin',account::text,session_user);
        RETURN 'disabled';
    ELSIF operation IN ('staff','registration-admin','chair-admin') THEN
        next_role := CASE WHEN operation IN ('registration-admin','chair-admin') THEN 'admin' ELSE 'staff' END;
        SELECT user_id INTO STRICT linked FROM camp_people
        WHERE id=roster AND kind='staff' AND NOT suspended AND purged_at IS NULL
          AND cardinality(departments)>0
          AND CASE WHEN operation='registration-admin' THEN 'REGISTRATION'=ANY(departments)
                   WHEN operation='chair-admin' THEN 'CHAIR'=ANY(departments)
                   ELSE NOT (departments && ARRAY['REGISTRATION','CHAIR']) AND coalesce(account_role,'staff')='staff' END FOR UPDATE;
        IF linked=account AND current_role_name=next_role THEN RETURN 'unchanged'; END IF;
        IF linked IS NOT NULL THEN RAISE EXCEPTION 'roster already linked'; END IF;
    ELSIF operation IN ('bootstrap','recover') AND roster IS NULL THEN
        IF current_role_name='admin' THEN RETURN 'unchanged'; END IF;
        IF operation='bootstrap' AND EXISTS(SELECT FROM users WHERE role='admin' AND is_active)
        THEN RAISE EXCEPTION 'active admin already exists'; END IF;
        next_role := 'admin';
    ELSE
        RAISE EXCEPTION 'invalid enrollment request';
    END IF;
    IF current_role_name <> 'participant' OR EXISTS(SELECT FROM camp_people WHERE user_id=account)
    THEN RAISE EXCEPTION 'requires an unlinked account'; END IF;
    UPDATE users SET role=next_role,session_version=session_version+1 WHERE id=account;
    IF operation IN ('staff','registration-admin','chair-admin') THEN
        UPDATE camp_people SET user_id=account,account_role=next_role,linked_at=now() WHERE id=roster;
    END IF;
    DELETE FROM link_previews lp WHERE lp.account=$2;
    INSERT INTO camp_audit(kind,action,target,category)
    VALUES('operator','enroll.'||operation,account::text,session_user);
    RETURN 'assigned';
END;
$$;

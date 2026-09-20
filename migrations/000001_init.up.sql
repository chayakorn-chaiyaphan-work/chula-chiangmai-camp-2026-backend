CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    line_user_id TEXT NOT NULL UNIQUE CHECK (btrim(line_user_id) <> ''),
    display_name TEXT NOT NULL DEFAULT '',
    picture_url TEXT NOT NULL DEFAULT '',
    role TEXT NOT NULL DEFAULT 'participant' CHECK (role IN ('participant', 'staff', 'admin')),
    session_version INTEGER NOT NULL DEFAULT 1 CHECK (session_version > 0),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE participants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    first_name TEXT NOT NULL CHECK (btrim(first_name) <> ''),
    last_name TEXT NOT NULL CHECK (btrim(last_name) <> ''),
    nickname TEXT NOT NULL CHECK (btrim(nickname) <> ''),
    phone TEXT NOT NULL CHECK (btrim(phone) <> ''),
    faculty TEXT NOT NULL CHECK (btrim(faculty) <> ''),
    academic_year INTEGER NOT NULL CHECK (academic_year BETWEEN 1 AND 10),
    dietary_requirements TEXT NOT NULL DEFAULT '',
    medical_notes TEXT NOT NULL DEFAULT '',
    emergency_contact_name TEXT NOT NULL CHECK (btrim(emergency_contact_name) <> ''),
    emergency_contact_phone TEXT NOT NULL CHECK (btrim(emergency_contact_phone) <> ''),
    registration_status TEXT NOT NULL DEFAULT 'registered'
        CHECK (registration_status IN ('registered', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE departments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL UNIQUE CHECK (btrim(code) <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    can_join_group BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE staff_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE RESTRICT,
    position TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, department_id, position)
);

CREATE OR REPLACE FUNCTION validate_staff_role_user()
RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM users
        WHERE id = NEW.user_id AND role IN ('staff', 'admin') AND is_active = TRUE
    ) THEN
        RAISE EXCEPTION 'staff_roles can only be assigned to active staff or admin users';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER staff_role_user_eligibility
BEFORE INSERT OR UPDATE OF user_id ON staff_roles
FOR EACH ROW EXECUTE FUNCTION validate_staff_role_user();

CREATE OR REPLACE FUNCTION protect_group_membership_on_role_change()
RETURNS TRIGGER AS $$
BEGIN
    IF ((OLD.role = 'participant') IS DISTINCT FROM (NEW.role = 'participant'))
       OR (OLD.is_active = TRUE AND NEW.is_active = FALSE) THEN
        IF EXISTS (SELECT 1 FROM group_members WHERE user_id = NEW.id) THEN
            RAISE EXCEPTION 'remove the user from their group before changing between participant and staff roles or deactivating the account';
        END IF;
    END IF;
    IF OLD.role IS DISTINCT FROM NEW.role THEN
        IF NEW.role = 'participant' AND EXISTS (
            SELECT 1 FROM staff_roles WHERE user_id = NEW.id
        ) THEN
            RAISE EXCEPTION 'remove staff roles before changing user role to participant';
        END IF;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code TEXT NOT NULL UNIQUE CHECK (btrim(code) <> ''),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    color TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    member_type TEXT NOT NULL CHECK (member_type IN ('participant', 'mentor')),
    assigned_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER users_role_change_guard
BEFORE UPDATE OF role, is_active ON users
FOR EACH ROW EXECUTE FUNCTION protect_group_membership_on_role_change();

CREATE OR REPLACE FUNCTION validate_group_member_eligibility()
RETURNS TRIGGER AS $$
DECLARE
    account_role TEXT;
BEGIN
    SELECT role INTO account_role FROM users WHERE id = NEW.user_id AND is_active = TRUE;

    IF account_role = 'participant' THEN
        IF NEW.member_type <> 'participant' OR NOT EXISTS (
            SELECT 1 FROM participants
            WHERE user_id = NEW.user_id AND registration_status = 'registered'
        ) THEN
            RAISE EXCEPTION 'participant is not eligible for group membership';
        END IF;
    ELSIF account_role IN ('staff', 'admin') THEN
        IF NEW.member_type <> 'mentor' OR NOT EXISTS (
            SELECT 1
            FROM staff_roles sr
            JOIN departments d ON d.id = sr.department_id
            WHERE sr.user_id = NEW.user_id AND d.can_join_group = TRUE
        ) THEN
            RAISE EXCEPTION 'staff member is not eligible for group membership';
        END IF;
    ELSE
        RAISE EXCEPTION 'user is not eligible for group membership';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER group_member_eligibility
BEFORE INSERT OR UPDATE OF user_id, member_type ON group_members
FOR EACH ROW EXECUTE FUNCTION validate_group_member_eligibility();

CREATE OR REPLACE FUNCTION protect_participant_group_eligibility()
RETURNS TRIGGER AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM group_members
        WHERE user_id = OLD.user_id AND member_type = 'participant'
    ) THEN
        IF TG_OP = 'DELETE' THEN
            RAISE EXCEPTION 'remove the participant from their group before cancelling registration';
        ELSIF NEW.registration_status <> 'registered' THEN
            RAISE EXCEPTION 'remove the participant from their group before cancelling registration';
        END IF;
    END IF;
    IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER participants_group_eligibility_guard
BEFORE DELETE OR UPDATE OF registration_status ON participants
FOR EACH ROW EXECUTE FUNCTION protect_participant_group_eligibility();

CREATE OR REPLACE FUNCTION protect_mentor_group_eligibility()
RETURNS TRIGGER AS $$
DECLARE
    replacement_is_eligible BOOLEAN := FALSE;
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM group_members
        WHERE user_id = OLD.user_id AND member_type = 'mentor'
    ) THEN
        IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
        RETURN NEW;
    END IF;

    IF TG_OP = 'UPDATE' AND NEW.user_id = OLD.user_id THEN
        SELECT can_join_group INTO replacement_is_eligible
        FROM departments WHERE id = NEW.department_id;
    END IF;

    IF replacement_is_eligible OR EXISTS (
        SELECT 1
        FROM staff_roles sr
        JOIN departments d ON d.id = sr.department_id
        WHERE sr.user_id = OLD.user_id
          AND sr.id <> OLD.id
          AND d.can_join_group = TRUE
    ) THEN
        IF TG_OP = 'DELETE' THEN RETURN OLD; END IF;
        RETURN NEW;
    END IF;

    RAISE EXCEPTION 'remove the mentor from their group before removing the last eligible department';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER staff_roles_group_eligibility_guard
BEFORE DELETE OR UPDATE OF user_id, department_id ON staff_roles
FOR EACH ROW EXECUTE FUNCTION protect_mentor_group_eligibility();

CREATE OR REPLACE FUNCTION protect_department_group_eligibility()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.can_join_group = TRUE AND NEW.can_join_group = FALSE AND EXISTS (
        SELECT 1
        FROM staff_roles sr
        JOIN group_members gm ON gm.user_id = sr.user_id AND gm.member_type = 'mentor'
        WHERE sr.department_id = NEW.id
          AND NOT EXISTS (
              SELECT 1
              FROM staff_roles other_sr
              JOIN departments other_d ON other_d.id = other_sr.department_id
              WHERE other_sr.user_id = sr.user_id
                AND other_sr.department_id <> NEW.id
                AND other_d.can_join_group = TRUE
          )
    ) THEN
        RAISE EXCEPTION 'remove affected mentors from groups before disabling group eligibility';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER departments_group_eligibility_guard
BEFORE UPDATE OF can_join_group ON departments
FOR EACH ROW EXECUTE FUNCTION protect_department_group_eligibility();

CREATE TABLE activities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL CHECK (btrim(name) <> ''),
    description TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'cancelled')),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE score_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID NOT NULL REFERENCES groups(id) ON DELETE RESTRICT,
    points INTEGER NOT NULL CHECK (points BETWEEN -1000000 AND 1000000 AND points <> 0),
    reason TEXT NOT NULL CHECK (btrim(reason) <> ''),
    activity_id UUID REFERENCES activities(id) ON DELETE RESTRICT,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    reversal_of UUID REFERENCES score_events(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX score_events_reversal_once_idx
ON score_events(reversal_of)
WHERE reversal_of IS NOT NULL;

CREATE OR REPLACE FUNCTION prevent_score_event_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'score_events are append-only';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER score_events_append_only
BEFORE UPDATE OR DELETE ON score_events
FOR EACH ROW EXECUTE FUNCTION prevent_score_event_mutation();

CREATE TABLE buddy_pairs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    generation_id UUID NOT NULL,
    buddy_group_id UUID NOT NULL,
    scope TEXT NOT NULL CHECK (scope IN ('participant', 'staff')),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    generated_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (generation_id, user_id)
);

CREATE OR REPLACE FUNCTION validate_buddy_scope()
RETURNS TRIGGER AS $$
DECLARE
    account_role TEXT;
BEGIN
    SELECT role INTO account_role FROM users WHERE id = NEW.user_id AND is_active = TRUE;
    IF NEW.scope = 'participant' AND account_role <> 'participant' THEN
        RAISE EXCEPTION 'participant buddy scope only accepts participants';
    END IF;
    IF NEW.scope = 'staff' AND account_role NOT IN ('staff', 'admin') THEN
        RAISE EXCEPTION 'staff buddy scope only accepts staff and admin users';
    END IF;
    IF (
        SELECT COUNT(*) FROM buddy_pairs
        WHERE generation_id = NEW.generation_id AND buddy_group_id = NEW.buddy_group_id
          AND id <> NEW.id
    ) >= 3 THEN
        RAISE EXCEPTION 'buddy group cannot contain more than three users';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER buddy_scope_eligibility
BEFORE INSERT OR UPDATE OF generation_id, buddy_group_id, scope, user_id ON buddy_pairs
FOR EACH ROW EXECUTE FUNCTION validate_buddy_scope();

CREATE TABLE activity_checkins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
    participant_id UUID NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
    checked_in_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    checked_in_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (activity_id, participant_id)
);

CREATE TABLE announcements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL CHECK (btrim(title) <> ''),
    message TEXT NOT NULL CHECK (btrim(message) <> ''),
    audience TEXT NOT NULL CHECK (audience IN ('all', 'participants', 'staff', 'group')),
    target_group_id UUID REFERENCES groups(id) ON DELETE RESTRICT,
    delivery_status TEXT NOT NULL DEFAULT 'pending'
        CHECK (delivery_status IN ('pending', 'sent', 'failed')),
    delivery_error TEXT NOT NULL DEFAULT '',
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (
        (audience = 'group' AND target_group_id IS NOT NULL)
        OR (audience <> 'group' AND target_group_id IS NULL)
    )
);

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    request_id TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION audit_user_role_change()
RETURNS TRIGGER AS $$
BEGIN
    IF OLD.role IS DISTINCT FROM NEW.role THEN
        INSERT INTO audit_logs (action, entity_type, entity_id, old_values, new_values)
        VALUES (
            'user.role_change', 'user', NEW.id,
            jsonb_build_object('role', OLD.role, 'database_user', current_user),
            jsonb_build_object('role', NEW.role, 'database_user', current_user)
        );
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_role_audit
AFTER UPDATE OF role ON users
FOR EACH ROW EXECUTE FUNCTION audit_user_role_change();

CREATE OR REPLACE FUNCTION audit_staff_role_change()
RETURNS TRIGGER AS $$
DECLARE
    record_id UUID;
BEGIN
    IF TG_OP = 'DELETE' THEN
        record_id := OLD.id;
    ELSE
        record_id := NEW.id;
    END IF;
    INSERT INTO audit_logs (action, entity_type, entity_id, old_values, new_values)
    VALUES (
        'staff_role.' || lower(TG_OP), 'staff_role', record_id,
        CASE WHEN TG_OP = 'INSERT' THEN NULL ELSE to_jsonb(OLD) || jsonb_build_object('database_user', current_user) END,
        CASE WHEN TG_OP = 'DELETE' THEN NULL ELSE to_jsonb(NEW) || jsonb_build_object('database_user', current_user) END
    );
    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER staff_roles_audit
AFTER INSERT OR UPDATE OR DELETE ON staff_roles
FOR EACH ROW EXECUTE FUNCTION audit_staff_role_change();

CREATE OR REPLACE FUNCTION prevent_audit_log_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'audit_logs are append-only';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER audit_logs_append_only
BEFORE UPDATE OR DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_mutation();

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER users_updated_at BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER participants_updated_at BEFORE UPDATE ON participants
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER departments_updated_at BEFORE UPDATE ON departments
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER staff_roles_updated_at BEFORE UPDATE ON staff_roles
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER groups_updated_at BEFORE UPDATE ON groups
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER activities_updated_at BEFORE UPDATE ON activities
FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER announcements_updated_at BEFORE UPDATE ON announcements
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE INDEX group_members_group_id_idx ON group_members(group_id);
CREATE INDEX staff_roles_user_id_idx ON staff_roles(user_id);
CREATE INDEX score_events_group_created_idx ON score_events(group_id, created_at DESC);
CREATE INDEX buddy_pairs_scope_created_idx ON buddy_pairs(scope, created_at DESC);
CREATE INDEX buddy_pairs_group_idx ON buddy_pairs(generation_id, buddy_group_id);
CREATE INDEX activities_status_starts_idx ON activities(status, starts_at);
CREATE INDEX announcements_created_idx ON announcements(created_at DESC);
CREATE INDEX audit_logs_actor_created_idx ON audit_logs(actor_user_id, created_at DESC);
CREATE INDEX audit_logs_entity_idx ON audit_logs(entity_type, entity_id, created_at DESC);

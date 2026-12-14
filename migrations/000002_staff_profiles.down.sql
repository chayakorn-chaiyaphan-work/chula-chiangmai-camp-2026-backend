DROP TRIGGER IF EXISTS staff_profiles_updated_at ON staff_profiles;
DROP FUNCTION IF EXISTS set_staff_profile_updated_at();
DROP TRIGGER IF EXISTS staff_profile_user_eligibility ON staff_profiles;
DROP FUNCTION IF EXISTS validate_staff_profile_user();
DROP TABLE IF EXISTS staff_profiles;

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

CREATE INDEX buddy_pairs_scope_created_idx ON buddy_pairs(scope, created_at DESC);
CREATE INDEX buddy_pairs_group_idx ON buddy_pairs(generation_id, buddy_group_id);

DROP TABLE buddy_pairs;
DROP FUNCTION validate_buddy_scope();

CREATE TABLE staff_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    contact_channels JSONB NOT NULL DEFAULT '[]'::JSONB
        CHECK (jsonb_typeof(contact_channels) = 'array'),
    food_allergies TEXT NOT NULL DEFAULT '',
    dietary_requirements TEXT NOT NULL DEFAULT '',
    religion TEXT NOT NULL DEFAULT '',
    other_information TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION validate_staff_profile_user()
RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM users
        WHERE id = NEW.user_id AND role IN ('staff', 'admin') AND is_active = TRUE
    ) THEN
        RAISE EXCEPTION 'staff profiles can only be assigned to active staff or admin users';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER staff_profile_user_eligibility
BEFORE INSERT OR UPDATE OF user_id ON staff_profiles
FOR EACH ROW EXECUTE FUNCTION validate_staff_profile_user();

CREATE OR REPLACE FUNCTION set_staff_profile_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER staff_profiles_updated_at
BEFORE UPDATE ON staff_profiles
FOR EACH ROW EXECUTE FUNCTION set_staff_profile_updated_at();

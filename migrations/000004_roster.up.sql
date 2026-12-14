CREATE TABLE camp_people (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 user_id uuid UNIQUE REFERENCES users(id),
 kind text NOT NULL CHECK(kind IN ('participant','staff')),
 code text UNIQUE CHECK(code ~ '^(CC|ST)-[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{5}$'),
 profile jsonb NOT NULL CHECK(jsonb_typeof(profile)='object'),
 group_id uuid REFERENCES groups(id),
 departments text[] NOT NULL DEFAULT '{}',
 linked_at timestamptz,
 suspended boolean NOT NULL DEFAULT false,
 purged_at timestamptz
);
INSERT INTO camp_people(id,user_id,kind,profile,group_id,linked_at,suspended)
SELECT p.id,u.id,'participant',jsonb_build_object(
 'firstName',p.first_name,'lastName',p.last_name,'nickname',p.nickname,'phone',p.phone,
 'emergencyContactName',p.emergency_contact_name,'emergencyContactPhone',p.emergency_contact_phone,
 'foodAllergies',p.food_allergies,'medicalConditions',p.medical_notes,'dietaryRequirements',p.dietary_requirements),
 m.group_id,u.created_at,NOT u.is_active
FROM participants p JOIN users u ON u.id=p.user_id LEFT JOIN group_members m ON m.user_id=u.id
WHERE u.role='participant' AND p.registration_status='registered';
INSERT INTO camp_people(id,user_id,kind,profile,group_id,departments,linked_at,suspended)
SELECT u.id,u.id,'staff',jsonb_build_object('firstName',u.display_name,'nickname',u.display_name,
 'phone',COALESCE((SELECT entry->>'value' FROM jsonb_array_elements(s.contact_channels) entry WHERE entry->>'type'='phone' LIMIT 1),''),
 'foodAllergies',s.food_allergies,'religion',s.religion,'dietaryRequirements',s.dietary_requirements,'otherInformation',s.other_information),
 m.group_id,ARRAY(SELECT DISTINCT d.code FROM staff_roles r JOIN departments d ON d.id=r.department_id WHERE r.user_id=u.id),u.created_at,NOT u.is_active
FROM users u LEFT JOIN staff_profiles s ON s.user_id=u.id LEFT JOIN group_members m ON m.user_id=u.id WHERE u.role IN ('staff','admin');

DO $$
DECLARE person record;
BEGIN
 FOR person IN SELECT id,kind FROM camp_people LOOP
  LOOP
   BEGIN
    UPDATE camp_people SET code=CASE WHEN person.kind='staff' THEN 'ST-' ELSE 'CC-' END ||
      (SELECT string_agg(substr('ABCDEFGHJKMNPQRSTUVWXYZ23456789', 1+get_byte(gen_random_bytes(1),0)%31,1),'') FROM generate_series(1,5)) WHERE id=person.id;
    EXIT;
   EXCEPTION WHEN unique_violation THEN NULL;
   END;
  END LOOP;
 END LOOP;
END $$;
CREATE TABLE camp_imports (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), actor uuid NOT NULL REFERENCES users(id),
 kind text NOT NULL, rows jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), committed_at timestamptz
);
CREATE TABLE faculty_results (
 person_id uuid PRIMARY KEY REFERENCES camp_people(id), results jsonb NOT NULL
);
CREATE TABLE camp_settings (
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 settings jsonb NOT NULL DEFAULT '{"scoreboardVisible":true,"scoresLocked":false,"checkinRoundsPerDay":2,"personalDataRetentionDays":30,"features":{"specialActivities":true,"friendProfiles":true,"emergencyButton":true}}',
 reveal_at timestamptz, closed_at timestamptz
);
INSERT INTO camp_settings DEFAULT VALUES;
CREATE TABLE camp_audit (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(), actor uuid REFERENCES users(id), viewing_as uuid REFERENCES users(id),
 kind text NOT NULL, action text NOT NULL, target text NOT NULL, category text NOT NULL DEFAULT '', created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TRIGGER camp_audit_immutable BEFORE UPDATE OR DELETE ON camp_audit FOR EACH ROW EXECUTE FUNCTION prevent_score_event_mutation();

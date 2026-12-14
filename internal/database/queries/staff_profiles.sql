-- name: GetStaffProfile :one
SELECT user_id, contact_channels, food_allergies, dietary_requirements,
       religion, other_information, created_at, updated_at
FROM staff_profiles
WHERE user_id = $1;

-- name: UpsertStaffProfile :one
INSERT INTO staff_profiles (
    user_id, contact_channels, food_allergies, dietary_requirements,
    religion, other_information
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id) DO UPDATE SET
    contact_channels = EXCLUDED.contact_channels,
    food_allergies = EXCLUDED.food_allergies,
    dietary_requirements = EXCLUDED.dietary_requirements,
    religion = EXCLUDED.religion,
    other_information = EXCLUDED.other_information
RETURNING user_id, contact_channels, food_allergies, dietary_requirements,
          religion, other_information, created_at, updated_at;

-- Directory lists return identity and group information only. Sensitive profile
-- fields are fetched separately for the selected person.
-- name: ListCampProfileSummaries :many
SELECT u.id AS user_id, u.display_name, u.picture_url, u.role,
       COALESCE(p.nickname, '') AS nickname,
       gm.group_id, g.code AS group_code, g.name AS group_name, gm.member_type
FROM users u
LEFT JOIN participants p ON p.user_id = u.id
LEFT JOIN group_members gm ON gm.user_id = u.id
LEFT JOIN groups g ON g.id = gm.group_id
WHERE u.is_active = TRUE
ORDER BY COALESCE(NULLIF(p.nickname, ''), u.display_name), u.id;

-- name: ListCampProfileSummariesByGroupID :many
SELECT u.id AS user_id, u.display_name, u.picture_url, u.role,
       COALESCE(p.nickname, '') AS nickname,
       gm.group_id, g.code AS group_code, g.name AS group_name, gm.member_type
FROM group_members gm
JOIN users u ON u.id = gm.user_id AND u.is_active = TRUE
LEFT JOIN participants p ON p.user_id = u.id
JOIN groups g ON g.id = gm.group_id
WHERE gm.group_id = $1
ORDER BY gm.member_type, COALESCE(NULLIF(p.nickname, ''), u.display_name), u.id;

-- name: GetCampProfileByUserID :one
SELECT u.id AS user_id, u.display_name, u.picture_url, u.role,
       CASE
           WHEN u.role = 'participant' AND p.phone IS NOT NULL
               THEN jsonb_build_array(jsonb_build_object('type', 'phone', 'value', p.phone))
           ELSE COALESCE(sp.contact_channels, '[]'::JSONB)
       END::JSONB AS contact_channels,
       COALESCE(p.first_name, '') AS first_name,
       COALESCE(p.last_name, '') AS last_name,
       COALESCE(p.nickname, '') AS nickname,
       COALESCE(p.faculty, '') AS faculty,
       p.academic_year,
       (CASE WHEN u.role = 'participant' THEN COALESCE(p.dietary_requirements, '') ELSE COALESCE(sp.dietary_requirements, '') END)::TEXT AS dietary_requirements,
       (CASE WHEN u.role = 'participant' THEN COALESCE(p.food_allergies, '') ELSE COALESCE(sp.food_allergies, '') END)::TEXT AS food_allergies,
       COALESCE(p.medical_notes, '') AS medical_notes,
       COALESCE(p.emergency_contact_name, '') AS emergency_contact_name,
       COALESCE(p.emergency_contact_phone, '') AS emergency_contact_phone,
       COALESCE(sp.religion, '') AS religion,
       COALESCE(sp.other_information, '') AS other_information,
       COALESCE(p.registration_status, '') AS registration_status,
       gm.group_id,
       g.code AS group_code,
       g.name AS group_name,
       gm.member_type
FROM users u
LEFT JOIN participants p ON p.user_id = u.id
LEFT JOIN staff_profiles sp ON sp.user_id = u.id
LEFT JOIN group_members gm ON gm.user_id = u.id
LEFT JOIN groups g ON g.id = gm.group_id
WHERE u.id = $1 AND u.is_active = TRUE;

-- name: GetCampProfileByGroupAndUserID :one
SELECT u.id AS user_id, u.display_name, u.picture_url, u.role,
       CASE
           WHEN u.role = 'participant' AND p.phone IS NOT NULL
               THEN jsonb_build_array(jsonb_build_object('type', 'phone', 'value', p.phone))
           ELSE COALESCE(sp.contact_channels, '[]'::JSONB)
       END::JSONB AS contact_channels,
       COALESCE(p.first_name, '') AS first_name,
       COALESCE(p.last_name, '') AS last_name,
       COALESCE(p.nickname, '') AS nickname,
       COALESCE(p.faculty, '') AS faculty,
       p.academic_year,
       (CASE WHEN u.role = 'participant' THEN COALESCE(p.dietary_requirements, '') ELSE COALESCE(sp.dietary_requirements, '') END)::TEXT AS dietary_requirements,
       (CASE WHEN u.role = 'participant' THEN COALESCE(p.food_allergies, '') ELSE COALESCE(sp.food_allergies, '') END)::TEXT AS food_allergies,
       COALESCE(p.medical_notes, '') AS medical_notes,
       COALESCE(p.emergency_contact_name, '') AS emergency_contact_name,
       COALESCE(p.emergency_contact_phone, '') AS emergency_contact_phone,
       COALESCE(sp.religion, '') AS religion,
       COALESCE(sp.other_information, '') AS other_information,
       COALESCE(p.registration_status, '') AS registration_status,
       gm.group_id,
       g.code AS group_code,
       g.name AS group_name,
       gm.member_type
FROM users u
LEFT JOIN participants p ON p.user_id = u.id
LEFT JOIN staff_profiles sp ON sp.user_id = u.id
LEFT JOIN group_members gm ON gm.user_id = u.id
LEFT JOIN groups g ON g.id = gm.group_id
WHERE u.id = $1 AND u.is_active = TRUE
  AND EXISTS (
      SELECT 1 FROM group_members allowed
      WHERE allowed.user_id = u.id AND allowed.group_id = $2
  );

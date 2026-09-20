-- name: UpsertLineUser :one
INSERT INTO users (line_user_id, display_name, picture_url)
VALUES ($1, $2, $3)
ON CONFLICT (line_user_id) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    picture_url = EXCLUDED.picture_url
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: IncrementSessionVersion :exec
UPDATE users SET session_version = session_version + 1 WHERE id = $1;

-- name: ListStaffRolesByUserID :many
SELECT sr.id, sr.user_id, sr.department_id, d.code AS department_code,
       d.name AS department_name, d.can_join_group, sr.position,
       sr.created_at, sr.updated_at
FROM staff_roles sr
JOIN departments d ON d.id = sr.department_id
WHERE sr.user_id = $1
ORDER BY d.name, sr.position;

-- name: ListUsersForAdmin :many
SELECT u.id, u.display_name, u.picture_url, u.role, u.is_active,
       COALESCE(p.nickname, '') AS nickname,
       COALESCE(NULLIF(btrim(concat_ws(' ', p.first_name, p.last_name)), ''), u.display_name) AS full_name,
       COALESCE(p.id IS NOT NULL AND p.registration_status = 'registered', FALSE)::BOOLEAN AS is_registered_participant,
       EXISTS (
           SELECT 1
           FROM staff_roles sr
           JOIN departments d ON d.id = sr.department_id
           WHERE sr.user_id = u.id AND d.can_join_group = TRUE
       ) AS is_eligible_mentor,
       gm.group_id, COALESCE(g.code, '') AS group_code,
       COALESCE(g.name, '') AS group_name, COALESCE(gm.member_type, '') AS member_type
FROM users u
LEFT JOIN participants p ON p.user_id = u.id
LEFT JOIN group_members gm ON gm.user_id = u.id
LEFT JOIN groups g ON g.id = gm.group_id
ORDER BY u.role, COALESCE(NULLIF(p.nickname, ''), u.display_name), u.id;

-- name: CreateGroup :one
INSERT INTO groups (code, name, color, description, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetGroupByID :one
SELECT * FROM groups WHERE id = $1;

-- name: GetGroupMembershipForUser :one
SELECT gm.id, gm.group_id, gm.user_id, gm.member_type, gm.assigned_by,
       gm.assigned_at, g.code AS group_code, g.name AS group_name
FROM group_members gm
JOIN groups g ON g.id = gm.group_id
WHERE gm.user_id = $1;

-- name: GetGroupEligibility :one
SELECT u.id AS user_id, u.role,
       EXISTS (
           SELECT 1 FROM participants p
           WHERE p.user_id = u.id AND p.registration_status = 'registered'
       ) AS is_registered_participant,
       EXISTS (
           SELECT 1 FROM staff_roles sr
           JOIN departments d ON d.id = sr.department_id
           WHERE sr.user_id = u.id AND d.can_join_group = TRUE
       ) AS is_eligible_mentor
FROM users u
WHERE u.id = $1 AND u.is_active = TRUE;

-- name: AssignGroupMember :one
INSERT INTO group_members (group_id, user_id, member_type, assigned_by)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id) DO UPDATE SET
    group_id = EXCLUDED.group_id,
    member_type = EXCLUDED.member_type,
    assigned_by = EXCLUDED.assigned_by,
    assigned_at = NOW()
RETURNING *;

-- name: ListGroupMembers :many
SELECT gm.user_id, gm.member_type, u.role, u.display_name, u.picture_url,
       COALESCE(p.nickname, '') AS nickname
FROM group_members gm
JOIN users u ON u.id = gm.user_id
LEFT JOIN participants p ON p.user_id = u.id
WHERE gm.group_id = $1
ORDER BY gm.member_type, COALESCE(NULLIF(p.nickname, ''), u.display_name);

-- name: ListGroupsForAdmin :many
SELECT g.id, g.code, g.name, g.color, g.description, g.created_by,
       g.created_at, g.updated_at,
       COUNT(gm.id) FILTER (WHERE gm.member_type = 'participant')::BIGINT AS participant_count,
       COUNT(gm.id) FILTER (WHERE gm.member_type = 'mentor')::BIGINT AS mentor_count
FROM groups g
LEFT JOIN group_members gm ON gm.group_id = g.id
GROUP BY g.id
ORDER BY g.code, g.name;

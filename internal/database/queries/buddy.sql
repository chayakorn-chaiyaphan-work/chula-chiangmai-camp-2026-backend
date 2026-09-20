-- name: ListEligibleParticipantUserIDs :many
SELECT u.id
FROM users u
JOIN participants p ON p.user_id = u.id
WHERE u.role = 'participant'
  AND u.is_active = TRUE
  AND p.registration_status = 'registered'
ORDER BY u.id;

-- name: ListEligibleStaffUserIDs :many
SELECT id
FROM users
WHERE role IN ('staff', 'admin') AND is_active = TRUE
ORDER BY id;

-- name: CreateBuddyMembership :one
INSERT INTO buddy_pairs (
    generation_id, buddy_group_id, scope, user_id, generated_by
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetLatestBuddyMembership :one
WITH latest_generation AS (
    SELECT generation_id
    FROM buddy_pairs
    WHERE scope = $2
    GROUP BY generation_id
    ORDER BY MAX(created_at) DESC
    LIMIT 1
)
SELECT bp.generation_id, bp.buddy_group_id, bp.scope, bp.created_at
FROM buddy_pairs bp
JOIN latest_generation latest ON latest.generation_id = bp.generation_id
WHERE bp.user_id = $1 AND bp.scope = $2;

-- name: ListBuddyGroupMembers :many
SELECT bp.user_id, u.role, u.display_name, u.picture_url,
       COALESCE(p.nickname, '') AS nickname
FROM buddy_pairs bp
JOIN users u ON u.id = bp.user_id
LEFT JOIN participants p ON p.user_id = u.id
WHERE bp.generation_id = $1 AND bp.buddy_group_id = $2
ORDER BY COALESCE(NULLIF(p.nickname, ''), u.display_name);

-- name: ListBuddyGenerationMembers :many
WITH latest_generations AS (
    SELECT generation_id, scope, MAX(created_at)::TIMESTAMPTZ AS created_at
    FROM buddy_pairs
    GROUP BY generation_id, scope
    ORDER BY MAX(created_at) DESC
    LIMIT 20
)
SELECT bp.generation_id, bp.buddy_group_id, bp.scope, latest.created_at,
       generator.display_name AS generated_by_name,
       bp.user_id, u.role, u.display_name, u.picture_url,
       COALESCE(p.nickname, '') AS nickname
FROM latest_generations latest
JOIN buddy_pairs bp ON bp.generation_id = latest.generation_id
JOIN users u ON u.id = bp.user_id
JOIN users generator ON generator.id = bp.generated_by
LEFT JOIN participants p ON p.user_id = u.id
ORDER BY latest.created_at DESC, bp.buddy_group_id,
         COALESCE(NULLIF(p.nickname, ''), u.display_name);

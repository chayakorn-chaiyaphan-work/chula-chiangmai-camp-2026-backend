-- name: CreateAnnouncement :one
INSERT INTO announcements (
    title, message, audience, target_group_id, created_by
)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: MarkAnnouncementSent :exec
UPDATE announcements
SET delivery_status = 'sent', delivery_error = '', published_at = NOW()
WHERE id = $1;

-- name: MarkAnnouncementFailed :exec
UPDATE announcements
SET delivery_status = 'failed', delivery_error = $2
WHERE id = $1;

-- name: ListAnnouncementRecipients :many
SELECT DISTINCT u.line_user_id
FROM users u
LEFT JOIN group_members gm ON gm.user_id = u.id
LEFT JOIN participants p ON p.user_id = u.id
WHERE u.is_active = TRUE
  AND (
      sqlc.arg(audience)::TEXT = 'all'
      OR (
          sqlc.arg(audience)::TEXT = 'participants'
          AND u.role = 'participant'
          AND p.registration_status = 'registered'
      )
      OR (sqlc.arg(audience)::TEXT = 'staff' AND u.role IN ('staff', 'admin'))
      OR (
          sqlc.arg(audience)::TEXT = 'group'
          AND gm.group_id = sqlc.narg(target_group_id)::UUID
      )
  )
ORDER BY u.line_user_id;

-- name: ListAnnouncementsForUser :many
SELECT a.*
FROM announcements a
JOIN users u ON u.id = sqlc.arg(user_id)::UUID
LEFT JOIN group_members gm ON gm.user_id = u.id
LEFT JOIN participants p ON p.user_id = u.id
WHERE a.delivery_status = 'sent'
  AND (
      a.audience = 'all'
      OR (a.audience = 'participants' AND u.role = 'participant' AND p.registration_status = 'registered')
      OR (a.audience = 'staff' AND u.role IN ('staff', 'admin'))
      OR (a.audience = 'group' AND a.target_group_id = gm.group_id)
  )
ORDER BY a.published_at DESC NULLS LAST, a.created_at DESC
LIMIT 50;

-- name: ListAllAnnouncements :many
SELECT *
FROM announcements
ORDER BY created_at DESC
LIMIT 100;

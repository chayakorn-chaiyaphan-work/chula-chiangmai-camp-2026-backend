-- name: ListPublishedActivities :many
SELECT *
FROM activities
WHERE status = 'published'
ORDER BY starts_at, name;

-- name: ListAllActivities :many
SELECT *
FROM activities
ORDER BY starts_at, name;

-- name: CreateActivity :one
INSERT INTO activities (name, description, location, starts_at, ends_at, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateActivity :one
UPDATE activities
SET name = $2,
    description = $3,
    location = $4,
    starts_at = $5,
    ends_at = $6,
    status = $7
WHERE id = $1
RETURNING *;

-- name: GetActivityByID :one
SELECT * FROM activities WHERE id = $1;

-- name: CreateActivityCheckin :one
INSERT INTO activity_checkins (activity_id, user_id, group_id, checked_in_by)
SELECT $1, gm.user_id, gm.group_id, gm.user_id
FROM group_members gm
WHERE gm.user_id = $2 AND gm.group_id = $3
RETURNING *;

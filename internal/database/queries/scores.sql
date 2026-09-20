-- name: CreateScoreEvent :one
INSERT INTO score_events (
    group_id, points, reason, activity_id, created_by, reversal_of
)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetScoreEventByID :one
SELECT * FROM score_events WHERE id = $1;

-- name: ListScoreboard :many
WITH totals AS (
    SELECT g.id, g.code, g.name, g.color,
           COALESCE(SUM(se.points), 0)::BIGINT AS total_score
    FROM groups g
    LEFT JOIN score_events se ON se.group_id = g.id
    GROUP BY g.id, g.code, g.name, g.color
)
SELECT id, code, name, color, total_score,
       DENSE_RANK() OVER (ORDER BY total_score DESC)::BIGINT AS rank
FROM totals
ORDER BY total_score DESC, name ASC;

-- name: ListScoreEventsForAdmin :many
SELECT se.id, se.group_id, g.code AS group_code, g.name AS group_name,
       se.points, se.reason, se.activity_id, COALESCE(a.name, '') AS activity_name,
       se.created_by, u.display_name AS created_by_name, se.reversal_of, se.created_at
FROM score_events se
JOIN groups g ON g.id = se.group_id
JOIN users u ON u.id = se.created_by
LEFT JOIN activities a ON a.id = se.activity_id
ORDER BY se.created_at DESC
LIMIT 200;

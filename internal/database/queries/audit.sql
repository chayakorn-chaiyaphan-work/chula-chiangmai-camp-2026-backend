-- name: CreateAuditLog :one
INSERT INTO audit_logs (
    actor_user_id, action, entity_type, entity_id, old_values, new_values,
    request_id, ip_address
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

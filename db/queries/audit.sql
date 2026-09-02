-- name: CreateAuditLog :exec
INSERT INTO tbl_audit_logs (
    id, user_id, module, activity, ip_address, old_value, new_value, remarks, record_ref
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAuditLogs :many
SELECT * FROM tbl_audit_logs ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: CountAuditLogs :one
SELECT COUNT(*) FROM tbl_audit_logs;

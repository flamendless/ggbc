-- name: GetUserByID :one
SELECT * FROM tbl_users WHERE id = ? LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM tbl_users WHERE email = ? LIMIT 1;

-- name: ListUsers :many
SELECT * FROM tbl_users ORDER BY created_at DESC;

-- name: CreateUser :one
INSERT INTO tbl_users (
    id, email, password_hash, user_type, account_status, first_name, last_name
) VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateUser :one
UPDATE tbl_users
SET email = ?, user_type = ?, account_status = ?, first_name = ?, last_name = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE tbl_users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: UpdateUserLoginSuccess :exec
UPDATE tbl_users
SET failed_login_count = 0, locked_until = NULL, last_login_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: UpdateUserLoginFailure :exec
UPDATE tbl_users
SET failed_login_count = failed_login_count + 1, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: LockUser :exec
UPDATE tbl_users SET locked_until = ?, account_status = 'LOCKED', updated_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: CountUsers :one
SELECT COUNT(*) FROM tbl_users;

-- name: CreateRefreshToken :exec
INSERT INTO tbl_refresh_tokens (id, jti_hash, user_id, expires_at)
VALUES (?, ?, ?, ?);

-- name: GetRefreshTokenByJTIHash :one
SELECT * FROM tbl_refresh_tokens WHERE jti_hash = ? LIMIT 1;

-- name: RevokeRefreshToken :exec
UPDATE tbl_refresh_tokens SET revoked_at = CURRENT_TIMESTAMP WHERE jti_hash = ?;

-- name: RevokeAllUserRefreshTokens :exec
UPDATE tbl_refresh_tokens SET revoked_at = CURRENT_TIMESTAMP WHERE user_id = ? AND revoked_at IS NULL;

-- name: CreatePasswordResetToken :exec
INSERT INTO tbl_password_reset_tokens (id, token_hash, user_id, expires_at)
VALUES (?, ?, ?, ?);

-- name: GetPasswordResetTokenByHash :one
SELECT * FROM tbl_password_reset_tokens WHERE token_hash = ? LIMIT 1;

-- name: MarkPasswordResetTokenUsed :exec
UPDATE tbl_password_reset_tokens SET used_at = CURRENT_TIMESTAMP WHERE id = ?;

-- name: GetUserPermissions :many
SELECT p.key
FROM tbl_permissions p
JOIN tbl_user_type_permissions utp ON utp.permission_id = p.id
JOIN tbl_users u ON u.user_type = utp.user_type
WHERE u.id = ?;

-- name: ListPendingInviteTokens :many
SELECT prt.id, prt.user_id, prt.expires_at, prt.created_at, u.email, u.user_type
FROM tbl_password_reset_tokens prt
JOIN tbl_users u ON u.id = prt.user_id
WHERE prt.used_at IS NULL
  AND prt.expires_at > CURRENT_TIMESTAMP
  AND u.account_status = 'INACTIVE'
ORDER BY prt.created_at DESC;

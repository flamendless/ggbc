-- name: ListMinistries :many
SELECT * FROM tbl_ministries ORDER BY sort_order ASC, name ASC;

-- name: GetMinistryByID :one
SELECT * FROM tbl_ministries WHERE id = ? LIMIT 1;

-- name: CreateMinistry :one
INSERT INTO tbl_ministries (id, name, description, sort_order, status, created_by)
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateMinistry :one
UPDATE tbl_ministries SET
    name = ?,
    description = ?,
    sort_order = ?,
    status = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteMinistry :exec
DELETE FROM tbl_ministries WHERE id = ?;

-- name: ListMinistryImages :many
SELECT * FROM tbl_ministry_images WHERE ministry_id = ? ORDER BY sort_order ASC, created_at ASC;

-- name: GetMinistryImageByID :one
SELECT * FROM tbl_ministry_images WHERE id = ? LIMIT 1;

-- name: CreateMinistryImage :one
INSERT INTO tbl_ministry_images (id, ministry_id, file_path, alt_text, sort_order)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: DeleteMinistryImage :exec
DELETE FROM tbl_ministry_images WHERE id = ?;

-- name: ListShowcaseImages :many
SELECT * FROM tbl_showcase_images ORDER BY sort_order ASC, created_at ASC;

-- name: GetShowcaseImageByID :one
SELECT * FROM tbl_showcase_images WHERE id = ? LIMIT 1;

-- name: CreateShowcaseImage :one
INSERT INTO tbl_showcase_images (id, title, alt_text, file_path, sort_order, status, created_by)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateShowcaseImage :one
UPDATE tbl_showcase_images SET
    title = ?,
    alt_text = ?,
    file_path = ?,
    sort_order = ?,
    status = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteShowcaseImage :exec
DELETE FROM tbl_showcase_images WHERE id = ?;

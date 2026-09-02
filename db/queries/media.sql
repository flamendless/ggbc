-- name: ListMediaAssets :many
SELECT * FROM tbl_media_assets ORDER BY sort_order, title;

-- name: CreateMediaAsset :one
INSERT INTO tbl_media_assets (
    id, title, alt_text, source_type, file_path, external_url, sort_order, status, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

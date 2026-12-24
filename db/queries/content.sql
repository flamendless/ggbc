-- name: ListContentPages :many
SELECT * FROM tbl_content_pages ORDER BY sort_order, title;

-- name: GetContentPageByKey :one
SELECT * FROM tbl_content_pages WHERE page_key = ? LIMIT 1;

-- name: GetPublishedContentPageByKey :one
SELECT * FROM tbl_content_pages WHERE page_key = ? AND status = 'PUBLISHED' LIMIT 1;

-- name: GetContentPageByID :one
SELECT * FROM tbl_content_pages WHERE id = ? LIMIT 1;

-- name: UpsertContentPage :one
INSERT INTO tbl_content_pages (id, page_key, title, body_html, status, sort_order, updated_by)
VALUES (?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(page_key) DO UPDATE SET
    title = excluded.title,
    body_html = excluded.body_html,
    status = excluded.status,
    sort_order = excluded.sort_order,
    updated_by = excluded.updated_by,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

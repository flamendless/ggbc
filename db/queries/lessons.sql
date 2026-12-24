-- name: CreateLesson :one
INSERT INTO tbl_lessons (
    id, title, slug, description, preached_at, scripture_ref, bible_book,
    series_id, status, source_type, file_path, gdrive_url, original_filename,
    mime_type, file_size, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetLessonByID :one
SELECT * FROM tbl_lessons WHERE id = ? LIMIT 1;

-- name: GetLessonBySlug :one
SELECT * FROM tbl_lessons WHERE slug = ? LIMIT 1;

-- name: ListLessons :many
SELECT * FROM tbl_lessons
WHERE (? = '' OR status = ?)
ORDER BY preached_at DESC, created_at DESC
LIMIT ? OFFSET ?;

-- name: CountLessons :one
SELECT COUNT(*) FROM tbl_lessons WHERE (? = '' OR status = ?);

-- name: CountAnonymousDraftLessons :one
SELECT COUNT(*) FROM tbl_lessons
WHERE status = 'DRAFT' AND (created_by IS NULL OR TRIM(created_by) = '');

-- name: CountDraftContentPages :one
SELECT COUNT(*) FROM tbl_content_pages WHERE status = 'DRAFT';

-- name: UpdateLesson :one
UPDATE tbl_lessons SET
    title = ?, slug = ?, description = ?, preached_at = ?, scripture_ref = ?,
    bible_book = ?, series_id = ?, status = ?, source_type = ?, file_path = ?,
    gdrive_url = ?, original_filename = ?, mime_type = ?, file_size = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteLesson :exec
DELETE FROM tbl_lessons WHERE id = ?;

-- name: SearchLessonsByText :many
SELECT * FROM tbl_lessons
WHERE title LIKE '%' || ? || '%'
   OR description LIKE '%' || ? || '%'
   OR scripture_ref LIKE '%' || ? || '%'
   OR bible_book LIKE '%' || ? || '%'
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: CreateLessonSeries :one
INSERT INTO tbl_lesson_series (id, title, slug, description)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: ListLessonSeries :many
SELECT * FROM tbl_lesson_series ORDER BY title;

-- name: GetLessonSeriesByID :one
SELECT * FROM tbl_lesson_series WHERE id = ? LIMIT 1;

-- name: GetOrCreateTag :one
INSERT INTO tbl_tags (id, name) VALUES (?, ?)
ON CONFLICT(name) DO UPDATE SET name = excluded.name
RETURNING *;

-- name: GetTagByName :one
SELECT * FROM tbl_tags WHERE name = ? LIMIT 1;

-- name: ListTags :many
SELECT * FROM tbl_tags ORDER BY name;

-- name: AddLessonTag :exec
INSERT OR IGNORE INTO tbl_lesson_tags (lesson_id, tag_id) VALUES (?, ?);

-- name: RemoveLessonTags :exec
DELETE FROM tbl_lesson_tags WHERE lesson_id = ?;

-- name: ListLessonTags :many
SELECT t.* FROM tbl_tags t
JOIN tbl_lesson_tags lt ON lt.tag_id = t.id
WHERE lt.lesson_id = ?;

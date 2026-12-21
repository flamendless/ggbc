-- name: CreateAnonUpload :exec
INSERT INTO tbl_anon_uploads (
    id, lesson_id, occasion, occasion_other, uploader_name,
    ip_address, user_agent, client_platform, client_browser
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetAnonUploadByLessonID :one
SELECT * FROM tbl_anon_uploads WHERE lesson_id = ? LIMIT 1;
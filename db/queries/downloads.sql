-- name: CreateDownloadLog :exec
INSERT INTO tbl_download_logs (id, lesson_id, user_id, ip_address, user_agent)
VALUES (?, ?, ?, ?, ?);

-- name: ListDownloadLogs :many
SELECT * FROM tbl_download_logs ORDER BY created_at DESC LIMIT ? OFFSET ?;

-- name: CountDownloadLogs :one
SELECT COUNT(*) FROM tbl_download_logs;

-- name: CountDownloadsByLesson :many
SELECT lesson_id, COUNT(*) as count FROM tbl_download_logs GROUP BY lesson_id;

-- name: CountDownloadLogsSince :one
SELECT COUNT(*) FROM tbl_download_logs WHERE created_at >= ?;

-- name: DownloadsPerDay :many
SELECT date(created_at) AS day, COUNT(*) AS count
FROM tbl_download_logs
WHERE created_at >= ?
GROUP BY date(created_at)
ORDER BY day;

-- name: TopDownloadedLessons :many
SELECT lesson_id, COUNT(*) AS count
FROM tbl_download_logs
GROUP BY lesson_id
ORDER BY count DESC
LIMIT ?;

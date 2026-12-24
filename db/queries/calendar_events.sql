-- name: ListCalendarEvents :many
SELECT * FROM tbl_calendar_events ORDER BY starts_at DESC;

-- name: GetCalendarEventByID :one
SELECT * FROM tbl_calendar_events WHERE id = ? LIMIT 1;

-- name: CreateCalendarEvent :one
INSERT INTO tbl_calendar_events (
    id, title, description, location, starts_at, ends_at, all_day, status, created_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateCalendarEvent :one
UPDATE tbl_calendar_events SET
    title = ?,
    description = ?,
    location = ?,
    starts_at = ?,
    ends_at = ?,
    all_day = ?,
    status = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteCalendarEvent :exec
DELETE FROM tbl_calendar_events WHERE id = ?;

-- name: ListPublishedCalendarEventsInRange :many
SELECT * FROM tbl_calendar_events
WHERE status = 'PUBLISHED'
  AND starts_at < ?
  AND ends_at > ?
ORDER BY starts_at ASC;

-- name: CountUpcomingCalendarEvents :one
SELECT COUNT(*) FROM tbl_calendar_events
WHERE starts_at >= ? AND starts_at <= ?;
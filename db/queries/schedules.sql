-- name: ListSchedules :many
SELECT * FROM tbl_schedules ORDER BY sort_order ASC, name ASC;

-- name: GetScheduleByID :one
SELECT * FROM tbl_schedules WHERE id = ? LIMIT 1;

-- name: CreateSchedule :one
INSERT INTO tbl_schedules (id, name, start_time, end_time, sort_order)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: UpdateSchedule :one
UPDATE tbl_schedules SET
    name = ?,
    start_time = ?,
    end_time = ?,
    sort_order = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?
RETURNING *;

-- name: DeleteSchedule :exec
DELETE FROM tbl_schedules WHERE id = ?;

-- name: ListScheduleDays :many
SELECT * FROM tbl_schedule_days WHERE schedule_id = ? ORDER BY day_of_week ASC;

-- name: DeleteScheduleDays :exec
DELETE FROM tbl_schedule_days WHERE schedule_id = ?;

-- name: CreateScheduleDay :exec
INSERT INTO tbl_schedule_days (schedule_id, day_of_week) VALUES (?, ?);

-- +goose Up
CREATE TABLE tbl_schedules (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    start_time TEXT NOT NULL,
    end_time TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_schedule_days (
    schedule_id TEXT NOT NULL REFERENCES tbl_schedules(id) ON DELETE CASCADE,
    day_of_week TEXT NOT NULL,
    PRIMARY KEY (schedule_id, day_of_week)
);

CREATE TABLE tbl_ministries (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    created_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_ministry_images (
    id TEXT PRIMARY KEY,
    ministry_id TEXT NOT NULL REFERENCES tbl_ministries(id) ON DELETE CASCADE,
    file_path TEXT NOT NULL,
    alt_text TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_showcase_images (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    alt_text TEXT NOT NULL DEFAULT '',
    file_path TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    created_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_schedules_sort_order ON tbl_schedules(sort_order);
CREATE INDEX idx_ministries_sort_order ON tbl_ministries(sort_order);
CREATE INDEX idx_ministry_images_ministry_id ON tbl_ministry_images(ministry_id);
CREATE INDEX idx_showcase_images_sort_order ON tbl_showcase_images(sort_order);

INSERT INTO tbl_schedules (id, name, start_time, end_time, sort_order) VALUES
    ('seed-schedule-sunday', 'Sunday Worship Service', '09:00', '11:30', 0);

INSERT INTO tbl_schedule_days (schedule_id, day_of_week) VALUES
    ('seed-schedule-sunday', 'SUNDAY');

INSERT INTO tbl_ministries (id, name, description, sort_order, status) VALUES
    ('seed-ministry-youth', 'Youth Ministry', '<p>Equipping the next generation to know and serve Christ.</p>', 0, 'PUBLISHED');

-- +goose Down
DROP TABLE IF EXISTS tbl_showcase_images;
DROP TABLE IF EXISTS tbl_ministry_images;
DROP TABLE IF EXISTS tbl_ministries;
DROP TABLE IF EXISTS tbl_schedule_days;
DROP TABLE IF EXISTS tbl_schedules;

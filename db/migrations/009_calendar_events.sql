-- +goose Up
CREATE TABLE tbl_calendar_events (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    location TEXT NOT NULL DEFAULT '',
    starts_at DATETIME NOT NULL,
    ends_at DATETIME NOT NULL,
    all_day INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    created_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_calendar_events_starts_at ON tbl_calendar_events(starts_at);
CREATE INDEX idx_calendar_events_status ON tbl_calendar_events(status);

-- +goose Down
DROP TABLE IF EXISTS tbl_calendar_events;
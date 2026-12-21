-- +goose Up
CREATE TABLE tbl_anon_uploads (
    id TEXT PRIMARY KEY,
    lesson_id TEXT NOT NULL REFERENCES tbl_lessons(id) ON DELETE CASCADE,
    occasion TEXT NOT NULL,
    occasion_other TEXT NOT NULL DEFAULT '',
    uploader_name TEXT NOT NULL DEFAULT '',
    ip_address TEXT NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    client_platform TEXT NOT NULL DEFAULT '',
    client_browser TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_anon_uploads_lesson_id ON tbl_anon_uploads(lesson_id);
CREATE INDEX idx_anon_uploads_created_at ON tbl_anon_uploads(created_at);

-- +goose Down
DROP TABLE IF EXISTS tbl_anon_uploads;
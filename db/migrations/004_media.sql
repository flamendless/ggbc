-- +goose Up
CREATE TABLE tbl_media_assets (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    alt_text TEXT NOT NULL DEFAULT '',
    source_type TEXT NOT NULL DEFAULT 'UPLOAD',
    file_path TEXT NOT NULL DEFAULT '',
    external_url TEXT NOT NULL DEFAULT '',
    sort_order INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    created_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE IF EXISTS tbl_media_assets;

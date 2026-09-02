-- +goose Up
CREATE TABLE tbl_lesson_series (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_lessons (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    slug TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    preached_at DATETIME,
    scripture_ref TEXT NOT NULL DEFAULT '',
    bible_book TEXT NOT NULL DEFAULT '',
    series_id TEXT REFERENCES tbl_lesson_series(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'DRAFT',
    source_type TEXT NOT NULL DEFAULT 'UPLOAD',
    file_path TEXT NOT NULL DEFAULT '',
    gdrive_url TEXT NOT NULL DEFAULT '',
    original_filename TEXT NOT NULL DEFAULT '',
    mime_type TEXT NOT NULL DEFAULT '',
    file_size INTEGER NOT NULL DEFAULT 0,
    created_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_lessons_status ON tbl_lessons(status);
CREATE INDEX idx_lessons_series_id ON tbl_lessons(series_id);
CREATE INDEX idx_lessons_preached_at ON tbl_lessons(preached_at);

CREATE TABLE tbl_tags (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tbl_lesson_tags (
    lesson_id TEXT NOT NULL REFERENCES tbl_lessons(id) ON DELETE CASCADE,
    tag_id TEXT NOT NULL REFERENCES tbl_tags(id) ON DELETE CASCADE,
    PRIMARY KEY (lesson_id, tag_id)
);

CREATE VIRTUAL TABLE tbl_lessons_fts USING fts5(
    title,
    description,
    scripture_ref,
    bible_book,
    content='tbl_lessons',
    content_rowid='rowid'
);

-- +goose StatementBegin
CREATE TRIGGER tbl_lessons_ai AFTER INSERT ON tbl_lessons BEGIN
    INSERT INTO tbl_lessons_fts(rowid, title, description, scripture_ref, bible_book)
    VALUES (new.rowid, new.title, new.description, new.scripture_ref, new.bible_book);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tbl_lessons_ad AFTER DELETE ON tbl_lessons BEGIN
    INSERT INTO tbl_lessons_fts(tbl_lessons_fts, rowid, title, description, scripture_ref, bible_book)
    VALUES ('delete', old.rowid, old.title, old.description, old.scripture_ref, old.bible_book);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tbl_lessons_au AFTER UPDATE ON tbl_lessons BEGIN
    INSERT INTO tbl_lessons_fts(tbl_lessons_fts, rowid, title, description, scripture_ref, bible_book)
    VALUES ('delete', old.rowid, old.title, old.description, old.scripture_ref, old.bible_book);
    INSERT INTO tbl_lessons_fts(rowid, title, description, scripture_ref, bible_book)
    VALUES (new.rowid, new.title, new.description, new.scripture_ref, new.bible_book);
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS tbl_lessons_au;
DROP TRIGGER IF EXISTS tbl_lessons_ad;
DROP TRIGGER IF EXISTS tbl_lessons_ai;
DROP TABLE IF EXISTS tbl_lessons_fts;
DROP TABLE IF EXISTS tbl_lesson_tags;
DROP TABLE IF EXISTS tbl_tags;
DROP TABLE IF EXISTS tbl_lessons;
DROP TABLE IF EXISTS tbl_lesson_series;

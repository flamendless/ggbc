-- +goose Up
CREATE TABLE tbl_content_pages (
    id TEXT PRIMARY KEY,
    page_key TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    body_html TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'DRAFT',
    sort_order INTEGER NOT NULL DEFAULT 0,
    updated_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO tbl_content_pages (id, page_key, title, body_html, status, sort_order) VALUES
    ('page-about', 'ABOUT', 'About Us', '<p>Gospel of Grace Baptist Church - placeholder content.</p>', 'DRAFT', 1),
    ('page-history', 'HISTORY', 'Our History', '<p>Church history - placeholder content.</p>', 'DRAFT', 2),
    ('page-mission', 'MISSION', 'Our Mission', '<p>Our mission - placeholder content.</p>', 'DRAFT', 3),
    ('page-vision', 'VISION', 'Our Vision', '<p>Our vision - placeholder content.</p>', 'DRAFT', 4),
    ('page-goals', 'GOALS', 'Our Goals', '<p>Our goals - placeholder content.</p>', 'DRAFT', 5);

-- +goose Down
DROP TABLE IF EXISTS tbl_content_pages;

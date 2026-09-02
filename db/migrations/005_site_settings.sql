-- +goose Up
CREATE TABLE tbl_site_settings (
    id TEXT PRIMARY KEY DEFAULT 'default',
    church_address TEXT NOT NULL DEFAULT '',
    main_verse TEXT NOT NULL DEFAULT '',
    main_verse_ref TEXT NOT NULL DEFAULT '',
    google_maps_embed_url TEXT NOT NULL DEFAULT '',
    facebook_url TEXT NOT NULL DEFAULT '',
    youtube_url TEXT NOT NULL DEFAULT '',
    pastor_name TEXT NOT NULL DEFAULT '',
    pastor_life_verse TEXT NOT NULL DEFAULT '',
    pastor_life_verse_ref TEXT NOT NULL DEFAULT '',
    pastor_bio TEXT NOT NULL DEFAULT '',
    pastor_image_path TEXT NOT NULL DEFAULT '',
    updated_by TEXT REFERENCES tbl_users(id) ON DELETE SET NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO tbl_site_settings (
    id,
    church_address,
    main_verse,
    main_verse_ref,
    google_maps_embed_url,
    facebook_url,
    youtube_url,
    pastor_name,
    pastor_life_verse,
    pastor_life_verse_ref,
    pastor_bio,
    pastor_image_path
) VALUES (
    'default',
    'General Trias, Cavite, Philippines',
    'For by grace are ye saved through faith; and that not of yourselves: it is the gift of God.',
    'Ephesians 2:8',
    'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3864.5!2d120.88!3d14.38!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x0%3A0x0!2zMTTCsDIyJzQ4LjAiTiAxMjDCsDUyJzQ4LjAiRQ!5e0!3m2!1sen!2sph!4v1',
    'https://www.facebook.com/',
    'https://www.youtube.com/',
    'Rev. Pastor Name',
    'But my God shall supply all your need according to his riches in glory by Christ Jesus.',
    'Philippians 4:19',
    '<p>Our pastor has faithfully served the Lord and this congregation with a heart for preaching the Gospel of Grace. With years of ministry experience, he leads our church family in worship, discipleship, and community outreach.</p>',
    '/static/images/pastor-placeholder.svg'
);

UPDATE tbl_content_pages SET
    body_html = '<p>To be a Christ-centered community that glorifies God through faithful worship, sound doctrine, and loving service to our neighbors in General Trias and beyond.</p>',
    status = 'PUBLISHED'
WHERE page_key = 'VISION';

UPDATE tbl_content_pages SET
    body_html = '<p>To proclaim the Gospel of Grace, make disciples of Jesus Christ, and nurture believers through biblical teaching, prayer, and fellowship - equipping every member to live out their faith daily.</p>',
    status = 'PUBLISHED'
WHERE page_key = 'MISSION';

UPDATE tbl_content_pages SET
    body_html = '<p>To establish a vibrant church family rooted in Scripture, reach the lost with the message of salvation, support missions work, and raise up the next generation of faithful servants of Christ.</p>',
    status = 'PUBLISHED'
WHERE page_key = 'GOALS';

-- +goose Down
DROP TABLE IF EXISTS tbl_site_settings;

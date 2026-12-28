-- name: GetSiteSettings :one
SELECT * FROM tbl_site_settings WHERE id = 'default' LIMIT 1;

-- name: UpsertSiteSettings :one
INSERT INTO tbl_site_settings (
    id,
    church_address,
    main_verse,
    main_verse_ref,
    google_maps_embed_url,
    google_maps_url,
    facebook_url,
    youtube_url,
    instagram_url,
    tiktok_url,
    x_url,
    pastor_name,
    pastor_life_verse,
    pastor_life_verse_ref,
    pastor_bio,
    pastor_image_path,
    updated_by
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    church_address = excluded.church_address,
    main_verse = excluded.main_verse,
    main_verse_ref = excluded.main_verse_ref,
    google_maps_embed_url = excluded.google_maps_embed_url,
    google_maps_url = excluded.google_maps_url,
    facebook_url = excluded.facebook_url,
    youtube_url = excluded.youtube_url,
    instagram_url = excluded.instagram_url,
    tiktok_url = excluded.tiktok_url,
    x_url = excluded.x_url,
    pastor_name = excluded.pastor_name,
    pastor_life_verse = excluded.pastor_life_verse,
    pastor_life_verse_ref = excluded.pastor_life_verse_ref,
    pastor_bio = excluded.pastor_bio,
    pastor_image_path = excluded.pastor_image_path,
    updated_by = excluded.updated_by,
    updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- +goose Up
ALTER TABLE tbl_site_settings ADD COLUMN google_maps_url TEXT NOT NULL DEFAULT 'https://maps.app.goo.gl/4ThxDJUK68NabyAK7?g_st=ac';
ALTER TABLE tbl_site_settings ADD COLUMN instagram_url TEXT NOT NULL DEFAULT '';
ALTER TABLE tbl_site_settings ADD COLUMN tiktok_url TEXT NOT NULL DEFAULT '';
ALTER TABLE tbl_site_settings ADD COLUMN x_url TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE tbl_site_settings DROP COLUMN x_url;
ALTER TABLE tbl_site_settings DROP COLUMN tiktok_url;
ALTER TABLE tbl_site_settings DROP COLUMN instagram_url;
ALTER TABLE tbl_site_settings DROP COLUMN google_maps_url;
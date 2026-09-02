-- +goose Up
UPDATE tbl_site_settings SET
    church_address = 'Metropolis Greens, Brgy. Manggahan, General Trias, Cavite, Philippines',
    google_maps_embed_url = 'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3866.276471419465!2d120.90369279999999!3d14.295362400000004!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x3397d61901adbf01%3A0x2aaaf3a520d35b1e!2sGospel%20of%20Grace%20Baptist%20Church!5e0!3m2!1sen!2sph!4v1788316122453!5m2!1sen!2sph',
    facebook_url = 'https://www.facebook.com/GospelofGraceBaptistChurchPH',
    youtube_url = 'https://www.youtube.com/@gospelofgracebaptistchurch2014',
    pastor_name = 'Edgar Tamayo',
    updated_at = CURRENT_TIMESTAMP
WHERE id = 'default';

-- +goose Down
UPDATE tbl_site_settings SET
    church_address = 'General Trias, Cavite, Philippines',
    google_maps_embed_url = 'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d3864.5!2d120.88!3d14.38!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x0%3A0x0!2zMTTCsDIyJzQ4LjAiTiAxMjDCsDUyJzQ4LjAiRQ!5e0!3m2!1sen!2sph!4v1',
    facebook_url = 'https://www.facebook.com/',
    youtube_url = 'https://www.youtube.com/',
    pastor_name = 'Rev. Pastor Name',
    updated_at = CURRENT_TIMESTAMP
WHERE id = 'default';

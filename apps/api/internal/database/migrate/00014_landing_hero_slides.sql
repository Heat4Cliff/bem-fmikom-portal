-- +goose Up
ALTER TABLE landing_settings
    ADD COLUMN hero_slides_json JSON NULL AFTER hero_image_url;

UPDATE landing_settings
SET hero_slides_json = JSON_ARRAY(JSON_OBJECT('image_url', hero_image_url))
WHERE hero_image_url IS NOT NULL AND TRIM(hero_image_url) <> '';

UPDATE landing_settings
SET hero_slides_json = JSON_ARRAY()
WHERE hero_slides_json IS NULL;

ALTER TABLE landing_settings
    MODIFY COLUMN hero_slides_json JSON NOT NULL;

-- +goose Down
ALTER TABLE landing_settings
    DROP COLUMN hero_slides_json,
    ALGORITHM=COPY;

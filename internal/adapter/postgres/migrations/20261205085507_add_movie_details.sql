-- +goose Up
ALTER TABLE movies
    ADD COLUMN genre            TEXT,
    ADD COLUMN duration_minutes INTEGER,
    ADD COLUMN wikidata_id      TEXT,
    ADD COLUMN poster_image_url TEXT,
    ADD COLUMN ratings          NUMERIC(3, 1);

-- +goose Down
ALTER TABLE movies
    DROP COLUMN genre,
    DROP COLUMN duration_minutes,
    DROP COLUMN wikidata_id,
    DROP COLUMN poster_image_url,
    DROP COLUMN ratings;

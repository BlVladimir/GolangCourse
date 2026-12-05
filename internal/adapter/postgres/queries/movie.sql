-- name: UpsertMovie :exec
INSERT INTO movies (
    id, title, year, director,
    genre, duration_minutes, wikidata_id, poster_image_url, ratings
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (id) DO UPDATE
SET title            = EXCLUDED.title,
    year             = EXCLUDED.year,
    director         = EXCLUDED.director,
    genre            = EXCLUDED.genre,
    duration_minutes = EXCLUDED.duration_minutes,
    wikidata_id      = EXCLUDED.wikidata_id,
    poster_image_url = EXCLUDED.poster_image_url,
    ratings          = EXCLUDED.ratings;

-- name: GetMovie :one
SELECT id, title, year, director,
       genre, duration_minutes, wikidata_id, poster_image_url, ratings
FROM movies
WHERE id = $1;

-- name: GetMoviesByIDs :many
SELECT id, title, year, director,
       genre, duration_minutes, wikidata_id, poster_image_url, ratings
FROM movies
WHERE id = ANY(sqlc.arg(ids)::bigint[])
ORDER BY id;

-- name: GetLastMovie :one
SELECT id, title, year, director,
       genre, duration_minutes, wikidata_id, poster_image_url, ratings
FROM movies
ORDER BY id DESC
LIMIT 1;

-- name: ExistIDs :many
SELECT id FROM movies;

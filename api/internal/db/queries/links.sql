-- name: InsertLink :one
INSERT INTO links (user_id, slug, destination, title)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetLinkBySlug :one
SELECT * FROM links
WHERE slug = $1;

-- name: GetLinkByID :one
SELECT * FROM links
WHERE id = $1;

-- name: InsertLink :one
INSERT INTO links (user_id, slug, destination, title)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetLinkBySlug :one
-- The redirect handler lowercases the path segment, so a link saved before
-- slugs became lowercase-only still has to resolve.
SELECT * FROM links
WHERE lower(slug) = sqlc.arg(slug)
ORDER BY (slug = sqlc.arg(slug)) DESC
LIMIT 1;

-- name: GetLinkByID :one
SELECT * FROM links
WHERE id = $1;

-- name: ListLinksByUser :many
SELECT * FROM links
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(after_created)::timestamptz IS NULL
       OR (created_at, id) < (sqlc.narg(after_created)::timestamptz, sqlc.narg(after_id)::bigint))
  AND (sqlc.narg(q)::text IS NULL
       OR slug ILIKE '%' || sqlc.narg(q)::text || '%'
       OR destination ILIKE '%' || sqlc.narg(q)::text || '%')
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(row_limit);

-- name: UpdateLink :one
UPDATE links
SET destination = COALESCE(sqlc.narg(destination), destination),
    title       = COALESCE(sqlc.narg(title), title),
    disabled_at = CASE
                    WHEN sqlc.narg(disabled)::boolean IS NULL THEN disabled_at
                    WHEN sqlc.narg(disabled)::boolean THEN now()
                    ELSE NULL
                  END,
    updated_at  = now()
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: DisableLinkBySlug :one
UPDATE links
SET disabled_at = now(),
    updated_at  = now()
WHERE slug = sqlc.arg(slug)
RETURNING *;

-- name: DeleteLink :execrows
DELETE FROM links
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id);

-- name: ListBlockedDomains :many
SELECT domain FROM blocked_domains
ORDER BY domain;

-- name: ListBlockedDomainsDetailed :many
SELECT domain,
       coalesce(reason, '')::text AS reason,
       created_at
FROM blocked_domains
ORDER BY domain
LIMIT sqlc.arg(row_limit);

-- name: CreateBlockedDomain :one
INSERT INTO blocked_domains (domain, reason)
VALUES (sqlc.arg(domain), sqlc.narg(reason))
RETURNING *;

-- name: GetLinkIDBySlug :one
SELECT id FROM links
WHERE slug = sqlc.arg(slug)
  AND disabled_at IS NULL;

-- name: CreateLinkReport :one
INSERT INTO link_reports (link_id, reporter_email, reason)
VALUES (sqlc.arg(link_id), sqlc.narg(reporter_email), sqlc.arg(reason))
RETURNING *;

-- name: ListOpenReports :many
SELECT r.id, r.link_id, r.reporter_email, r.reason, r.created_at, l.slug
FROM link_reports r
JOIN links l ON l.id = r.link_id
WHERE r.resolved_at IS NULL
ORDER BY r.created_at DESC
LIMIT sqlc.arg(row_limit);

-- name: ReconcileClickCount :one
UPDATE links
SET click_count = (SELECT count(*) FROM clicks WHERE clicks.link_id = links.id),
    updated_at  = now()
WHERE slug = sqlc.arg(slug)
RETURNING click_count;

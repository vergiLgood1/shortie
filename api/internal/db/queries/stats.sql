-- name: ClickTotals :one
SELECT
    count(*) FILTER (WHERE is_bot = false)::bigint AS total,
    count(*) FILTER (WHERE is_bot = true)::bigint  AS bots
FROM clicks
WHERE link_id = sqlc.arg(link_id)
  AND clicked_at >= sqlc.arg(from_at)
  AND clicked_at < sqlc.arg(to_at);

-- name: ClicksPerDay :many
SELECT to_char(date_trunc('day', clicked_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD')::text AS day,
       count(*)::bigint AS clicks
FROM clicks
WHERE link_id = sqlc.arg(link_id)
  AND is_bot = false
  AND clicked_at >= sqlc.arg(from_at)
  AND clicked_at < sqlc.arg(to_at)
GROUP BY 1
ORDER BY 1;

-- name: TopReferrers :many
SELECT coalesce(referrer_host, 'direct')::text AS name,
       count(*)::bigint AS clicks
FROM clicks
WHERE link_id = sqlc.arg(link_id)
  AND is_bot = false
  AND clicked_at >= sqlc.arg(from_at)
  AND clicked_at < sqlc.arg(to_at)
GROUP BY 1
ORDER BY clicks DESC, name ASC
LIMIT 5;

-- name: TopCountries :many
SELECT coalesce(country, 'unknown')::text AS name,
       count(*)::bigint AS clicks
FROM clicks
WHERE link_id = sqlc.arg(link_id)
  AND is_bot = false
  AND clicked_at >= sqlc.arg(from_at)
  AND clicked_at < sqlc.arg(to_at)
GROUP BY 1
ORDER BY clicks DESC, name ASC
LIMIT 5;

-- name: TopDevices :many
SELECT coalesce(device_class, 'unknown')::text AS name,
       count(*)::bigint AS clicks
FROM clicks
WHERE link_id = sqlc.arg(link_id)
  AND is_bot = false
  AND clicked_at >= sqlc.arg(from_at)
  AND clicked_at < sqlc.arg(to_at)
GROUP BY 1
ORDER BY clicks DESC, name ASC
LIMIT 5;

-- name: OverviewTotals :one
SELECT
    (SELECT count(*) FROM links l WHERE l.user_id = sqlc.arg(owner_id))::bigint AS links_total,
    (SELECT count(*) FROM links l WHERE l.user_id = sqlc.arg(owner_id) AND l.disabled_at IS NULL)::bigint AS links_active,
    (SELECT count(*) FROM clicks c JOIN links l ON l.id = c.link_id
     WHERE l.user_id = sqlc.arg(owner_id) AND c.is_bot = false)::bigint AS clicks_all_time;

-- name: OverviewRange :one
SELECT count(*) FILTER (WHERE c.is_bot = false)::bigint AS clicks,
       count(*) FILTER (WHERE c.is_bot = true)::bigint  AS bots
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND c.clicked_at >= sqlc.arg(from_at)
  AND c.clicked_at < sqlc.arg(to_at);

-- name: OverviewClicksPerDay :many
SELECT to_char(date_trunc('day', c.clicked_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD')::text AS day,
       count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at)
  AND c.clicked_at < sqlc.arg(to_at)
GROUP BY 1
ORDER BY 1;

-- name: OverviewClicksPerDayDevice :many
SELECT to_char(date_trunc('day', c.clicked_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD')::text AS day,
       coalesce(c.device_class, 'unknown')::text AS device,
       count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at)
  AND c.clicked_at < sqlc.arg(to_at)
GROUP BY 1, 2
ORDER BY 1, 2;

-- name: OverviewDeviceSplit :many
SELECT coalesce(c.device_class, 'unknown')::text AS name,
       count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at)
  AND c.clicked_at < sqlc.arg(to_at)
GROUP BY 1
ORDER BY clicks DESC, name ASC;

-- name: OverviewTopLinks :many
SELECT l.id, l.slug, coalesce(l.title, '')::text AS title, count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at)
  AND c.clicked_at < sqlc.arg(to_at)
GROUP BY l.id, l.slug, l.title
ORDER BY clicks DESC, l.slug ASC
LIMIT 5;

-- name: LinkHealthClicks :many
SELECT l.id, l.slug, coalesce(l.title, '')::text AS title, l.destination, l.created_at,
       count(c.id) FILTER (
           WHERE c.is_bot = false
             AND c.clicked_at >= sqlc.arg(from_at)
             AND c.clicked_at < sqlc.arg(to_at)
       )::bigint AS clicks,
       -- sqlc cannot type an aggregate over timestamptz, so the last human
       -- click crosses the boundary as RFC3339 text and Go parses it.
       coalesce(
           to_char(max(c.clicked_at) FILTER (WHERE c.is_bot = false) AT TIME ZONE 'UTC',
                   'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),
           ''
       )::text AS last_clicked_at
FROM links l
LEFT JOIN clicks c ON c.link_id = l.id
WHERE l.user_id = sqlc.arg(owner_id)
  AND l.disabled_at IS NULL
GROUP BY l.id
ORDER BY l.slug;

-- name: LinkHealthOpenReports :many
SELECT r.link_id, count(*)::bigint AS reports
FROM link_reports r
JOIN links l ON l.id = r.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND r.resolved_at IS NULL
GROUP BY r.link_id;

-- name: LinkHealthDuplicateDestinations :many
SELECT destination, array_agg(slug ORDER BY slug)::text[] AS slugs
FROM links
WHERE user_id = sqlc.arg(owner_id)
  AND disabled_at IS NULL
GROUP BY destination
HAVING count(*) > 1;

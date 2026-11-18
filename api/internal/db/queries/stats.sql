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

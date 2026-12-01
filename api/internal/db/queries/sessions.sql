-- name: CreateSession :one
INSERT INTO sessions (user_id, token_hash, expires_at, ip_hash)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSessionByTokenHash :one
SELECT * FROM sessions
WHERE token_hash = $1;

-- name: DeleteSessionByTokenHash :exec
DELETE FROM sessions
WHERE token_hash = $1;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE expires_at < now();

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = sqlc.arg(seen_at)
WHERE id = sqlc.arg(id);

-- name: DeleteOtherSessionsForUser :exec
DELETE FROM sessions
WHERE user_id = sqlc.arg(user_id) AND token_hash <> sqlc.arg(keep_hash);

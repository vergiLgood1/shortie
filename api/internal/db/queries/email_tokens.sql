-- name: CreateEmailToken :one
INSERT INTO email_tokens (user_id, kind, token_hash, expires_at)
VALUES (sqlc.arg(user_id), sqlc.arg(kind), sqlc.arg(token_hash), sqlc.arg(expires_at))
RETURNING *;

-- name: GetEmailTokenByHash :one
SELECT * FROM email_tokens
WHERE token_hash = sqlc.arg(token_hash);

-- name: MarkEmailTokenUsed :execrows
UPDATE email_tokens
SET used_at = sqlc.arg(used_at)
WHERE id = sqlc.arg(id) AND used_at IS NULL;

-- name: MarkEmailVerified :exec
UPDATE users
SET email_verified_at = coalesce(email_verified_at, sqlc.arg(verified_at))
WHERE id = sqlc.arg(id);

-- name: UpdatePasswordHash :exec
UPDATE users
SET password_hash = sqlc.arg(password_hash)
WHERE id = sqlc.arg(id);

-- name: DeleteSessionsForUser :exec
DELETE FROM sessions
WHERE user_id = sqlc.arg(user_id);

-- name: DeleteExpiredEmailTokens :execrows
DELETE FROM email_tokens
WHERE expires_at < now() OR used_at IS NOT NULL;

-- name: DeleteOtherUnusedEmailTokens :exec
DELETE FROM email_tokens
WHERE user_id = sqlc.arg(user_id)
  AND kind = sqlc.arg(kind)
  AND used_at IS NULL
  AND id <> sqlc.arg(keep_id);

-- name: DeleteUnusedEmailTokensForUser :exec
DELETE FROM email_tokens
WHERE user_id = sqlc.arg(user_id)
  AND kind = sqlc.arg(kind)
  AND used_at IS NULL;

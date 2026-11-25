package janitor_test

import (
	"context"
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/janitor"
)

func TestSweepRemovesOnlyDeadRows(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)

	var userID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ('sweep@shortie.test', 'x') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}

	exec(`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1, '\x01', now() - interval '1 hour')`, userID)
	exec(`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1, '\x02', now() + interval '1 hour')`, userID)
	exec(`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at) VALUES ($1, 'verify', '\x03', now() - interval '1 hour')`, userID)
	exec(`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at) VALUES ($1, 'verify', '\x04', now() + interval '1 hour')`, userID)
	exec(`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at, used_at) VALUES ($1, 'reset', '\x05', now() + interval '1 hour', now())`, userID)

	got, err := janitor.Sweep(ctx, q)
	if err != nil {
		t.Fatalf("Sweep() error = %v", err)
	}
	if got.Sessions != 1 || got.Tokens != 2 {
		t.Fatalf("Sweep() = %+v, want Sessions 1 Tokens 2", got)
	}

	var sessions, tokens int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions`).Scan(&sessions); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM email_tokens`).Scan(&tokens); err != nil {
		t.Fatalf("count tokens: %v", err)
	}
	if sessions != 1 || tokens != 1 {
		t.Fatalf("rows left = %d sessions, %d tokens, want 1 and 1", sessions, tokens)
	}

	// A second sweep on clean data must report zero and touch nothing.
	again, err := janitor.Sweep(ctx, q)
	if err != nil {
		t.Fatalf("second Sweep() error = %v", err)
	}
	if again.Sessions != 0 || again.Tokens != 0 {
		t.Fatalf("second Sweep() = %+v, want zeros", again)
	}
}

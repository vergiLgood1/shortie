// Package dbtest gives integration tests a migrated, empty database that no
// other package's tests touch at the same time.
package dbtest

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/diyoanggara/shortie/api/internal/db"
	"github.com/diyoanggara/shortie/api/internal/db/sqlcgen"
)

const lockID int64 = 728_181_001

var tables = "users, sessions, email_tokens, links, clicks, blocked_domains, link_reports"

// Setup skips when TEST_DATABASE_URL is unset. It holds a session advisory
// lock so packages running in parallel take turns instead of truncating each
// other's rows.
func Setup(t *testing.T) (*pgxpool.Pool, *sqlcgen.Queries) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		pool.Close()
		t.Fatalf("acquire lock connection: %v", err)
	}

	deadline := time.Now().Add(30 * time.Second)
	for {
		var locked bool
		if err := conn.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", lockID).Scan(&locked); err != nil {
			conn.Release()
			pool.Close()
			t.Fatalf("advisory lock: %v", err)
		}
		if locked {
			break
		}
		if time.Now().After(deadline) {
			conn.Release()
			pool.Close()
			t.Fatal("timed out waiting for the test database lock")
		}
		time.Sleep(25 * time.Millisecond)
	}

	t.Cleanup(func() {
		_, _ = conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", lockID)
		conn.Release()
		pool.Close()
	})

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE "+tables+" RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate test database: %v", err)
	}

	return pool, db.New(pool)
}

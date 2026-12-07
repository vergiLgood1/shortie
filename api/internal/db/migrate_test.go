package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/db"
)

// TestMigrateAppliesAndRepeats proves the migration connection can reach the
// schema table and that a second boot is a no-op instead of an error.
func TestMigrateAppliesAndRepeats(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := context.Background()
	for run := 1; run <= 2; run++ {
		if err := db.Migrate(ctx, url); err != nil {
			t.Fatalf("Migrate() run %d error = %v", run, err)
		}
	}

	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer pool.Close()

	var exists bool
	err = pool.QueryRow(ctx,
		`SELECT to_regclass('public.links') IS NOT NULL`).Scan(&exists)
	if err != nil {
		t.Fatalf("check schema: %v", err)
	}
	if !exists {
		t.Fatal("links table missing after migrate")
	}
}

package db_test

import (
	"context"
	"os"
	"testing"

	"github.com/diyoanggara/shortie/api/internal/db"
	"github.com/diyoanggara/shortie/api/internal/db/sqlcgen"
)

func TestMigrateAndInsertLink(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE users, links, clicks, sessions, email_tokens, link_reports RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate error = %v", err)
	}

	q := db.New(pool)
	user, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        "owner@shortie.test",
		PasswordHash: "$argon2id$fake",
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      user.ID,
		Slug:        "promo",
		Destination: "https://example.test/promo",
	})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	got, err := q.GetLinkBySlug(ctx, "promo")
	if err != nil {
		t.Fatalf("GetLinkBySlug() error = %v", err)
	}
	if got.ID != link.ID || got.UserID != user.ID {
		t.Fatalf("got id=%d user=%d, want id=%d user=%d", got.ID, got.UserID, link.ID, user.ID)
	}
	if got.Destination != "https://example.test/promo" {
		t.Fatalf("destination = %q, want %q", got.Destination, "https://example.test/promo")
	}
}

package db_test

import (
	"context"
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

func TestMigrateAndInsertLink(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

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

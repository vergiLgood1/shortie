package auth_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/diyoanggara/shortie/api/internal/auth"
	"github.com/diyoanggara/shortie/api/internal/db"
)

func TestLogoutInvalidatesSession(t *testing.T) {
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
	if _, err := pool.Exec(ctx, "TRUNCATE users, sessions RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate error = %v", err)
	}

	svc := auth.NewService(db.New(pool), time.Now)
	user, token, err := svc.Signup(ctx, "logout@shortie.test", "rahasia123")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if user.ID == 0 || token == "" {
		t.Fatal("Signup() returned empty user or token")
	}

	got, err := svc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	if got.Email != "logout@shortie.test" {
		t.Fatalf("email = %q, want logout@shortie.test", got.Email)
	}

	if err := svc.Logout(ctx, token); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if _, err := svc.UserFromToken(ctx, token); err == nil {
		t.Fatal("UserFromToken() after logout = success, want invalid session")
	}
}

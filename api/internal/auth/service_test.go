package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
)

func TestLogoutInvalidatesSession(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	svc := auth.NewService(q, time.Now)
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

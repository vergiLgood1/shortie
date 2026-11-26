package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
)

func TestLogoutInvalidatesSession(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "logout@shortie.test", "rahasia12345")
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

func TestSessionExpiresAfterSevenDaysIdle(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)
	c := &clock{at: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	svc := auth.NewService(q, c.Now)

	_, token, err := svc.Signup(ctx, "idle@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	// The database stamped last_seen_at with the wall clock; align it with the
	// fake clock so the idle window is deterministic.
	if _, err := pool.Exec(ctx, `UPDATE sessions SET last_seen_at = $1`, c.at); err != nil {
		t.Fatalf("align last_seen_at: %v", err)
	}

	c.at = c.at.Add(6 * 24 * time.Hour)
	if _, err := svc.UserFromToken(ctx, token); err != nil {
		t.Fatalf("UserFromToken() after 6 idle days = %v, want success", err)
	}

	// The request above touched the session, so another 6 idle days still pass.
	c.at = c.at.Add(6 * 24 * time.Hour)
	if _, err := svc.UserFromToken(ctx, token); err != nil {
		t.Fatalf("UserFromToken() after a touch = %v, want success", err)
	}

	c.at = c.at.Add(8 * 24 * time.Hour)
	if _, err := svc.UserFromToken(ctx, token); !errors.Is(err, auth.ErrInvalidSession) {
		t.Fatalf("UserFromToken() after 8 idle days = %v, want ErrInvalidSession", err)
	}
}

func TestLoginLocksAccountAfterRepeatedFailures(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	c := &clock{at: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	svc := auth.NewService(q, c.Now)

	const email = "lockout@shortie.test"
	if _, _, err := svc.Signup(ctx, email, "rahasia12345"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	for i := 0; i < 10; i++ {
		if _, _, err := svc.Login(ctx, email, "wrong-password", nil); !errors.Is(err, auth.ErrInvalidCredentials) {
			t.Fatalf("attempt %d error = %v, want ErrInvalidCredentials", i, err)
		}
	}

	if _, _, err := svc.Login(ctx, email, "rahasia12345", nil); !errors.Is(err, auth.ErrTooManyAttempts) {
		t.Fatalf("Login() after 10 failures = %v, want ErrTooManyAttempts", err)
	}

	c.at = c.at.Add(16 * time.Minute)
	if _, _, err := svc.Login(ctx, email, "rahasia12345", nil); err != nil {
		t.Fatalf("Login() after the lock window = %v, want success", err)
	}
}

package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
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

func TestChangePasswordRejectsWrongCurrent(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "wrong-current@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, token, "not-the-password", "rahasia123456"); !errors.Is(err, auth.ErrInvalidPassword) {
		t.Fatalf("ChangePassword() error = %v, want ErrInvalidPassword", err)
	}
}

func TestChangePasswordRejectsShortOrRepeatedPassword(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "policy@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, token, "rahasia12345", "short"); !errors.Is(err, auth.ErrInvalidInput) {
		t.Fatalf("short password error = %v, want ErrInvalidInput", err)
	}
	if err := svc.ChangePassword(ctx, user.ID, token, "rahasia12345", "rahasia12345"); !errors.Is(err, auth.ErrInvalidInput) {
		t.Fatalf("repeated password error = %v, want ErrInvalidInput", err)
	}
}

func TestChangePasswordKeepsThisSessionAndDropsOthers(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, current, err := svc.Signup(ctx, "keep@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	_, other, err := svc.Login(ctx, "keep@shortie.test", "rahasia12345", nil)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, current, "rahasia12345", "rahasia123456"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	if _, err := svc.UserFromToken(ctx, current); err != nil {
		t.Fatalf("current session after change = %v, want valid", err)
	}
	if _, err := svc.UserFromToken(ctx, other); err == nil {
		t.Fatal("other session survived the password change")
	}
	if _, _, err := svc.Login(ctx, "keep@shortie.test", "rahasia123456", nil); err != nil {
		t.Fatalf("Login() with the new password = %v", err)
	}
	if _, _, err := svc.Login(ctx, "keep@shortie.test", "rahasia12345", nil); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("Login() with the old password = %v, want ErrInvalidCredentials", err)
	}
}

func TestChangePasswordDropsUnusedResetTokens(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "reset-token@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if _, err := q.CreateEmailToken(ctx, sqlcgen.CreateEmailTokenParams{
		UserID:    user.ID,
		Kind:      "reset",
		TokenHash: make([]byte, 32),
		ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("CreateEmailToken() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, token, "rahasia12345", "rahasia123456"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}

	var remaining int
	if err := pool.QueryRow(ctx,
		"SELECT count(*) FROM email_tokens WHERE user_id = $1 AND kind = 'reset' AND used_at IS NULL",
		user.ID,
	).Scan(&remaining); err != nil {
		t.Fatalf("count reset tokens: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("unused reset tokens after change = %d, want 0", remaining)
	}
}

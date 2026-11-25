package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/config"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/mailer"
)

var tokenPattern = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

type clock struct{ at time.Time }

func (c *clock) Now() time.Time { return c.at }

func tokenFrom(t *testing.T, m mailer.Message) string {
	t.Helper()
	match := tokenPattern.FindStringSubmatch(m.HTML)
	if len(match) != 2 {
		t.Fatalf("email body has no token link: %q", m.HTML)
	}
	return match[1]
}

func newFlows(t *testing.T) (*auth.EmailFlows, *mailer.Fake, *clock, *pgxpool.Pool, *sqlcgen.Queries) {
	t.Helper()
	pool, q := dbtest.Setup(t)
	fake := &mailer.Fake{}
	c := &clock{at: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	return auth.NewEmailFlows(q, fake, "https://shorte.id", c.Now), fake, c, pool, q
}

func TestVerifyTokenSingleUse(t *testing.T) {
	ctx := context.Background()
	flows, fake, c, pool, q := newFlows(t)

	svc := auth.NewService(q, c.Now)
	user, _, err := svc.Signup(ctx, "verify@shortie.test", "rahasia123")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := flows.SendVerification(ctx, user.ID); err != nil {
		t.Fatalf("SendVerification() error = %v", err)
	}
	token := tokenFrom(t, fake.LastMessage())

	if err := flows.Verify(ctx, token); err != nil {
		t.Fatalf("Verify() error = %v", err)
	}

	var verifiedAt *time.Time
	if err := pool.QueryRow(ctx, "SELECT email_verified_at FROM users WHERE id = $1", user.ID).Scan(&verifiedAt); err != nil {
		t.Fatalf("read email_verified_at error = %v", err)
	}
	if verifiedAt == nil {
		t.Fatal("email_verified_at is still empty after Verify()")
	}

	if err := flows.Verify(ctx, token); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("second Verify() error = %v, want ErrInvalidToken", err)
	}
}

func TestResetTokenExpiresAfterOneHour(t *testing.T) {
	ctx := context.Background()
	flows, fake, c, _, q := newFlows(t)

	svc := auth.NewService(q, c.Now)
	if _, _, err := svc.Signup(ctx, "expire@shortie.test", "rahasia123"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := flows.SendReset(ctx, "expire@shortie.test"); err != nil {
		t.Fatalf("SendReset() error = %v", err)
	}
	token := tokenFrom(t, fake.LastMessage())

	c.at = c.at.Add(61 * time.Minute)

	if err := flows.ResetPassword(ctx, token, "passwordbaru"); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("ResetPassword() after expiry = %v, want ErrInvalidToken", err)
	}

	c.at = c.at.Add(-2 * time.Minute)
	if err := flows.ResetPassword(ctx, token, "passwordbaru"); err != nil {
		t.Fatalf("ResetPassword() within one hour = %v", err)
	}
	if _, _, err := svc.Login(ctx, "expire@shortie.test", "passwordbaru", nil); err != nil {
		t.Fatalf("Login() with the new password = %v", err)
	}
}

func TestSendResetForUnknownEmailIsSilent(t *testing.T) {
	flows, fake, _, _, _ := newFlows(t)

	if err := flows.SendReset(context.Background(), "nobody@shortie.test"); err != nil {
		t.Fatalf("SendReset() for unknown email = %v, want nil", err)
	}
	if fake.Messages() != 0 {
		t.Fatalf("emails sent = %d, want 0", fake.Messages())
	}
}

func TestResetRequestAnswers202ForKnownAndUnknownEmail(t *testing.T) {
	ctx := context.Background()
	flows, fake, c, _, q := newFlows(t)

	svc := auth.NewService(q, c.Now)
	if _, _, err := svc.Signup(ctx, "known@shortie.test", "rahasia123"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	h := auth.NewHandler(svc, config.Config{BaseURL: "https://shorte.id"}, auth.WithEmailFlows(flows))
	for _, email := range []string{"known@shortie.test", "unknown@shortie.test"} {
		body, _ := json.Marshal(map[string]string{"email": email})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/password/reset", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusAccepted {
			t.Fatalf("%s status = %d, want 202: %s", email, rec.Code, rec.Body)
		}
	}
	if fake.Messages() != 1 {
		t.Fatalf("emails sent = %d, want 1 (only the known address)", fake.Messages())
	}
}

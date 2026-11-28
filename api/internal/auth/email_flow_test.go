package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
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
	user, _, err := svc.Signup(ctx, "verify@shortie.test", "rahasia12345")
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
	if _, _, err := svc.Signup(ctx, "expire@shortie.test", "rahasia12345"); err != nil {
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
	if _, _, err := svc.Signup(ctx, "known@shortie.test", "rahasia12345"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	h := auth.NewHandler(svc, config.Config{BaseURL: "https://shorte.id"}, auth.WithEmailFlows(flows))
	for _, email := range []string{"known@shortie.test", "unknown@shortie.test"} {
		body, _ := json.Marshal(map[string]string{"email": email})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/password/reset", bytes.NewReader(body))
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

func TestNewResetTokenInvalidatesOlderOne(t *testing.T) {
	ctx := context.Background()
	flows, fake, c, _, q := newFlows(t)
	svc := auth.NewService(q, c.Now)

	if _, _, err := svc.Signup(ctx, "rotate@shortie.test", "rahasia12345"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := flows.SendReset(ctx, "rotate@shortie.test"); err != nil {
		t.Fatalf("first SendReset() error = %v", err)
	}
	first := tokenFrom(t, fake.LastMessage())

	if err := flows.SendReset(ctx, "rotate@shortie.test"); err != nil {
		t.Fatalf("second SendReset() error = %v", err)
	}
	second := tokenFrom(t, fake.LastMessage())

	if first == second {
		t.Fatal("both emails carry the same token")
	}
	if err := flows.ResetPassword(ctx, first, "passwordbaru"); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("older token error = %v, want ErrInvalidToken", err)
	}
	if err := flows.ResetPassword(ctx, second, "passwordbaru"); err != nil {
		t.Fatalf("newest token error = %v, want success", err)
	}
}

func TestVerificationEmailIsThrottledPerAddress(t *testing.T) {
	ctx := context.Background()
	flows, _, c, _, q := newFlows(t)
	svc := auth.NewService(q, c.Now)

	user, _, err := svc.Signup(ctx, "throttle@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	for i := 0; i < 5; i++ {
		if err := flows.SendVerification(ctx, user.ID); err != nil {
			t.Fatalf("send %d error = %v, want success", i, err)
		}
	}
	if err := flows.SendVerification(ctx, user.ID); !errors.Is(err, auth.ErrEmailThrottled) {
		t.Fatalf("sixth send error = %v, want ErrEmailThrottled", err)
	}

	c.at = c.at.Add(61 * time.Minute)
	if err := flows.SendVerification(ctx, user.ID); err != nil {
		t.Fatalf("send after the window error = %v, want success", err)
	}
}

func TestResetRequestReturns429WhenAddressThrottled(t *testing.T) {
	ctx := context.Background()
	flows, _, c, _, q := newFlows(t)
	svc := auth.NewService(q, c.Now)

	if _, _, err := svc.Signup(ctx, "resetlimit@shortie.test", "rahasia12345"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	h := auth.NewHandler(svc, config.Config{BaseURL: "https://shorte.id"}, auth.WithEmailFlows(flows))
	post := func(email string) int {
		body, _ := json.Marshal(map[string]string{"email": email})
		req := httptest.NewRequest(http.MethodPost, "/api/auth/password/reset", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := 0; i < 5; i++ {
		if code := post("resetlimit@shortie.test"); code != http.StatusAccepted {
			t.Fatalf("request %d = %d, want 202", i, code)
		}
	}
	if code := post("resetlimit@shortie.test"); code != http.StatusTooManyRequests {
		t.Fatalf("sixth request = %d, want 429", code)
	}
	if code := post("other@shortie.test"); code != http.StatusAccepted {
		t.Fatalf("other address = %d, want 202; the throttle must be per address", code)
	}
}

type failSecondMailer struct {
	fake *mailer.Fake
	n    int
}

func (m *failSecondMailer) Send(ctx context.Context, to, subject, html string) error {
	m.n++
	if m.n == 2 {
		return errors.New("mail provider is down")
	}
	return m.fake.Send(ctx, to, subject, html)
}

func TestFailedResendKeepsPreviousLinkAlive(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)
	c := &clock{at: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	fake := &mailer.Fake{}
	flows := auth.NewEmailFlows(q, &failSecondMailer{fake: fake}, "https://shorte.id", c.Now)
	svc := auth.NewService(q, c.Now)

	if _, _, err := svc.Signup(ctx, "outage@shortie.test", "rahasia12345"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if err := flows.SendReset(ctx, "outage@shortie.test"); err != nil {
		t.Fatalf("first SendReset() error = %v", err)
	}
	first := tokenFrom(t, fake.LastMessage())

	if err := flows.SendReset(ctx, "outage@shortie.test"); err == nil {
		t.Fatal("second SendReset() = nil, want a provider error")
	}

	if err := flows.ResetPassword(ctx, first, "passwordbaru"); err != nil {
		t.Fatalf("previous token error = %v, want it to stay usable when the resend failed", err)
	}

	var used, unused int
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE used_at IS NOT NULL), count(*) FILTER (WHERE used_at IS NULL) FROM email_tokens WHERE kind = 'reset'`).Scan(&used, &unused); err != nil {
		t.Fatalf("count tokens: %v", err)
	}
	if used != 1 || unused != 1 {
		t.Fatalf("reset tokens = %d used, %d unused, want 1 and 1", used, unused)
	}
}

func TestVerificationLinkTargetsNext(t *testing.T) {
	ctx := context.Background()
	flows, fake, _, _, q := newFlows(t)

	user, _, err := auth.NewService(q, time.Now).Signup(ctx, "next-verify@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if err := flows.SendVerification(ctx, user.ID); err != nil {
		t.Fatalf("SendVerification() error = %v", err)
	}
	if !strings.Contains(fake.LastMessage().HTML, "https://shorte.id/verify-email?token=") {
		t.Fatalf("verification email does not point at the Next page: %q", fake.LastMessage().HTML)
	}
}

func TestResetLinkTargetsNext(t *testing.T) {
	ctx := context.Background()
	flows, fake, c, _, q := newFlows(t)

	if _, _, err := auth.NewService(q, c.Now).Signup(ctx, "next-reset@shortie.test", "rahasia12345"); err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if err := flows.SendReset(ctx, "next-reset@shortie.test"); err != nil {
		t.Fatalf("SendReset() error = %v", err)
	}
	if !strings.Contains(fake.LastMessage().HTML, "https://shorte.id/reset-password?token=") {
		t.Fatalf("reset email does not point at the Next page: %q", fake.LastMessage().HTML)
	}
}

func TestVerifyReturnsJSONWhenAsked(t *testing.T) {
	ctx := context.Background()
	flows, fake, c, _, q := newFlows(t)

	user, _, err := auth.NewService(q, c.Now).Signup(ctx, "json-verify@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if err := flows.SendVerification(ctx, user.ID); err != nil {
		t.Fatalf("SendVerification() error = %v", err)
	}
	token := tokenFrom(t, fake.LastMessage())

	h := auth.NewHandler(auth.NewService(q, c.Now), config.Config{BaseURL: "https://shorte.id"}, auth.WithEmailFlows(flows))
	req := httptest.NewRequest(http.MethodGet, "/api/auth/verify?token="+token, nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content type = %q, want JSON", ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "verified" {
		t.Fatalf("status field = %q, want verified", body["status"])
	}
}

func TestVerifyReturnsJSONOnBadToken(t *testing.T) {
	flows, _, c, _, q := newFlows(t)

	h := auth.NewHandler(auth.NewService(q, c.Now), config.Config{BaseURL: "https://shorte.id"}, auth.WithEmailFlows(flows))
	req := httptest.NewRequest(http.MethodGet, "/api/auth/verify?token=nonsense", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != "invalid_token" {
		t.Fatalf("code = %q, want invalid_token", body.Error.Code)
	}
}

func TestResetConfirmRedirects(t *testing.T) {
	flows, _, c, _, q := newFlows(t)

	h := auth.NewHandler(auth.NewService(q, c.Now), config.Config{BaseURL: "https://shorte.id"}, auth.WithEmailFlows(flows))
	req := httptest.NewRequest(http.MethodGet, "/api/auth/password/reset/confirm?token=abc", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther && rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want a redirect", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "https://shorte.id/reset-password?token=abc" {
		t.Fatalf("Location = %q, want the Next reset page", got)
	}
}

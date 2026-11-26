package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/abuse"
	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/config"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/links"
	"github.com/vergiLgood1/shortie/api/internal/mailer"
	"github.com/vergiLgood1/shortie/api/internal/server"
)

func newRouter(t *testing.T, mutators ...func(*server.Deps)) (http.Handler, *mailer.Fake, context.Context) {
	t.Helper()
	pool, q := dbtest.Setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	cfg := config.Config{BaseURL: "http://localhost:8080", IPSalt: "test-salt"}
	cache := links.NewCache(64, time.Minute)
	recorder := analytics.NewRecorder(64)
	go recorder.Run(ctx, pool, slog.New(slog.NewTextHandler(testWriter{t}, nil)))
	t.Cleanup(func() { time.Sleep(120 * time.Millisecond) })

	fake := &mailer.Fake{}
	authSvc := auth.NewService(q, time.Now)

	deps := server.Deps{
		Version:     "test",
		Config:      cfg,
		Logger:      slog.New(slog.NewTextHandler(testWriter{t}, nil)),
		Auth:        authSvc,
		Links:       links.NewService(q, cache, abuse.NewBlocklist(q, time.Minute)),
		Stats:       analytics.NewStatsService(q),
		Recorder:    recorder,
		EmailFlows:  auth.NewEmailFlows(q, fake, cfg.BaseURL, time.Now),
		Abuse:       abuse.NewService(q),
		Cache:       cache,
		RedirectURL: links.NewDBStore(q),
	}
	for _, mutate := range mutators {
		mutate(&deps)
	}
	return server.NewRouter(deps), fake, ctx
}

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimSpace(string(p)))
	return len(p), nil
}

func do(t *testing.T, h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestFullFlowSignupCreateRedirectStats(t *testing.T) {
	h, fake, _ := newRouter(t)

	health := do(t, h, httptest.NewRequest(http.MethodGet, "/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("/health = %d, want 200", health.Code)
	}

	body, _ := json.Marshal(map[string]string{"email": "flow@shortie.test", "password": "rahasia12345"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	signup := do(t, h, req)
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup = %d, want 201: %s", signup.Code, signup.Body)
	}
	if fake.Messages() != 1 {
		t.Fatalf("verification emails = %d, want 1", fake.Messages())
	}

	var cookie *http.Cookie
	for _, c := range signup.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("signup response has no session cookie")
	}

	// A new account must confirm its address before it can publish links.
	token := tokenFromMessage(t, fake.LastMessage().HTML)
	verify := do(t, h, httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?token="+token, nil))
	if verify.Code != http.StatusOK {
		t.Fatalf("verify = %d, want 200: %s", verify.Code, verify.Body)
	}

	create, _ := json.Marshal(map[string]string{"destination": "https://example.test/launch", "slug": "launch"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/links", bytes.NewReader(create))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	created := do(t, h, req)
	if created.Code != http.StatusCreated {
		t.Fatalf("create link = %d, want 201: %s", created.Code, created.Body)
	}

	redirectRec := do(t, h, httptest.NewRequest(http.MethodGet, "/launch", nil))
	if redirectRec.Code != http.StatusFound {
		t.Fatalf("redirect = %d, want 302", redirectRec.Code)
	}
	if got := redirectRec.Header().Get("Location"); got != "https://example.test/launch" {
		t.Fatalf("Location = %q, want the destination", got)
	}
	if got := redirectRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}

	var payload struct {
		Link struct {
			ID int64 `json:"id"`
		} `json:"link"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	linkID := payload.Link.ID

	statsPath := "/api/v1/links/" + strconv.FormatInt(linkID, 10) + "/stats?range=7d"
	req = httptest.NewRequest(http.MethodGet, statsPath, nil)
	req.AddCookie(cookie)
	stats := do(t, h, req)
	if stats.Code != http.StatusOK {
		t.Fatalf("stats = %d, want 200: %s", stats.Code, stats.Body)
	}
	if !strings.Contains(stats.Body.String(), `"total"`) {
		t.Fatalf("stats body = %s, want a total field", stats.Body)
	}

	animated := do(t, h, httptest.NewRequest(http.MethodGet, "/missing-slug", nil))
	if animated.Code != http.StatusNotFound {
		t.Fatalf("unknown slug = %d, want 404", animated.Code)
	}
}

func TestMeRequiresSessionAndReturnsVerificationFlag(t *testing.T) {
	h, _, _ := newRouter(t)

	anon := do(t, h, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous /me = %d, want 401", anon.Code)
	}

	cookie := signupCookie(t, h, "me@shortie.test")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.AddCookie(cookie)
	rec := do(t, h, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/me = %d, want 200: %s", rec.Code, rec.Body)
	}

	var body struct {
		User map[string]any `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode /me: %v", err)
	}
	if body.User["email"] != "me@shortie.test" {
		t.Fatalf("email = %v, want me@shortie.test", body.User["email"])
	}
	if body.User["email_verified"] != false {
		t.Fatalf("email_verified = %v, want false before verification", body.User["email_verified"])
	}
	for _, leaked := range []string{"password_hash", "token_hash", "ip_hash"} {
		if _, ok := body.User[leaked]; ok {
			t.Fatalf("/me leaked %s", leaked)
		}
	}
}

func signupCookie(t *testing.T, h http.Handler, email string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": "rahasia12345"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := do(t, h, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup %s = %d: %s", email, rec.Code, rec.Body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	t.Fatalf("signup %s set no session cookie", email)
	return nil
}

var emailTokenPattern = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func tokenFromMessage(t *testing.T, html string) string {
	t.Helper()
	m := emailTokenPattern.FindStringSubmatch(html)
	if len(m) != 2 {
		t.Fatalf("email has no token link: %q", html)
	}
	return m[1]
}

func TestResendVerificationIsSessionBoundRateLimitedAndIdempotent(t *testing.T) {
	h, fake, _ := newRouter(t)

	anon := do(t, h, httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify/resend", nil))
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous resend = %d, want 401", anon.Code)
	}

	cookie := signupCookie(t, h, "resend@shortie.test")
	if fake.Messages() != 1 {
		t.Fatalf("signup emails = %d, want 1", fake.Messages())
	}

	post := func() int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify/resend", nil)
		req.AddCookie(cookie)
		return do(t, h, req).Code
	}

	if code := post(); code != http.StatusNoContent {
		t.Fatalf("first resend = %d, want 204", code)
	}
	if fake.Messages() != 2 {
		t.Fatalf("emails after resend = %d, want 2", fake.Messages())
	}

	token := tokenFromMessage(t, fake.LastMessage().HTML)
	verify := do(t, h, httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?token="+token, nil))
	if verify.Code != http.StatusOK {
		t.Fatalf("verify = %d, want 200: %s", verify.Code, verify.Body)
	}

	if code := post(); code != http.StatusNoContent {
		t.Fatalf("resend after verification = %d, want 204", code)
	}
	if fake.Messages() != 2 {
		t.Fatalf("emails after verified resend = %d, want 2, no new mail", fake.Messages())
	}

	// Third request still fits the quota; the fourth must be refused.
	if code := post(); code != http.StatusNoContent {
		t.Fatalf("third resend = %d, want 204", code)
	}
	if code := post(); code != http.StatusTooManyRequests {
		t.Fatalf("fourth resend = %d, want 429", code)
	}
}

func TestRouterWithoutEmailFlowsStillServesSignup(t *testing.T) {
	h, _, _ := newRouter(t, func(d *server.Deps) { d.EmailFlows = nil })

	cookie := signupCookie(t, h, "nomailer@shortie.test")
	if cookie == nil {
		t.Fatal("signup failed without an email flow")
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify/resend", nil)
	req.AddCookie(cookie)
	if code := do(t, h, req).Code; code != http.StatusNotFound {
		t.Fatalf("resend without a mailer = %d, want 404", code)
	}
}

func TestCreateLinkRequiresVerifiedEmail(t *testing.T) {
	h, _, _ := newRouter(t)
	cookie := signupCookie(t, h, "unverified@shortie.test")

	body, _ := json.Marshal(map[string]string{"destination": "https://example.test"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/links", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)

	rec := do(t, h, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("create as unverified = %d, want 403: %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), "email_unverified") {
		t.Fatalf("body = %s, want an email_unverified error", rec.Body)
	}
}

func TestSignupIsRateLimited(t *testing.T) {
	h, _, _ := newRouter(t)

	for i := 0; i < 3; i++ {
		email := "limit" + strconv.Itoa(i) + "@shortie.test"
		if cookie := signupCookie(t, h, email); cookie == nil {
			t.Fatalf("signup %d failed", i)
		}
	}

	body, _ := json.Marshal(map[string]string{"email": "limit4@shortie.test", "password": "rahasia12345"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if code := do(t, h, req).Code; code != http.StatusTooManyRequests {
		t.Fatalf("fourth signup = %d, want 429", code)
	}
}

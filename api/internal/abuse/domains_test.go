package abuse_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/abuse"
	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

func TestBlockedDomainsReturnsReasonAndDate(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	svc := abuse.NewService(q)

	if _, err := pool.Exec(ctx, `INSERT INTO blocked_domains (domain, reason) VALUES
		('b.test', 'phishing'), ('a.test', NULL)`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := svc.BlockedDomains(ctx)
	if err != nil {
		t.Fatalf("BlockedDomains() error = %v", err)
	}
	if len(got) != 2 || got[0].Domain != "a.test" || got[1].Domain != "b.test" {
		t.Fatalf("domains = %+v, want a.test then b.test", got)
	}
	if got[0].Reason != "" {
		t.Errorf("null reason = %q, want empty", got[0].Reason)
	}
	if got[1].Reason != "phishing" {
		t.Errorf("reason = %q, want phishing", got[1].Reason)
	}
	if got[0].CreatedAt.IsZero() {
		t.Error("created_at is zero")
	}
}

func TestBlockedDomainsHandlerRequiresSession(t *testing.T) {
	_, q := dbtest.Setup(t)
	handler := abuse.NewDomainsHandler(abuse.NewService(q))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/blocked-domains", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestBlockedDomainsHandlerCapsTheList(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `INSERT INTO blocked_domains (domain)
		SELECT 'd' || lpad(i::text, 4, '0') || '.test' FROM generate_series(1, 205) AS i`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := abuse.NewService(q).BlockedDomains(ctx)
	if err != nil {
		t.Fatalf("BlockedDomains() error = %v", err)
	}
	if len(got) != 200 {
		t.Fatalf("len = %d, want 200", len(got))
	}
}

func TestDomainsHandlerWritesJSON(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "domains-viewer@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO blocked_domains (domain, reason)
		VALUES ('evil.test', 'malware')`); err != nil {
		t.Fatalf("seed: %v", err)
	}

	handler := httpx.RequireUser(authSvc)(abuse.NewDomainsHandler(abuse.NewService(q)))
	req := httptest.NewRequest(http.MethodGet, "/api/blocked-domains", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	var body struct {
		Domains []struct {
			Domain    string `json:"domain"`
			Reason    string `json:"reason"`
			CreatedAt string `json:"created_at"`
		} `json:"domains"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Domains) != 1 || body.Domains[0].Domain != "evil.test" || body.Domains[0].Reason != "malware" {
		t.Fatalf("domains = %+v", body.Domains)
	}
	if body.Domains[0].CreatedAt == "" {
		t.Error("created_at missing")
	}
}

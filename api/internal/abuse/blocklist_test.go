package abuse_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/diyoanggara/shortie/api/internal/abuse"
	"github.com/diyoanggara/shortie/api/internal/db/dbtest"
	"github.com/diyoanggara/shortie/api/internal/db/sqlcgen"
)

func TestBlocklistMatchesSubdomain(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	if _, err := q.CreateBlockedDomain(ctx, sqlcgen.CreateBlockedDomainParams{
		Domain: "evil.test",
	}); err != nil {
		t.Fatalf("CreateBlockedDomain() error = %v", err)
	}

	bl := abuse.NewBlocklist(q, time.Minute)
	if err := bl.Refresh(ctx); err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}

	cases := map[string]bool{
		"evil.test":         true,
		"sub.evil.test":     true,
		"a.b.evil.test":     true,
		"notevil.test":      false,
		"evil.test.example": false,
	}
	for host, want := range cases {
		got, err := bl.Blocked(ctx, host)
		if err != nil {
			t.Fatalf("Blocked(%q) error = %v", host, err)
		}
		if got != want {
			t.Fatalf("Blocked(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestReportStoresAndReturns202(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()

	user, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        "reporter-owner@shortie.test",
		PasswordHash: "x",
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      user.ID,
		Slug:        "spam",
		Destination: "https://example.test/spam",
	})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	h := abuse.NewHandler(abuse.NewService(q))

	body, _ := json.Marshal(map[string]string{
		"slug":           "spam",
		"reason":         "phishing page",
		"reporter_email": "victim@example.test",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/report", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202: %s", rec.Code, rec.Body)
	}

	var reports int
	if err := pool.QueryRow(ctx,
		"SELECT count(*) FROM link_reports WHERE link_id = $1 AND reason = $2",
		link.ID, "phishing page").Scan(&reports); err != nil {
		t.Fatalf("count reports error = %v", err)
	}
	if reports != 1 {
		t.Fatalf("reports = %d, want 1", reports)
	}

	missing, _ := json.Marshal(map[string]string{"slug": "nope", "reason": "spam"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/report", bytes.NewReader(missing))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown slug status = %d, want 404", rec.Code)
	}
}

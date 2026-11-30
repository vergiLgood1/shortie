package analytics_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

// healthWindow is fixed so every assertion is deterministic. The tests never
// read the clock.
var (
	healthTo   = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	healthFrom = healthTo.Add(-7 * 24 * time.Hour)
)

func newHealthUser(t *testing.T, q *sqlcgen.Queries, email string) int64 {
	t.Helper()
	user, err := q.CreateUser(context.Background(), sqlcgen.CreateUserParams{
		Email:        email,
		PasswordHash: "x",
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	return user.ID
}

// insertHealthLink inserts a link and pins created_at, because the no_clicks
// rule turns on whether the link predates the window.
func insertHealthLink(t *testing.T, pool *pgxpool.Pool, q *sqlcgen.Queries, userID int64, slug, destination string, createdAt time.Time) sqlcgen.Link {
	t.Helper()
	ctx := context.Background()
	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      userID,
		Slug:        slug,
		Destination: destination,
	})
	if err != nil {
		t.Fatalf("InsertLink(%q) error = %v", slug, err)
	}
	if _, err := pool.Exec(ctx, `UPDATE links SET created_at = $2 WHERE id = $1`, link.ID, createdAt); err != nil {
		t.Fatalf("pin created_at: %v", err)
	}
	return link
}

func health(t *testing.T, q *sqlcgen.Queries, userID int64) analytics.LinkHealth {
	t.Helper()
	got, err := analytics.NewLinkHealthService(q).Health(context.Background(), userID, healthFrom, healthTo)
	if err != nil {
		t.Fatalf("Health() error = %v", err)
	}
	return got
}

func reasonsOf(t *testing.T, got analytics.LinkHealth, slug string) []string {
	t.Helper()
	for _, item := range got.Items {
		if item.Slug == slug {
			return item.Reasons
		}
	}
	return nil
}

func TestLinkHealthFlagsOldLinkWithNoClicks(t *testing.T) {
	pool, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-old@shortie.test")
	insertHealthLink(t, pool, q, userID, "old", "https://example.test/old", healthFrom.Add(-3*24*time.Hour))

	got := health(t, q, userID)

	if len(got.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(got.Items))
	}
	if got.Items[0].Slug != "old" {
		t.Fatalf("slug = %q", got.Items[0].Slug)
	}
	if reasons := reasonsOf(t, got, "old"); len(reasons) != 1 || reasons[0] != analytics.ReasonNoClicks {
		t.Fatalf("reasons = %v, want [no_clicks]", reasons)
	}
	if got.LinksActive != 1 || got.LinksDisabled != 0 {
		t.Fatalf("active = %d, disabled = %d", got.LinksActive, got.LinksDisabled)
	}
}

func TestLinkHealthIgnoresNewLinkWithNoClicks(t *testing.T) {
	pool, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-new@shortie.test")
	insertHealthLink(t, pool, q, userID, "fresh", "https://example.test/fresh", healthFrom.Add(24*time.Hour))

	got := health(t, q, userID)

	if len(got.Items) != 0 {
		t.Fatalf("items = %v, want none", got.Items)
	}
}

func TestLinkHealthBoundaryCreatedAtFrom(t *testing.T) {
	pool, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-boundary@shortie.test")
	insertHealthLink(t, pool, q, userID, "edge", "https://example.test/edge", healthFrom)

	got := health(t, q, userID)

	if len(got.Items) != 0 {
		t.Fatalf("a link created exactly at the window start is not dead yet: %v", got.Items)
	}
}

func TestLinkHealthFlagsReportedLink(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID := newHealthUser(t, q, "lh-reported@shortie.test")
	link := insertHealthLink(t, pool, q, userID, "reported", "https://example.test/reported", healthFrom.Add(-time.Hour))
	insertDeviceClick(t, pool, link.ID, healthFrom.Add(24*time.Hour), "desktop", false)

	if _, err := pool.Exec(ctx, `INSERT INTO link_reports (link_id, reason) VALUES ($1, 'phishing')`, link.ID); err != nil {
		t.Fatalf("seed report: %v", err)
	}

	got := health(t, q, userID)

	reasons := reasonsOf(t, got, "reported")
	if len(reasons) != 1 || reasons[0] != analytics.ReasonReported {
		t.Fatalf("reasons = %v, want [reported]", reasons)
	}

	if _, err := pool.Exec(ctx, `UPDATE link_reports SET resolved_at = now() WHERE link_id = $1`, link.ID); err != nil {
		t.Fatalf("resolve report: %v", err)
	}
	if reasons := reasonsOf(t, health(t, q, userID), "reported"); len(reasons) != 0 {
		t.Fatalf("resolved report still flags the link: %v", reasons)
	}
}

func TestLinkHealthFlagsDuplicateDestinations(t *testing.T) {
	pool, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-dupe@shortie.test")
	dest := "https://example.test/same"
	for _, slug := range []string{"alpha", "beta"} {
		link := insertHealthLink(t, pool, q, userID, slug, dest, healthFrom.Add(-time.Hour))
		// One click each, so the only finding is the shared destination.
		insertDeviceClick(t, pool, link.ID, healthFrom.Add(24*time.Hour), "desktop", false)
	}

	got := health(t, q, userID)

	if len(got.Items) != 2 {
		t.Fatalf("items = %d, want 2", len(got.Items))
	}
	for _, item := range got.Items {
		want := "beta"
		if item.Slug == "beta" {
			want = "alpha"
		}
		if len(item.DuplicateSlugs) != 1 || item.DuplicateSlugs[0] != want {
			t.Fatalf("%s duplicate slugs = %v, want [%s]", item.Slug, item.DuplicateSlugs, want)
		}
		if len(item.Reasons) != 1 || item.Reasons[0] != analytics.ReasonDuplicate {
			t.Fatalf("%s reasons = %v, want [duplicate]", item.Slug, item.Reasons)
		}
	}
}

func TestLinkHealthDuplicateIgnoresDisabledTwin(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID := newHealthUser(t, q, "lh-dupe-disabled@shortie.test")
	dest := "https://example.test/same"

	live := insertHealthLink(t, pool, q, userID, "live", dest, healthFrom.Add(-time.Hour))
	off := insertHealthLink(t, pool, q, userID, "off", dest, healthFrom.Add(-time.Hour))
	if _, err := pool.Exec(ctx, `UPDATE links SET disabled_at = now() WHERE id = $1`, off.ID); err != nil {
		t.Fatalf("disable: %v", err)
	}
	insertDeviceClick(t, pool, live.ID, healthFrom.Add(24*time.Hour), "mobile", false)

	got := health(t, q, userID)

	if reasons := reasonsOf(t, got, "live"); len(reasons) != 0 {
		t.Fatalf("live link flagged against a disabled twin: %v", reasons)
	}
	if reasons := reasonsOf(t, got, "off"); len(reasons) != 0 {
		t.Fatalf("disabled link appears in items: %v", reasons)
	}
}

func TestLinkHealthSkipsDisabledLinks(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID := newHealthUser(t, q, "lh-disabled@shortie.test")
	link := insertHealthLink(t, pool, q, userID, "gone", "https://example.test/gone", healthFrom.Add(-72*time.Hour))
	if _, err := pool.Exec(ctx, `UPDATE links SET disabled_at = now() WHERE id = $1`, link.ID); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO link_reports (link_id, reason) VALUES ($1, 'spam')`, link.ID); err != nil {
		t.Fatalf("seed report: %v", err)
	}

	got := health(t, q, userID)

	if len(got.Items) != 0 {
		t.Fatalf("disabled link with an open report still appears: %v", got.Items)
	}
	if got.LinksTotal != 1 || got.LinksDisabled != 1 || got.LinksActive != 0 {
		t.Fatalf("total = %d, disabled = %d, active = %d", got.LinksTotal, got.LinksDisabled, got.LinksActive)
	}
}

func TestLinkHealthEmptyUser(t *testing.T) {
	_, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-empty@shortie.test")

	got := health(t, q, userID)

	if got.Items == nil {
		t.Fatal("items is nil, want an empty slice")
	}
	if len(got.Items) != 0 || got.LinksTotal != 0 || got.LinksDisabled != 0 {
		t.Fatalf("unexpected numbers: %+v", got)
	}
	if got.ItemsTruncated {
		t.Fatal("items_truncated is true for an empty account")
	}
	if got.AttentionTotal != 0 {
		t.Fatalf("attention_total = %d, want 0", got.AttentionTotal)
	}
}

func TestLinkHealthCountsHumanClicksOnly(t *testing.T) {
	pool, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-bots@shortie.test")
	link := insertHealthLink(t, pool, q, userID, "bots", "https://example.test/bots", healthFrom.Add(-time.Hour))
	insertDeviceClick(t, pool, link.ID, healthFrom.Add(24*time.Hour), "desktop", false)
	insertDeviceClick(t, pool, link.ID, healthFrom.Add(25*time.Hour), "desktop", true)

	got := health(t, q, userID)

	if got.HumanClicks != 1 || got.BotClicks != 1 {
		t.Fatalf("human = %d, bot = %d, want 1 and 1", got.HumanClicks, got.BotClicks)
	}
	if reasons := reasonsOf(t, got, "bots"); len(reasons) != 0 {
		t.Fatalf("clicked link flagged: %v", reasons)
	}
}

func TestLinkHealthLastClickIsAllTime(t *testing.T) {
	pool, q := dbtest.Setup(t)
	userID := newHealthUser(t, q, "lh-last@shortie.test")
	link := insertHealthLink(t, pool, q, userID, "last", "https://example.test/last", healthFrom.Add(-time.Hour))
	old := healthFrom.Add(-48 * time.Hour)
	insertDeviceClick(t, pool, link.ID, old, "desktop", false)

	got := health(t, q, userID)

	// One click outside the window: still no_clicks for the range, but the last
	// click column must show the real timestamp rather than null.
	if reasons := reasonsOf(t, got, "last"); len(reasons) != 1 || reasons[0] != analytics.ReasonNoClicks {
		t.Fatalf("reasons = %v, want [no_clicks]", reasons)
	}
	if got.Items[0].LastClickedAt == nil {
		t.Fatal("last_clicked_at is nil, want the all-time click")
	}
	if !got.Items[0].LastClickedAt.Equal(old) {
		t.Fatalf("last_clicked_at = %v, want %v", got.Items[0].LastClickedAt, old)
	}
}

func TestLinkHealthHandlerStatuses(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "lh-handler@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	insertHealthLink(t, pool, q, user.ID, "stale", "https://example.test/stale", healthTo.Add(-10*24*time.Hour))

	handler := httpx.RequireUser(authSvc)(analytics.NewLinkHealthHandler(
		analytics.NewLinkHealthService(q), func() time.Time { return healthTo }))

	anon := httptest.NewRequest(http.MethodGet, "/api/link-health", nil)
	anonRec := httptest.NewRecorder()
	handler.ServeHTTP(anonRec, anon)
	if anonRec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", anonRec.Code)
	}

	bad := httptest.NewRequest(http.MethodGet, "/api/link-health?range=1y", nil)
	bad.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, bad)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad range status = %d, want 400", badRec.Code)
	}

	ok := httptest.NewRequest(http.MethodGet, "/api/link-health?range=7d", nil)
	ok.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, ok)
	if okRec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", okRec.Code, okRec.Body)
	}

	var body struct {
		Range string `json:"range"`
		From  string `json:"from"`
		To    string `json:"to"`
		Items []struct {
			Slug    string   `json:"slug"`
			Reasons []string `json:"reasons"`
		} `json:"items"`
		ItemsTruncated bool  `json:"items_truncated"`
		AttentionTotal int64 `json:"attention_total"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.AttentionTotal != 1 {
		t.Errorf("attention_total = %d, want 1", body.AttentionTotal)
	}
	if body.Range != "7d" {
		t.Errorf("range = %q, want 7d", body.Range)
	}
	if len(body.Items) != 1 || body.Items[0].Slug != "stale" {
		t.Fatalf("items = %+v, want one stale link", body.Items)
	}
	if len(body.Items[0].Reasons) != 1 || body.Items[0].Reasons[0] != analytics.ReasonNoClicks {
		t.Fatalf("reasons = %v, want [no_clicks]", body.Items[0].Reasons)
	}
	if body.From == "" || body.To == "" {
		t.Error("from/to missing from the response")
	}
}

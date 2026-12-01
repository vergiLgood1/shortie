package seed_test

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/seed"
)

var fixedNow = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func newDeps(t *testing.T, now time.Time) (seed.Deps, *sqlcgen.Queries) {
	t.Helper()
	pool, q := dbtest.Setup(t)
	return seed.Deps{
		Pool: pool,
		Out:  &bytes.Buffer{},
		Now:  func() time.Time { return now },
	}, q
}

func TestSeedCreatesDemoAccount(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	out := deps.Out.(*bytes.Buffer)
	ctx := context.Background()

	sum, err := seed.Run(ctx, deps, seed.Options{
		Email: seed.DefaultEmail, Password: seed.DefaultPassword,
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	var verified *time.Time
	if err := deps.Pool.QueryRow(ctx,
		`SELECT email_verified_at FROM users WHERE id = $1`, sum.UserID).Scan(&verified); err != nil {
		t.Fatalf("read user: %v", err)
	}
	if verified == nil {
		t.Fatal("demo user is not verified")
	}
	if sum.Links != 9 || sum.LinksActive != 8 || sum.LinksDisabled != 1 {
		t.Fatalf("links = %d/%d/%d, want 9/8/1", sum.Links, sum.LinksActive, sum.LinksDisabled)
	}
	if sum.HumanClicks != 113 || sum.BotClicks != 8 {
		t.Fatalf("clicks = %d human / %d bot, want 113/8", sum.HumanClicks, sum.BotClicks)
	}
	if !strings.Contains(out.String(), seed.DefaultEmail) {
		t.Fatalf("output does not name the account: %q", out.String())
	}

	rows, err := deps.Pool.Query(ctx,
		`SELECT l.slug, l.click_count, count(c.id)
		   FROM links l LEFT JOIN clicks c ON c.link_id = l.id
		  WHERE l.user_id = $1 GROUP BY l.id, l.slug, l.click_count`, sum.UserID)
	if err != nil {
		t.Fatalf("read counts: %v", err)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var slug string
		var stored, actual int64
		if err := rows.Scan(&slug, &stored, &actual); err != nil {
			t.Fatalf("scan: %v", err)
		}
		if stored != actual {
			t.Errorf("%s: click_count = %d, click rows = %d", slug, stored, actual)
		}
		seen++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if seen != 9 {
		t.Fatalf("links in database = %d, want 9", seen)
	}
}

func TestSeedIsIdempotent(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()
	opts := seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword}

	first, err := seed.Run(ctx, deps, opts)
	if err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	checksum1, ids1 := snapshot(t, deps.Pool, first.UserID)

	second, err := seed.Run(ctx, deps, opts)
	if err != nil {
		t.Fatalf("second Run() error = %v", err)
	}
	checksum2, ids2 := snapshot(t, deps.Pool, second.UserID)

	if first != second {
		t.Fatalf("summary changed: %+v then %+v", first, second)
	}
	if checksum1 != checksum2 {
		t.Fatal("click rows changed between runs")
	}
	if !slices.Equal(ids1, ids2) {
		t.Fatalf("link ids changed: %v then %v", ids1, ids2)
	}
}

// snapshot returns a checksum of every click row and the link ids in slug order.
func snapshot(t *testing.T, pool *pgxpool.Pool, userID int64) (string, []int64) {
	t.Helper()
	ctx := context.Background()
	var checksum string
	if err := pool.QueryRow(ctx, `SELECT coalesce(md5(string_agg(
		link_id::text || '|' || clicked_at::text || '|' ||
		coalesce(referrer_host,'') || '|' || coalesce(country,'') || '|' ||
		device_class || '|' || is_bot::text, ',' ORDER BY link_id, clicked_at, referrer_host, country, device_class, is_bot)), '') FROM clicks`).Scan(&checksum); err != nil {
		t.Fatalf("checksum: %v", err)
	}
	var ids []int64
	if err := pool.QueryRow(ctx, `SELECT array_agg(id ORDER BY slug) FROM links WHERE user_id = $1`, userID).Scan(&ids); err != nil {
		t.Fatalf("link ids: %v", err)
	}
	return checksum, ids
}

func TestSeedClickTimestamps(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()
	sum, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	var future int
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM clicks WHERE clicked_at > $1`, fixedNow).Scan(&future); err != nil {
		t.Fatalf("future count: %v", err)
	}
	if future != 0 {
		t.Fatalf("clicks after now = %d, want 0", future)
	}

	var before int
	if err := deps.Pool.QueryRow(ctx,
		`SELECT count(*) FROM clicks c JOIN links l ON l.id = c.link_id WHERE c.clicked_at < l.created_at`).Scan(&before); err != nil {
		t.Fatalf("before-creation count: %v", err)
	}
	if before != 0 {
		t.Fatalf("clicks before the link existed = %d, want 0", before)
	}

	var recent int
	if err := deps.Pool.QueryRow(ctx,
		`SELECT count(*) FROM clicks c JOIN links l ON l.id = c.link_id
		  WHERE l.user_id = $1 AND l.slug = 'demo-launch' AND c.is_bot = false AND c.clicked_at >= $2`,
		sum.UserID, fixedNow.AddDate(0, 0, -7)).Scan(&recent); err != nil {
		t.Fatalf("recent count: %v", err)
	}
	if recent < 1 {
		t.Fatal("demo-launch has no human click in the last 7 days")
	}
}

func TestSeedLinkHealthReasons(t *testing.T) {
	deps, q := newDeps(t, fixedNow)
	ctx := context.Background()
	sum, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	health, err := analytics.NewLinkHealthService(q).Health(ctx, sum.UserID, fixedNow.AddDate(0, 0, -7), fixedNow)
	if err != nil {
		t.Fatalf("Health() error = %v", err)
	}

	reasons := map[string][]string{}
	duplicates := map[string][]string{}
	for _, item := range health.Items {
		reasons[item.Slug] = item.Reasons
		duplicates[item.Slug] = item.DuplicateSlugs
	}

	if !slices.Equal(reasons["demo-docs"], []string{"reported"}) {
		t.Fatalf("demo-docs reasons = %v, want [reported]", reasons["demo-docs"])
	}
	if !slices.Equal(reasons["demo-dup-a"], []string{"duplicate"}) ||
		!slices.Equal(duplicates["demo-dup-a"], []string{"demo-dup-b"}) {
		t.Fatalf("demo-dup-a = %v / %v", reasons["demo-dup-a"], duplicates["demo-dup-a"])
	}
	if !slices.Equal(reasons["demo-dup-b"], []string{"duplicate"}) ||
		!slices.Equal(duplicates["demo-dup-b"], []string{"demo-dup-a"}) {
		t.Fatalf("demo-dup-b = %v / %v", reasons["demo-dup-b"], duplicates["demo-dup-b"])
	}
	for _, slug := range []string{"demo-webinar", "demo-old-campaign"} {
		if !slices.Equal(reasons[slug], []string{"no_clicks"}) {
			t.Fatalf("%s reasons = %v, want [no_clicks]", slug, reasons[slug])
		}
	}
	if _, ok := reasons["demo-disabled"]; ok {
		t.Fatal("disabled link appears in link health")
	}
	if health.LinksTotal != 9 || health.LinksActive != 8 || health.LinksDisabled != 1 {
		t.Fatalf("health links = %d/%d/%d, want 9/8/1", health.LinksTotal, health.LinksActive, health.LinksDisabled)
	}
	if health.AttentionTotal != 5 {
		t.Fatalf("AttentionTotal = %d, want 5", health.AttentionTotal)
	}
}

func TestSeedDoesNotDuplicateBlockedDomains(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()
	opts := seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword}
	if _, err := seed.Run(ctx, deps, opts); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	if _, err := seed.Run(ctx, deps, opts); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}

	var count int
	if err := deps.Pool.QueryRow(ctx,
		`SELECT count(*) FROM blocked_domains WHERE domain IN ('malware.example','phish.example')`).Scan(&count); err != nil {
		t.Fatalf("blocked count: %v", err)
	}
	if count != 2 {
		t.Fatalf("blocked domains = %d, want 2", count)
	}

	var reason string
	if err := deps.Pool.QueryRow(ctx,
		`SELECT coalesce(reason,'') FROM blocked_domains WHERE domain = 'phish.example'`).Scan(&reason); err != nil {
		t.Fatalf("phish reason: %v", err)
	}
	if reason != "phishing" {
		t.Fatalf("phish.example reason = %q, want phishing", reason)
	}
}

func TestSeedRefusesForeignSlug(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()

	var otherID int64
	if err := deps.Pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ('other@shortie.test', 'x') RETURNING id`).Scan(&otherID); err != nil {
		t.Fatalf("create other user: %v", err)
	}
	if _, err := deps.Pool.Exec(ctx,
		`INSERT INTO links (user_id, slug, destination) VALUES ($1, 'demo-launch', 'https://other.test/keep')`, otherID); err != nil {
		t.Fatalf("create foreign link: %v", err)
	}

	_, err := seed.Run(ctx, deps, seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword})
	if err == nil {
		t.Fatal("Run() accepted a slug owned by another user")
	}

	var destination string
	if err := deps.Pool.QueryRow(ctx, `SELECT destination FROM links WHERE slug = 'demo-launch'`).Scan(&destination); err != nil {
		t.Fatalf("read foreign link: %v", err)
	}
	if destination != "https://other.test/keep" {
		t.Fatalf("foreign link changed to %q", destination)
	}
}

func TestSeedResetRebuilds(t *testing.T) {
	deps, _ := newDeps(t, fixedNow)
	ctx := context.Background()
	opts := seed.Options{Email: seed.DefaultEmail, Password: seed.DefaultPassword}

	first, err := seed.Run(ctx, deps, opts)
	if err != nil {
		t.Fatalf("first Run() error = %v", err)
	}
	if first.Reports != 1 || first.BlockedDomains != 2 {
		t.Fatalf("reports/blocked = %d/%d, want 1/2", first.Reports, first.BlockedDomains)
	}

	if _, err := deps.Pool.Exec(ctx, `UPDATE link_reports SET resolved_at = now()`); err != nil {
		t.Fatalf("resolve report: %v", err)
	}
	if _, err := deps.Pool.Exec(ctx, `DELETE FROM links WHERE user_id = $1 AND slug = 'demo-pricing'`, first.UserID); err != nil {
		t.Fatalf("delete link: %v", err)
	}

	opts.Reset = true
	second, err := seed.Run(ctx, deps, opts)
	if err != nil {
		t.Fatalf("reset Run() error = %v", err)
	}
	if second.Links != 9 || second.Reports != 1 || second.BlockedDomains != 2 {
		t.Fatalf("after reset: links=%d reports=%d blocked=%d, want 9/1/2",
			second.Links, second.Reports, second.BlockedDomains)
	}

	var users, links, open int
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&users); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM links WHERE user_id = $1`, second.UserID).Scan(&links); err != nil {
		t.Fatalf("count links: %v", err)
	}
	if err := deps.Pool.QueryRow(ctx, `SELECT count(*) FROM link_reports WHERE resolved_at IS NULL`).Scan(&open); err != nil {
		t.Fatalf("count reports: %v", err)
	}
	if users != 1 || links != 9 || open != 1 {
		t.Fatalf("users/links/open = %d/%d/%d, want 1/9/1", users, links, open)
	}
}

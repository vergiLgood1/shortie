package admin_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/admin"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/links"
)

func seedPromo(t *testing.T, q *sqlcgen.Queries) int64 {
	t.Helper()
	ctx := context.Background()
	user, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{Email: "admin-owner@shortie.test", PasswordHash: "x"})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      user.ID,
		Slug:        "promo",
		Destination: "https://example.test/promo",
	})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}
	return link.ID
}

func newDeps(t *testing.T) (admin.Deps, *links.Cache, *sqlcgen.Queries, *pgxpool.Pool) {
	t.Helper()
	pool, q := dbtest.Setup(t)
	cache := links.NewCache(16, time.Minute)
	out := &bytes.Buffer{}
	return admin.Deps{
		Queries: q,
		Links:   links.NewService(q, cache, nil),
		Out:     out,
	}, cache, q, pool
}

func TestAdminDisableSetsDisabledAtAndEvicts(t *testing.T) {
	deps, cache, q, _ := newDeps(t)
	linkID := seedPromo(t, q)

	cache.Set("promo", links.Link{ID: linkID, Slug: "promo", Destination: "https://example.test/promo"})

	if err := admin.Run(context.Background(), []string{"disable", "promo"}, deps); err != nil {
		t.Fatalf("Run(disable) error = %v", err)
	}

	if _, ok := cache.Get("promo"); ok {
		t.Fatal("cache still serves the disabled slug")
	}

	_, err := links.NewDBStore(q).Lookup(context.Background(), "promo")
	if !errors.Is(err, links.ErrNotFound) {
		t.Fatalf("Lookup() error = %v, want ErrNotFound", err)
	}
}

func TestAdminReconcileRecalculatesClickCount(t *testing.T) {
	deps, _, q, pool := newDeps(t)
	linkID := seedPromo(t, q)
	for i := 0; i < 4; i++ {
		if _, err := pool.Exec(context.Background(),
			`INSERT INTO clicks (link_id, clicked_at, is_bot) VALUES ($1, now(), $2)`,
			linkID, i%2 == 0); err != nil {
			t.Fatalf("insert click error = %v", err)
		}
	}

	if err := admin.Run(context.Background(), []string{"reconcile", "promo"}, deps); err != nil {
		t.Fatalf("Run(reconcile) error = %v", err)
	}

	link, err := q.GetLinkBySlug(context.Background(), "promo")
	if err != nil {
		t.Fatalf("GetLinkBySlug() error = %v", err)
	}
	if link.ClickCount != 4 {
		t.Fatalf("click_count = %d, want 4 (analytics counts every click row)", link.ClickCount)
	}
}

func TestAdminReportsListsOpenReports(t *testing.T) {
	deps, _, q, _ := newDeps(t)
	linkID := seedPromo(t, q)

	ctx := context.Background()
	if _, err := q.CreateLinkReport(ctx, sqlcgen.CreateLinkReportParams{
		LinkID: linkID,
		Reason: "phishing page",
	}); err != nil {
		t.Fatalf("CreateLinkReport() error = %v", err)
	}

	if err := admin.Run(ctx, []string{"reports"}, deps); err != nil {
		t.Fatalf("Run(reports) error = %v", err)
	}

	out := deps.Out.(*bytes.Buffer).String()
	if !bytes.Contains([]byte(out), []byte("promo")) || !bytes.Contains([]byte(out), []byte("phishing page")) {
		t.Fatalf("reports output = %q, want slug and reason", out)
	}
}

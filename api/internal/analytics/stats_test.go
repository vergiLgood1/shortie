package analytics_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
	"github.com/vergiLgood1/shortie/api/internal/links"
)

func seedLink(t *testing.T, q *sqlcgen.Queries, slug string) (int64, int64) {
	t.Helper()
	ctx := context.Background()
	user, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        slug + "@shortie.test",
		PasswordHash: "x",
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      user.ID,
		Slug:        slug,
		Destination: "https://example.test/" + slug,
	})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}
	return user.ID, link.ID
}

func insertClick(t *testing.T, pool *pgxpool.Pool, linkID int64, at time.Time, country string, bot bool) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO clicks (link_id, clicked_at, country, is_bot)
		 VALUES ($1, $2, NULLIF($3, ''), $4)`,
		linkID, at, country, bot)
	if err != nil {
		t.Fatalf("insert click error = %v", err)
	}
}

func TestStatsExcludesBotsFromTotals(t *testing.T) {
	pool, q := dbtest.Setup(t)
	_, linkID := seedLink(t, q, "totals")

	base := time.Date(2026, 11, 10, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 3; i++ {
		insertClick(t, pool, linkID, base.Add(time.Duration(i)*time.Minute), "ID", false)
	}
	for i := 0; i < 2; i++ {
		insertClick(t, pool, linkID, base.Add(time.Duration(i)*time.Minute), "ID", true)
	}

	svc := analytics.NewStatsService(q)
	got, err := svc.Stats(context.Background(), linkID,
		base.Add(-time.Hour), base.Add(time.Hour))
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if got.Total != 3 {
		t.Fatalf("Total = %d, want 3 human clicks", got.Total)
	}
	if got.Bots != 2 {
		t.Fatalf("Bots = %d, want 2", got.Bots)
	}
}

func TestStatsBucketsByDayInUTC(t *testing.T) {
	pool, q := dbtest.Setup(t)
	_, linkID := seedLink(t, q, "days")

	before := time.Date(2026, 11, 17, 23, 30, 0, 0, time.UTC)
	after := time.Date(2026, 11, 18, 0, 30, 0, 0, time.UTC)
	insertClick(t, pool, linkID, before, "ID", false)
	insertClick(t, pool, linkID, after, "ID", false)

	svc := analytics.NewStatsService(q)
	got, err := svc.Stats(context.Background(), linkID,
		time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}

	if len(got.ClicksByDay) != 2 {
		t.Fatalf("ClicksByDay = %+v, want 2 buckets", got.ClicksByDay)
	}
	if got.ClicksByDay[0].Day != "2026-11-17" || got.ClicksByDay[0].Clicks != 1 {
		t.Fatalf("first bucket = %+v, want 2026-11-17 with 1 click", got.ClicksByDay[0])
	}
	if got.ClicksByDay[1].Day != "2026-11-18" || got.ClicksByDay[1].Clicks != 1 {
		t.Fatalf("second bucket = %+v, want 2026-11-18 with 1 click", got.ClicksByDay[1])
	}
}

func TestStatsHandlerHidesOtherUsersLink(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, ownerToken, err := authSvc.Signup(ctx, "statsowner@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(owner) error = %v", err)
	}
	_, intruderToken, err := authSvc.Signup(ctx, "statsintruder@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup(intruder) error = %v", err)
	}
	owner, err := authSvc.UserFromToken(ctx, ownerToken)
	if err != nil {
		t.Fatalf("UserFromToken(owner) error = %v", err)
	}

	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	link, err := linkSvc.Create(ctx, owner.ID, links.CreateInput{Destination: "https://example.test/stats"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	h := httpx.RequireUser(authSvc)(analytics.NewHandler(analytics.NewStatsService(q), linkSvc))
	path := "/api/v1/links/" + strconv.FormatInt(link.ID, 10) + "/stats"

	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: intruderToken})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("intruder status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, path+"?range=30d", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: ownerToken})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("owner status = %d, want 200: %s", rec.Code, rec.Body)
	}
}

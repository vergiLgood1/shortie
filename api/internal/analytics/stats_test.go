package analytics_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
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
	path := "/api/links/" + strconv.FormatInt(link.ID, 10) + "/stats"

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

func TestStatsDenseDaysCoverTheWindow(t *testing.T) {
	pool, q := dbtest.Setup(t)
	_, linkID := seedLink(t, q, "dense")
	insertClick(t, pool, linkID, time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC), "ID", false)

	from := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	got, err := analytics.NewStatsService(q).Stats(context.Background(), linkID, from, to)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if len(got.ClicksByDay) != 3 {
		t.Fatalf("buckets = %d, want 3: %+v", len(got.ClicksByDay), got.ClicksByDay)
	}
	if got.ClicksByDay[0].Day != "2026-11-17" || got.ClicksByDay[0].Clicks != 0 {
		t.Fatalf("first bucket = %+v, want 2026-11-17 zero-filled", got.ClicksByDay[0])
	}
	if got.ClicksByDay[1].Clicks != 1 || got.ClicksByDay[2].Clicks != 0 {
		t.Fatalf("buckets = %+v, want [0 1 0]", got.ClicksByDay)
	}
	if !got.From.Equal(from) || !got.To.Equal(to) {
		t.Fatalf("window = %v..%v, want %v..%v", got.From, got.To, from, to)
	}
}

func TestStatsHandlerAccepts90d(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "stats90@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	link, err := linkSvc.Create(ctx, user.ID, links.CreateInput{Destination: "https://example.test/90d"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	insertClick(t, pool, link.ID, time.Now().UTC().AddDate(0, 0, -80), "ID", false)

	h := httpx.RequireUser(authSvc)(analytics.NewHandler(analytics.NewStatsService(q), linkSvc))
	path := "/api/links/" + strconv.FormatInt(link.ID, 10) + "/stats"

	for _, tc := range []struct {
		window string
		want   int
	}{{"90d", 1}, {"30d", 0}} {
		req := httptest.NewRequest(http.MethodGet, path+"?range="+tc.window, nil)
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d: %s", tc.window, rec.Code, rec.Body)
		}
		var body struct {
			Total int64  `json:"total"`
			From  string `json:"from"`
			To    string `json:"to"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s decode: %v", tc.window, err)
		}
		if body.Total != int64(tc.want) {
			t.Fatalf("%s total = %d, want %d", tc.window, body.Total, tc.want)
		}
		if body.From == "" || body.To == "" {
			t.Fatalf("%s payload has no window: %s", tc.window, rec.Body)
		}
	}
}

func TestStatsHandlerRejectsUnknownRange(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()
	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "statsrange@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	link, err := linkSvc.Create(ctx, user.ID, links.CreateInput{Destination: "https://example.test/range"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	h := httpx.RequireUser(authSvc)(analytics.NewHandler(analytics.NewStatsService(q), linkSvc))
	req := httptest.NewRequest(http.MethodGet,
		"/api/links/"+strconv.FormatInt(link.ID, 10)+"/stats?range=1y", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "7d, 30d or 90d") {
		t.Fatalf("body = %s, want the new range message", rec.Body)
	}
}

func TestStatsHandlerWindowAndBucketsAgree(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "statsalign@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	link, err := linkSvc.Create(ctx, user.ID, links.CreateInput{Destination: "https://example.test/align"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// One click inside the last ninety whole days, and one in the partial day
	// a duration-based window would have counted without being able to plot
	// it. The total and the series must agree on both.
	dayStart := time.Now().UTC().Truncate(24 * time.Hour)
	insertClick(t, pool, link.ID, dayStart.AddDate(0, 0, -89).Add(30*time.Minute), "ID", false)
	insertClick(t, pool, link.ID, dayStart.AddDate(0, 0, -89).Add(-30*time.Minute), "ID", false)

	h := httpx.RequireUser(authSvc)(analytics.NewHandler(analytics.NewStatsService(q), linkSvc))
	path := "/api/links/" + strconv.FormatInt(link.ID, 10) + "/stats"

	for _, tc := range []struct {
		window string
		days   int
	}{{"90d", 90}, {"30d", 30}, {"7d", 7}} {
		req := httptest.NewRequest(http.MethodGet, path+"?range="+tc.window, nil)
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d: %s", tc.window, rec.Code, rec.Body)
		}

		var body struct {
			From        time.Time `json:"from"`
			To          time.Time `json:"to"`
			Total       int64     `json:"total"`
			ClicksByDay []struct {
				Day    string `json:"day"`
				Clicks int64  `json:"clicks"`
			} `json:"clicks_by_day"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s decode: %v", tc.window, err)
		}

		if len(body.ClicksByDay) != tc.days {
			t.Fatalf("%s buckets = %d, want %d", tc.window, len(body.ClicksByDay), tc.days)
		}
		if !body.From.Equal(body.From.Truncate(24 * time.Hour)) {
			t.Fatalf("%s from = %s, want a UTC midnight so no click is counted but unplotable", tc.window, body.From)
		}
		var sum int64
		for _, day := range body.ClicksByDay {
			sum += day.Clicks
		}
		if sum != body.Total {
			t.Fatalf("%s series sums to %d but total is %d", tc.window, sum, body.Total)
		}
	}
}

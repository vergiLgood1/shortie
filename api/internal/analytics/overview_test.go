package analytics_test

import (
	"context"
	"encoding/json"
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

func insertDeviceClick(t *testing.T, pool *pgxpool.Pool, linkID int64, at time.Time, device string, bot bool) {
	t.Helper()
	_, err := pool.Exec(context.Background(),
		`INSERT INTO clicks (link_id, clicked_at, device_class, is_bot)
		 VALUES ($1, $2, NULLIF($3, ''), $4)`,
		linkID, at, device, bot)
	if err != nil {
		t.Fatalf("insert click error = %v", err)
	}
}

func TestOverviewCountsOnlyOwnLinks(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()

	ownerID, ownerLink := seedLink(t, q, "own-one")
	secondLink, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      ownerID,
		Slug:        "own-two",
		Destination: "https://example.test/own-two",
	})
	if err != nil {
		t.Fatalf("InsertLink(own-two) error = %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE links SET disabled_at = now() WHERE id = $1`, secondLink.ID); err != nil {
		t.Fatalf("disable link: %v", err)
	}
	_, otherLink := seedLink(t, q, "other-one")

	base := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	from := base.Add(-24 * time.Hour)
	to := base.Add(24 * time.Hour)

	insertDeviceClick(t, pool, ownerLink, base, "mobile", false)
	insertDeviceClick(t, pool, ownerLink, base.Add(time.Minute), "mobile", false)
	insertDeviceClick(t, pool, ownerLink, base.Add(2*time.Minute), "desktop", false)
	insertDeviceClick(t, pool, ownerLink, base.Add(3*time.Minute), "desktop", true)
	for i := 0; i < 5; i++ {
		insertDeviceClick(t, pool, otherLink, base.Add(time.Duration(i)*time.Minute), "desktop", false)
	}

	svc := analytics.NewOverviewService(q)
	got, err := svc.Overview(ctx, ownerID, from, to)
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}

	if got.LinksTotal != 2 {
		t.Errorf("LinksTotal = %d, want 2", got.LinksTotal)
	}
	if got.LinksActive != 1 {
		t.Errorf("LinksActive = %d, want 1", got.LinksActive)
	}
	if got.ClicksAllTime != 3 {
		t.Errorf("ClicksAllTime = %d, want 3", got.ClicksAllTime)
	}
	if got.Clicks != 3 {
		t.Errorf("Clicks = %d, want 3", got.Clicks)
	}
	if got.Bots != 1 {
		t.Errorf("Bots = %d, want 1", got.Bots)
	}
	if len(got.TopLinks) != 1 || got.TopLinks[0].Slug != "own-one" {
		t.Errorf("TopLinks = %+v, want exactly own-one", got.TopLinks)
	}
	if len(got.DeviceSplit) != 2 {
		t.Errorf("DeviceSplit = %+v, want mobile and desktop", got.DeviceSplit)
	}
	if len(got.DeviceSplit) == 2 && got.DeviceSplit[0].Name != "mobile" {
		t.Errorf("DeviceSplit[0] = %+v, want mobile first", got.DeviceSplit[0])
	}

	var day *analytics.DeviceDayCount
	for i := range got.ClicksByDay {
		if got.ClicksByDay[i].Day == "2026-11-20" {
			day = &got.ClicksByDay[i]
			break
		}
	}
	if day == nil {
		t.Fatalf("ClicksByDay = %+v, want a 2026-11-20 bucket", got.ClicksByDay)
	}
	if day.Clicks != 3 {
		t.Errorf("day.Clicks = %d, want 3", day.Clicks)
	}
	if day.Mobile != 2 {
		t.Errorf("day.Mobile = %d, want 2", day.Mobile)
	}
	if day.Desktop != 1 {
		t.Errorf("day.Desktop = %d, want 1", day.Desktop)
	}
}

func TestOverviewRangeBoundaries(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID, linkID := seedLink(t, q, "bounds")

	from := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 11, 0, 0, 0, 0, time.UTC)

	insertDeviceClick(t, pool, linkID, from, "desktop", false)
	insertDeviceClick(t, pool, linkID, to, "desktop", false)

	got, err := analytics.NewOverviewService(q).Overview(ctx, userID, from, to)
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}
	if got.Clicks != 1 {
		t.Fatalf("Clicks = %d, want 1 (from inclusive, to exclusive)", got.Clicks)
	}
}

func TestOverviewFillsMissingDays(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID, linkID := seedLink(t, q, "filldays")

	from := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	to := from.Add(72 * time.Hour)
	insertDeviceClick(t, pool, linkID, from.Add(6*time.Hour), "desktop", false)

	got, err := analytics.NewOverviewService(q).Overview(ctx, userID, from, to)
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}

	want := []string{"2026-11-10", "2026-11-11", "2026-11-12"}
	if len(got.ClicksByDay) != len(want) {
		t.Fatalf("ClicksByDay = %+v, want %d days", got.ClicksByDay, len(want))
	}
	for i, day := range want {
		if got.ClicksByDay[i].Day != day {
			t.Errorf("ClicksByDay[%d].Day = %q, want %q", i, got.ClicksByDay[i].Day, day)
		}
	}
	if got.ClicksByDay[0].Clicks != 1 {
		t.Errorf("ClicksByDay[0].Clicks = %d, want 1", got.ClicksByDay[0].Clicks)
	}
	if got.ClicksByDay[1].Clicks != 0 || got.ClicksByDay[2].Clicks != 0 {
		t.Errorf("empty days not zeroed: %+v", got.ClicksByDay)
	}
}

func TestOverviewPreviousPeriod(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID, linkID := seedLink(t, q, "previous")

	to := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	from := to.Add(-7 * 24 * time.Hour)
	insertDeviceClick(t, pool, linkID, from.Add(-24*time.Hour), "desktop", false)

	got, err := analytics.NewOverviewService(q).Overview(ctx, userID, from, to)
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}
	if got.Clicks != 0 {
		t.Errorf("Clicks = %d, want 0", got.Clicks)
	}
	if got.ClicksPrevious != 1 {
		t.Errorf("ClicksPrevious = %d, want 1", got.ClicksPrevious)
	}
}

func TestOverviewEmptyUser(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	user, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
		Email:        "overview-empty@shortie.test",
		PasswordHash: "x",
	})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	to := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	got, err := analytics.NewOverviewService(q).Overview(ctx, user.ID, to.Add(-7*24*time.Hour), to)
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}
	if got.LinksTotal != 0 || got.LinksActive != 0 || got.ClicksAllTime != 0 {
		t.Errorf("totals = %+v, want zeros", got)
	}
	if got.Clicks != 0 || got.Bots != 0 || got.ClicksPrevious != 0 {
		t.Errorf("range = %+v, want zeros", got)
	}
	if len(got.ClicksByDay) != 7 {
		t.Errorf("ClicksByDay length = %d, want 7 filled days", len(got.ClicksByDay))
	}
	if got.DeviceSplit == nil || got.TopLinks == nil {
		t.Errorf("DeviceSplit/TopLinks must be empty slices, got %v / %v", got.DeviceSplit, got.TopLinks)
	}
}

func TestOverviewHandlerStatuses(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "overview-handler@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}

	for i := 0; i < 7; i++ {
		slug := "overview-handler-" + strconv.Itoa(i)
		if _, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
			UserID:      user.ID,
			Slug:        slug,
			Destination: "https://example.test/" + slug,
		}); err != nil {
			t.Fatalf("InsertLink() error = %v", err)
		}
	}

	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	handler := httpx.RequireUser(authSvc)(analytics.NewOverviewHandler(analytics.NewOverviewService(q), linkSvc))

	anon := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	anonRec := httptest.NewRecorder()
	handler.ServeHTTP(anonRec, anon)
	if anonRec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d, want 401", anonRec.Code)
	}

	badRange := httptest.NewRequest(http.MethodGet, "/api/overview?range=1y", nil)
	badRange.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, badRange)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad range status = %d, want 400", badRec.Code)
	}

	ok := httptest.NewRequest(http.MethodGet, "/api/overview?range=90d", nil)
	ok.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	okRec := httptest.NewRecorder()
	handler.ServeHTTP(okRec, ok)
	if okRec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", okRec.Code, okRec.Body)
	}

	var body struct {
		Range       string `json:"range"`
		LinksTotal  int64  `json:"links_total"`
		RecentLinks []struct {
			ID int64 `json:"id"`
		} `json:"recent_links"`
	}
	if err := json.Unmarshal(okRec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Range != "90d" {
		t.Errorf("range = %q, want 90d", body.Range)
	}
	if body.LinksTotal != 7 {
		t.Errorf("links_total = %d, want 7", body.LinksTotal)
	}
	if len(body.RecentLinks) != 5 {
		t.Errorf("recent_links length = %d, want 5", len(body.RecentLinks))
	}
}

func TestOverviewHandlerDefaultsToSevenDays(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()

	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "overview-default@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	handler := httpx.RequireUser(authSvc)(analytics.NewOverviewHandler(
		analytics.NewOverviewService(q),
		links.NewService(q, links.NewCache(16, time.Minute), nil),
	))

	req := httptest.NewRequest(http.MethodGet, "/api/overview", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	var body struct {
		Range       string `json:"range"`
		ClicksByDay []struct {
			Day string `json:"day"`
		} `json:"clicks_by_day"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Range != "7d" {
		t.Errorf("range = %q, want 7d default", body.Range)
	}
	if len(body.ClicksByDay) == 0 {
		t.Errorf("clicks_by_day empty, want one bucket per day")
	}
}

func TestOverviewBucketsOneDayPerWindowDay(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	userID, _ := seedLink(t, q, "bucketcount")
	_ = pool

	// The handler builds an unaligned window: now-7d through now. That is seven
	// full days, so it must not spill into an eighth bucket.
	to := time.Date(2026, 11, 20, 14, 3, 0, 0, time.UTC)
	from := to.Add(-7 * 24 * time.Hour)

	got, err := analytics.NewOverviewService(q).Overview(ctx, userID, from, to)
	if err != nil {
		t.Fatalf("Overview() error = %v", err)
	}

	if len(got.ClicksByDay) != 7 {
		t.Fatalf("len(ClicksByDay) = %d, want 7", len(got.ClicksByDay))
	}
	first := got.ClicksByDay[0].Day
	last := got.ClicksByDay[6].Day
	if first != "2026-11-14" || last != "2026-11-20" {
		t.Fatalf("buckets = %s..%s, want 2026-11-14..2026-11-20", first, last)
	}
}

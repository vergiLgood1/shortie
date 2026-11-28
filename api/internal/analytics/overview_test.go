package analytics_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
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

package analytics

import (
	"context"
	"fmt"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

// TopLink is one row of the "which links work" ranking.
type TopLink struct {
	ID     int64  `json:"id"`
	Slug   string `json:"slug"`
	Title  string `json:"title"`
	Clicks int64  `json:"clicks"`
}

// Overview is everything the dashboard renders for one range, scoped to the
// signed-in user. Range is filled in by the handler, which owns the label.
type Overview struct {
	Range          string       `json:"range"`
	From           time.Time    `json:"from"`
	To             time.Time    `json:"to"`
	LinksTotal     int64        `json:"links_total"`
	LinksActive    int64        `json:"links_active"`
	ClicksAllTime  int64        `json:"clicks_all_time"`
	Clicks         int64        `json:"clicks"`
	ClicksPrevious int64        `json:"clicks_previous"`
	Bots           int64        `json:"bots"`
	ClicksByDay    []DayCount   `json:"clicks_by_day"`
	DeviceSplit    []NamedCount `json:"device_split"`
	TopLinks       []TopLink    `json:"top_links"`
}

type OverviewService struct {
	q *sqlcgen.Queries
}

func NewOverviewService(q *sqlcgen.Queries) *OverviewService {
	return &OverviewService{q: q}
}

// Overview aggregates [from, to) for one user. Bot traffic is reported
// separately and never reaches the chart series, because the chart answers
// "how many people clicked", not "how much noise arrived".
func (s *OverviewService) Overview(ctx context.Context, userID int64, from, to time.Time) (Overview, error) {
	totals, err := s.q.OverviewTotals(ctx, userID)
	if err != nil {
		return Overview{}, fmt.Errorf("analytics: overview totals: %w", err)
	}

	current, err := s.q.OverviewRange(ctx, sqlcgen.OverviewRangeParams{OwnerID: userID, FromAt: from, ToAt: to})
	if err != nil {
		return Overview{}, fmt.Errorf("analytics: overview range: %w", err)
	}
	window := to.Sub(from)
	previous, err := s.q.OverviewRange(ctx, sqlcgen.OverviewRangeParams{
		OwnerID: userID,
		FromAt:  from.Add(-window),
		ToAt:    from,
	})
	if err != nil {
		return Overview{}, fmt.Errorf("analytics: overview previous range: %w", err)
	}

	perDay, err := s.q.OverviewClicksPerDay(ctx, sqlcgen.OverviewClicksPerDayParams{OwnerID: userID, FromAt: from, ToAt: to})
	if err != nil {
		return Overview{}, fmt.Errorf("analytics: overview per day: %w", err)
	}
	devices, err := s.q.OverviewDeviceSplit(ctx, sqlcgen.OverviewDeviceSplitParams{OwnerID: userID, FromAt: from, ToAt: to})
	if err != nil {
		return Overview{}, fmt.Errorf("analytics: overview devices: %w", err)
	}
	top, err := s.q.OverviewTopLinks(ctx, sqlcgen.OverviewTopLinksParams{OwnerID: userID, FromAt: from, ToAt: to})
	if err != nil {
		return Overview{}, fmt.Errorf("analytics: overview top links: %w", err)
	}

	out := Overview{
		From:           from.UTC(),
		To:             to.UTC(),
		LinksTotal:     totals.LinksTotal,
		LinksActive:    totals.LinksActive,
		ClicksAllTime:  totals.ClicksAllTime,
		Clicks:         current.Clicks,
		ClicksPrevious: previous.Clicks,
		Bots:           current.Bots,
		ClicksByDay:    fillDays(from, to, perDay),
		DeviceSplit:    make([]NamedCount, 0, len(devices)),
		TopLinks:       make([]TopLink, 0, len(top)),
	}
	for _, row := range devices {
		out.DeviceSplit = append(out.DeviceSplit, NamedCount{Name: row.Name, Clicks: row.Clicks})
	}
	for _, row := range top {
		out.TopLinks = append(out.TopLinks, TopLink{
			ID:     row.ID,
			Slug:   row.Slug,
			Title:  row.Title,
			Clicks: row.Clicks,
		})
	}
	return out, nil
}

// fillDays emits one bucket per UTC day in [from, to), zero where the query
// returned nothing. A continuous axis is what makes the area chart readable;
// gaps would render as missing points.
func fillDays(from, to time.Time, rows []sqlcgen.OverviewClicksPerDayRow) []DayCount {
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Day] = row.Clicks
	}

	out := make([]DayCount, 0, 32)
	day := from.UTC().Truncate(24 * time.Hour)
	end := to.UTC()
	for day.Before(end) {
		key := day.Format("2006-01-02")
		out = append(out, DayCount{Day: key, Clicks: counts[key]})
		day = day.AddDate(0, 0, 1)
	}
	return out
}

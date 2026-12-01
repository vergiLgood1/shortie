package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

// DayCount is one UTC day bucket.
type DayCount struct {
	Day    string `json:"day"`
	Clicks int64  `json:"clicks"`
}

// DeviceDayCount is one UTC day bucket split by device class. Clicks is the
// total for the day; Mobile and Desktop are the two series the dashboard area
// chart draws. Tablet and unknown clicks are counted in Clicks only.
type DeviceDayCount struct {
	Day     string `json:"day"`
	Clicks  int64  `json:"clicks"`
	Mobile  int64  `json:"mobile"`
	Desktop int64  `json:"desktop"`
}

// NamedCount is one ranked dimension value such as a referrer or country.
type NamedCount struct {
	Name   string `json:"name"`
	Clicks int64  `json:"clicks"`
}

// StatsResult is everything the dashboard prints for one link. From and To are
// the window the numbers cover, so a client never has to guess the boundaries
// from its own clock.
type StatsResult struct {
	From         time.Time    `json:"from"`
	To           time.Time    `json:"to"`
	Total        int64        `json:"total"`
	Bots         int64        `json:"bots"`
	ClicksByDay  []DayCount   `json:"clicks_by_day"`
	TopReferrers []NamedCount `json:"top_referrers"`
	Countries    []NamedCount `json:"countries"`
	Devices      []NamedCount `json:"devices"`
}

type StatsService struct {
	q *sqlcgen.Queries
}

func NewStatsService(q *sqlcgen.Queries) *StatsService {
	return &StatsService{q: q}
}

// Stats aggregates clicks in [from, to). Bot traffic is counted separately so
// the headline number matches what a person would call a visit.
func (s *StatsService) Stats(ctx context.Context, linkID int64, from, to time.Time) (StatsResult, error) {
	totals, err := s.q.ClickTotals(ctx, sqlcgen.ClickTotalsParams{LinkID: linkID, FromAt: from, ToAt: to})
	if err != nil {
		return StatsResult{}, fmt.Errorf("analytics: total clicks: %w", err)
	}
	window := sqlcgen.ClicksPerDayParams{LinkID: linkID, FromAt: from, ToAt: to}

	perDay, err := s.q.ClicksPerDay(ctx, window)
	if err != nil {
		return StatsResult{}, fmt.Errorf("analytics: clicks per day: %w", err)
	}
	referrers, err := s.q.TopReferrers(ctx, sqlcgen.TopReferrersParams(window))
	if err != nil {
		return StatsResult{}, fmt.Errorf("analytics: top referrers: %w", err)
	}
	countries, err := s.q.TopCountries(ctx, sqlcgen.TopCountriesParams(window))
	if err != nil {
		return StatsResult{}, fmt.Errorf("analytics: top countries: %w", err)
	}
	devices, err := s.q.TopDevices(ctx, sqlcgen.TopDevicesParams(window))
	if err != nil {
		return StatsResult{}, fmt.Errorf("analytics: top devices: %w", err)
	}

	out := StatsResult{
		From:         from.UTC(),
		To:           to.UTC(),
		Total:        totals.Total,
		Bots:         totals.Bots,
		ClicksByDay:  make([]DayCount, 0, len(perDay)),
		TopReferrers: make([]NamedCount, 0, len(referrers)),
		Countries:    make([]NamedCount, 0, len(countries)),
		Devices:      make([]NamedCount, 0, len(devices)),
	}
	out.ClicksByDay = fillDayCounts(from, to, perDay)
	for _, row := range referrers {
		out.TopReferrers = append(out.TopReferrers, NamedCount{Name: row.Name, Clicks: row.Clicks})
	}
	for _, row := range countries {
		out.Countries = append(out.Countries, NamedCount{Name: row.Name, Clicks: row.Clicks})
	}
	for _, row := range devices {
		out.Devices = append(out.Devices, NamedCount{Name: row.Name, Clicks: row.Clicks})
	}
	return out, nil
}

// fillDayCounts emits one bucket per UTC day in [from, to), zero where the
// query returned nothing. A range is a duration, not a set of dates: now-7d
// through now touches eight dates but must read as seven bars, so the bucket
// count comes from the window and the newest bucket is the day the window ends
// in, or the day before when `to` is exactly midnight and therefore exclusive.
// The client draws a continuous axis, and a sparse series would look broken.
func fillDayCounts(from, to time.Time, rows []sqlcgen.ClicksPerDayRow) []DayCount {
	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.Day] = row.Clicks
	}

	const dayLength = 24 * time.Hour
	span := int(to.UTC().Sub(from.UTC()) / dayLength)
	if span < 1 {
		span = 1
	}

	end := to.UTC()
	if end.Equal(end.Truncate(dayLength)) {
		end = end.Add(-time.Nanosecond)
	}
	day := end.Truncate(dayLength).AddDate(0, 0, -(span - 1))

	out := make([]DayCount, 0, span)
	for !day.After(end) {
		key := day.Format("2006-01-02")
		out = append(out, DayCount{Day: key, Clicks: counts[key]})
		day = day.AddDate(0, 0, 1)
	}
	return out
}

// OwnerResolver reports which user owns a link so the stats endpoint can
// answer 404 for someone else's link instead of leaking its traffic.
type OwnerResolver interface {
	OwnerOf(ctx context.Context, linkID int64) (int64, error)
}

type handler struct {
	stats  *StatsService
	owners OwnerResolver
	now    func() time.Time
}

// NewHandler serves GET /api/links/{id}/stats.
func NewHandler(stats *StatsService, owners OwnerResolver) http.Handler {
	h := &handler{stats: stats, owners: owners, now: time.Now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/links/{id}/stats", h.get)
	return mux
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "link not found")
		return
	}

	ownerID, err := h.owners.OwnerOf(r.Context(), id)
	if err != nil || ownerID != user.ID {
		writeError(w, http.StatusNotFound, "not_found", "link not found")
		return
	}

	window, err := parseRange(r.URL.Query().Get("range"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_range", "range must be 7d, 30d or 90d")
		return
	}

	to := h.now().UTC()
	from := to.Add(-window)
	result, err := h.stats.Stats(r.Context(), id, from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load stats")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func parseRange(raw string) (time.Duration, error) {
	switch raw {
	case "", "7d":
		return 7 * 24 * time.Hour, nil
	case "30d":
		return 30 * 24 * time.Hour, nil
	case "90d":
		return 90 * 24 * time.Hour, nil
	default:
		return 0, errors.New("analytics: unknown range")
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

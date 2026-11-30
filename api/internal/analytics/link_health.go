package analytics

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

// Reasons a link lands in the attention table. The order is fixed and is also
// the sort order: a report outranks a duplicate, which outranks silence.
const (
	ReasonReported  = "reported"
	ReasonDuplicate = "duplicate"
	ReasonNoClicks  = "no_clicks"
)

// linkHealthItemLimit caps the response. A 2 000-link account should not ship a
// 2 000-row payload to a page that shows one table.
const linkHealthItemLimit = 100

// lastClickLayout matches the to_char format in LinkHealthClicks. sqlc cannot
// type an aggregate over timestamptz, so the value crosses as text.
const lastClickLayout = "2006-01-02T15:04:05.000000Z"

// HealthItem is one link that needs attention.
type HealthItem struct {
	ID             int64      `json:"id"`
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Destination    string     `json:"destination"`
	Clicks         int64      `json:"clicks"`
	LastClickedAt  *time.Time `json:"last_clicked_at"`
	Reasons        []string   `json:"reasons"`
	DuplicateSlugs []string   `json:"duplicate_slugs"`
}

// LinkHealth is the whole report. Range is filled in by the handler.
type LinkHealth struct {
	Range          string       `json:"range"`
	From           time.Time    `json:"from"`
	To             time.Time    `json:"to"`
	LinksTotal     int64        `json:"links_total"`
	LinksActive    int64        `json:"links_active"`
	LinksDisabled  int64        `json:"links_disabled"`
	HumanClicks    int64        `json:"human_clicks"`
	BotClicks      int64        `json:"bot_clicks"`
	Items          []HealthItem `json:"items"`
	AttentionTotal int64        `json:"attention_total"`
	ItemsTruncated bool         `json:"items_truncated"`
}

type LinkHealthService struct {
	q *sqlcgen.Queries
}

func NewLinkHealthService(q *sqlcgen.Queries) *LinkHealthService {
	return &LinkHealthService{q: q}
}

// Health answers one question per enabled link: is it reported, duplicated, or
// silent? Disabled links are excluded on purpose: disabling is the owner's
// answer, not a fault to keep nagging about.
func (s *LinkHealthService) Health(ctx context.Context, userID int64, from, to time.Time) (LinkHealth, error) {
	totals, err := s.q.OverviewTotals(ctx, userID)
	if err != nil {
		return LinkHealth{}, fmt.Errorf("analytics: health totals: %w", err)
	}
	current, err := s.q.OverviewRange(ctx, sqlcgen.OverviewRangeParams{OwnerID: userID, FromAt: from, ToAt: to})
	if err != nil {
		return LinkHealth{}, fmt.Errorf("analytics: health range: %w", err)
	}
	rows, err := s.q.LinkHealthClicks(ctx, sqlcgen.LinkHealthClicksParams{OwnerID: userID, FromAt: from, ToAt: to})
	if err != nil {
		return LinkHealth{}, fmt.Errorf("analytics: health links: %w", err)
	}
	reports, err := s.q.LinkHealthOpenReports(ctx, userID)
	if err != nil {
		return LinkHealth{}, fmt.Errorf("analytics: health reports: %w", err)
	}
	duplicates, err := s.q.LinkHealthDuplicateDestinations(ctx, userID)
	if err != nil {
		return LinkHealth{}, fmt.Errorf("analytics: health duplicates: %w", err)
	}

	reported := make(map[int64]bool, len(reports))
	for _, row := range reports {
		reported[row.LinkID] = row.Reports > 0
	}
	byDestination := make(map[string][]string, len(duplicates))
	for _, row := range duplicates {
		byDestination[row.Destination] = row.Slugs
	}

	items := make([]HealthItem, 0, len(rows))
	for _, row := range rows {
		last, err := parseLastClick(row.LastClickedAt)
		if err != nil {
			return LinkHealth{}, fmt.Errorf("analytics: health last click: %w", err)
		}

		item := HealthItem{
			ID:             row.ID,
			Slug:           row.Slug,
			Title:          row.Title,
			Destination:    row.Destination,
			Clicks:         row.Clicks,
			LastClickedAt:  last,
			Reasons:        make([]string, 0, 3),
			DuplicateSlugs: make([]string, 0, 0),
		}

		if reported[row.ID] {
			item.Reasons = append(item.Reasons, ReasonReported)
		}
		if group := byDestination[row.Destination]; len(group) > 1 {
			item.Reasons = append(item.Reasons, ReasonDuplicate)
			for _, slug := range group {
				if slug != row.Slug {
					item.DuplicateSlugs = append(item.DuplicateSlugs, slug)
				}
			}
		}
		// Strictly before the window: a link created two minutes ago has simply
		// not had a chance yet.
		if row.Clicks == 0 && row.CreatedAt.Before(from) {
			item.Reasons = append(item.Reasons, ReasonNoClicks)
		}

		if len(item.Reasons) > 0 {
			items = append(items, item)
		}
	}

	sortHealthItems(items)

	out := LinkHealth{
		From:           from.UTC(),
		To:             to.UTC(),
		LinksTotal:     totals.LinksTotal,
		LinksActive:    totals.LinksActive,
		LinksDisabled:  totals.LinksTotal - totals.LinksActive,
		HumanClicks:    current.Clicks,
		BotClicks:      current.Bots,
		Items:          items,
		AttentionTotal: int64(len(items)),
		ItemsTruncated: false,
	}
	if len(out.Items) > linkHealthItemLimit {
		out.Items = out.Items[:linkHealthItemLimit]
		out.ItemsTruncated = true
	}
	return out, nil
}

// sortHealthItems orders by the most serious reason, then by the oldest last
// click with never-clicked first, then by slug so the order is stable.
func sortHealthItems(items []HealthItem) {
	rank := map[string]int{ReasonReported: 0, ReasonDuplicate: 1, ReasonNoClicks: 2}
	sort.SliceStable(items, func(i, j int) bool {
		ri, rj := rank[items[i].Reasons[0]], rank[items[j].Reasons[0]]
		if ri != rj {
			return ri < rj
		}
		a, b := items[i].LastClickedAt, items[j].LastClickedAt
		switch {
		case a == nil && b == nil:
		case a == nil:
			return true
		case b == nil:
			return false
		case !a.Equal(*b):
			return a.Before(*b)
		}
		return items[i].Slug < items[j].Slug
	})
}

// parseLastClick turns the query's RFC3339 text into a pointer, nil when the
// link has never been clicked by a human.
func parseLastClick(raw string) (*time.Time, error) {
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(lastClickLayout, raw)
	if err != nil {
		return nil, err
	}
	utc := parsed.UTC()
	return &utc, nil
}

// NewLinkHealthHandler serves GET /api/link-health, the single request behind
// the Link health page. The clock is injected so tests can pin the window.
func NewLinkHealthHandler(svc *LinkHealthService, now func() time.Time) http.Handler {
	h := &linkHealthHandler{svc: svc, now: now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/link-health", h.get)
	return mux
}

type linkHealthHandler struct {
	svc *LinkHealthService
	now func() time.Time
}

func (h *linkHealthHandler) get(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}

	label, window, err := parseOverviewRange(r.URL.Query().Get("range"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_range", "range must be 7d, 30d or 90d")
		return
	}

	to := h.now().UTC()
	from := to.Add(-window)

	health, err := h.svc.Health(r.Context(), user.ID, from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load the link health report")
		return
	}
	health.Range = label
	writeJSON(w, http.StatusOK, health)
}

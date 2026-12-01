package analytics

import (
	"errors"
	"net/http"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/httpx"
	"github.com/vergiLgood1/shortie/api/internal/links"
)

const (
	overviewDefaultRange = "7d"
	overviewRecentLimit  = 5
)

var errInvalidOverviewRange = errors.New("analytics: invalid overview range")

type overviewHandler struct {
	overview *OverviewService
	links    *links.Service
	now      func() time.Time
}

// NewOverviewHandler serves GET /api/overview, the single request behind the
// dashboard page.
func NewOverviewHandler(overview *OverviewService, linkStore *links.Service) http.Handler {
	h := &overviewHandler{overview: overview, links: linkStore, now: time.Now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/overview", h.get)
	return mux
}

type overviewResponse struct {
	Overview
	RecentLinks []map[string]any `json:"recent_links"`
}

func (h *overviewHandler) get(w http.ResponseWriter, r *http.Request) {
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

	ov, err := h.overview.Overview(r.Context(), user.ID, from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load the overview")
		return
	}

	recent, err := h.links.List(r.Context(), user.ID, nil, nil, "", overviewRecentLimit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load recent links")
		return
	}
	out := make([]map[string]any, 0, len(recent))
	for _, l := range recent {
		out = append(out, links.Payload(l))
	}

	ov.Range = label
	writeJSON(w, http.StatusOK, overviewResponse{Overview: ov, RecentLinks: out})
}

// parseOverviewRange is separate from parseRange because this one returns the
// canonical label as well as the duration. Both parsers accept the same three
// windows: 7d, 30d and 90d.
func parseOverviewRange(raw string) (string, time.Duration, error) {
	switch raw {
	case "", overviewDefaultRange:
		return "7d", 7 * 24 * time.Hour, nil
	case "30d":
		return "30d", 30 * 24 * time.Hour, nil
	case "90d":
		return "90d", 90 * 24 * time.Hour, nil
	default:
		return "", 0, errInvalidOverviewRange
	}
}

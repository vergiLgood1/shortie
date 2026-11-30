package abuse

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

// blockedDomainsLimit caps the page at 200 rows. The list is small and
// read-only; a longer one would need pagination, not a bigger number.
const blockedDomainsLimit int32 = 200

// BlockedDomain is one row of the public reference list.
type BlockedDomain struct {
	Domain string `json:"domain"`
	// Reason is published to every signed-in user, so it has to stay a short
	// classification ("phishing"), never an internal note about a report.
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// BlockedDomains lists what Shortie refuses to shorten, newest first by domain.
func (s *Service) BlockedDomains(ctx context.Context) ([]BlockedDomain, error) {
	rows, err := s.q.ListBlockedDomainsDetailed(ctx, blockedDomainsLimit)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedDomain, 0, len(rows))
	for _, row := range rows {
		out = append(out, BlockedDomain{
			Domain:    row.Domain,
			Reason:    row.Reason,
			CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}

// NewDomainsHandler serves GET /api/blocked-domains for the Safety page. The
// router wraps it in RequireUser; the context check keeps the handler honest
// when it is mounted bare in a test.
func NewDomainsHandler(svc *Service) http.Handler {
	h := &domainsHandler{svc: svc}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/blocked-domains", h.list)
	return mux
}

type domainsHandler struct {
	svc *Service
}

func (h *domainsHandler) list(w http.ResponseWriter, r *http.Request) {
	if _, ok := httpx.UserFrom(r.Context()); !ok {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}

	domains, err := h.svc.BlockedDomains(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "internal", "could not load the blocklist")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"domains": domains})
}

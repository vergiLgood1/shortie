package abuse

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

// Blocklist keeps the blocked domains in memory and refreshes them on a timer.
// The list is small, so a full reload is cheaper than cache invalidation.
type Blocklist struct {
	q       *sqlcgen.Queries
	refresh time.Duration
	now     func() time.Time

	mu      sync.RWMutex
	domains map[string]struct{}
	loaded  time.Time
}

func NewBlocklist(q *sqlcgen.Queries, refresh time.Duration) *Blocklist {
	if refresh <= 0 {
		refresh = 5 * time.Minute
	}
	return &Blocklist{
		q:       q,
		refresh: refresh,
		now:     time.Now,
		domains: make(map[string]struct{}),
	}
}

// Refresh reloads the list. Call it once at boot and let Blocked refresh it
// when the entry is older than the configured interval.
func (b *Blocklist) Refresh(ctx context.Context) error {
	rows, err := b.q.ListBlockedDomains(ctx)
	if err != nil {
		return fmt.Errorf("abuse: load blocklist: %w", err)
	}

	next := make(map[string]struct{}, len(rows))
	for _, domain := range rows {
		next[normalizeHost(domain)] = struct{}{}
	}

	b.mu.Lock()
	b.domains = next
	b.loaded = b.now()
	b.mu.Unlock()
	return nil
}

// Blocked reports whether the host or any parent domain of it is blocked.
// Matching walks label boundaries, so evil.test blocks sub.evil.test but never
// notevil.test.
func (b *Blocklist) Blocked(ctx context.Context, host string) (bool, error) {
	host = normalizeHost(host)
	if host == "" {
		return false, nil
	}
	if b.stale() {
		if err := b.Refresh(ctx); err != nil {
			// A refresh failure must not block every new link: keep serving the
			// last known list and let the next request retry.
			if !b.hasData() {
				return false, err
			}
			slog.Warn("blocklist refresh failed", "error", err)
		}
	}

	b.mu.RLock()
	defer b.mu.RUnlock()
	for candidate := host; ; {
		if _, ok := b.domains[candidate]; ok {
			return true, nil
		}
		dot := strings.IndexByte(candidate, '.')
		if dot < 0 {
			return false, nil
		}
		candidate = candidate[dot+1:]
	}
}

func (b *Blocklist) stale() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.now().Sub(b.loaded) >= b.refresh
}

func (b *Blocklist) hasData() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return !b.loaded.IsZero()
}

func normalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	return strings.TrimSuffix(host, ".")
}

package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

const (
	loginFailureLimit  = 10
	loginFailureWindow = 15 * time.Minute
	loginGuardSize     = 10_000
)

type loginFailure struct {
	count int
	first time.Time
}

// loginGuard slows credential stuffing that spreads across many IPs. The IP
// limiter cannot see that pattern because each request looks like a new client.
// It is in memory because the service runs a single instance.
type loginGuard struct {
	mu       sync.Mutex
	failures map[string]loginFailure
	now      func() time.Time
}

func newLoginGuard(now func() time.Time) *loginGuard {
	return &loginGuard{failures: make(map[string]loginFailure), now: now}
}

func guardKey(email string) string {
	sum := sha256.Sum256([]byte(email))
	return hex.EncodeToString(sum[:8])
}

func (g *loginGuard) blocked(email string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	entry, ok := g.failures[guardKey(email)]
	if !ok {
		return false
	}
	if g.now().Sub(entry.first) >= loginFailureWindow {
		delete(g.failures, guardKey(email))
		return false
	}
	return entry.count >= loginFailureLimit
}

func (g *loginGuard) fail(email string) {
	key := guardKey(email)
	now := g.now()

	g.mu.Lock()
	defer g.mu.Unlock()

	entry, ok := g.failures[key]
	if !ok || now.Sub(entry.first) >= loginFailureWindow {
		if ok {
			delete(g.failures, key)
		}
		g.evictIfFull()
		g.failures[key] = loginFailure{count: 1, first: now}
		return
	}
	entry.count++
	g.failures[key] = entry
}

func (g *loginGuard) reset(email string) {
	key := guardKey(email)
	g.mu.Lock()
	delete(g.failures, key)
	g.mu.Unlock()
}

// evictIfFull bounds the map without letting an attacker pin memory. The
// oldest window is the safest to drop because it is closest to expiring.
func (g *loginGuard) evictIfFull() {
	if len(g.failures) < loginGuardSize {
		return
	}
	now := g.now()
	for key, entry := range g.failures {
		if now.Sub(entry.first) >= loginFailureWindow {
			delete(g.failures, key)
		}
	}
	for len(g.failures) >= loginGuardSize {
		var oldestKey string
		var oldest time.Time
		first := true
		for key, entry := range g.failures {
			if first || entry.first.Before(oldest) {
				oldestKey, oldest, first = key, entry.first, false
			}
		}
		delete(g.failures, oldestKey)
	}
}

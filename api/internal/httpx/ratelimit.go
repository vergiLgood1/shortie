package httpx

import (
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const limiterSweepSize = 10_000

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter is a per-client token bucket. It lives in memory, which is enough
// because the service runs a single instance.
type Limiter struct {
	mu      sync.Mutex
	limit   float64
	window  time.Duration
	buckets map[string]*bucket
	now     func() time.Time
}

func NewLimiter(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit:   float64(limit),
		window:  window,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}
}

func (l *Limiter) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := ClientKey(r.Context())
		if key == "" {
			key = r.RemoteAddr
		}

		retryAfter, ok := l.allow(key)
		if !ok {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"too many requests, slow down"}}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *Limiter) allow(key string) (int, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	ratePerSecond := l.limit / l.window.Seconds()

	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= limiterSweepSize {
			l.sweep(now)
			for len(l.buckets) >= limiterSweepSize {
				l.evictOldest()
			}
		}
		b = &bucket{tokens: l.limit, last: now}
		l.buckets[key] = b
	}

	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(l.limit, b.tokens+elapsed*ratePerSecond)
		b.last = now
	}

	if b.tokens < 1 {
		missing := 1 - b.tokens
		return int(math.Ceil(missing / ratePerSecond)), false
	}
	b.tokens--
	return 0, true
}

// evictOldest drops the bucket with the oldest last-use time. sweep alone is
// not enough: when every key was touched inside the window it deletes nothing,
// and the map would keep growing on a 512 MB instance.
func (l *Limiter) evictOldest() {
	var oldestKey string
	var oldest time.Time
	first := true
	for key, b := range l.buckets {
		if first || b.last.Before(oldest) {
			oldestKey, oldest, first = key, b.last, false
		}
	}
	if !first {
		delete(l.buckets, oldestKey)
	}
}

func (l *Limiter) sweep(now time.Time) {
	for key, b := range l.buckets {
		if now.Sub(b.last) > l.window {
			delete(l.buckets, key)
		}
	}
}

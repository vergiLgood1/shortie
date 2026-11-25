package httpx

import (
	"strconv"
	"testing"
	"time"
)

func TestLimiterCapsBucketMap(t *testing.T) {
	l := NewLimiter(10, time.Hour)
	fixed := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return fixed }

	for i := 0; i < limiterSweepSize+500; i++ {
		l.allow(strconv.Itoa(i))
	}

	if got := len(l.buckets); got > limiterSweepSize {
		t.Fatalf("buckets = %d, want at most %d; the map grows without bound", got, limiterSweepSize)
	}
}

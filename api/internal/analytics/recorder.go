package analytics

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Event is one recorded click.
type Event struct {
	LinkID       int64
	At           time.Time
	ReferrerHost string
	Country      string
	DeviceClass  string
	IsBot        bool
}

const (
	batchSize      = 200
	flushInterval  = 2 * time.Second
	reportInterval = time.Hour
)

// Recorder accepts clicks without ever blocking the redirect path. When the
// buffer is full the click is dropped and counted; a slow database must not
// turn into a slow redirect.
type Recorder struct {
	ch      chan Event
	dropped atomic.Uint64
}

func NewRecorder(buffer int) *Recorder {
	if buffer <= 0 {
		buffer = 1024
	}
	return &Recorder{ch: make(chan Event, buffer)}
}

func (r *Recorder) Record(e Event) bool {
	select {
	case r.ch <- e:
		return true
	default:
		r.dropped.Add(1)
		return false
	}
}

func (r *Recorder) Dropped() uint64 {
	return r.dropped.Load()
}

// logDropped reports a new drop total once, and returns it so the caller can
// remember what it already reported.
func logDropped(logger *slog.Logger, prev, cur uint64) uint64 {
	if cur <= prev {
		return prev
	}
	logger.Warn("clicks dropped", "dropped", cur-prev, "total", cur)
	return cur
}

// Run flushes batches until ctx is done. Call it in its own goroutine.
func (r *Recorder) Run(ctx context.Context, pool *pgxpool.Pool) {
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	report := time.NewTicker(reportInterval)
	defer report.Stop()
	lastDropped := r.Dropped()

	batch := make([]Event, 0, batchSize)
	flush := func(flushCtx context.Context) {
		if len(batch) == 0 {
			return
		}
		if err := r.flush(flushCtx, pool, batch); err != nil {
			slog.Error("click flush failed", "error", err, "events", len(batch))
		}
		batch = batch[:0]
	}

	for {
		select {
		case <-ctx.Done():
			// The shutdown context is already canceled; give the last batch its
			// own deadline so a deploy does not silently drop clicks.
			flushCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			flush(flushCtx)
			cancel()
			if final := r.Dropped(); final > 0 {
				slog.Warn("clicks dropped at shutdown", "total", final)
			}
			return
		case e := <-r.ch:
			batch = append(batch, e)
			if len(batch) >= batchSize {
				flush(ctx)
			}
		case <-ticker.C:
			flush(ctx)
		case <-report.C:
			lastDropped = logDropped(slog.Default(), lastDropped, r.Dropped())
		}
	}
}

func (r *Recorder) flush(ctx context.Context, pool *pgxpool.Pool, events []Event) error {
	b := &pgx.Batch{}
	for _, e := range events {
		b.Queue(
			`INSERT INTO clicks (link_id, clicked_at, referrer_host, country, device_class, is_bot)
			 VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''), $6)`,
			e.LinkID, e.At, e.ReferrerHost, e.Country, e.DeviceClass, e.IsBot,
		)
	}
	totals := make(map[int64]int64, 4)
	for _, e := range events {
		totals[e.LinkID]++
	}
	for linkID, n := range totals {
		b.Queue(`UPDATE links SET click_count = click_count + $1 WHERE id = $2`, n, linkID)
	}

	br := pool.SendBatch(ctx, b)
	defer br.Close()
	for range events {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	for range totals {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

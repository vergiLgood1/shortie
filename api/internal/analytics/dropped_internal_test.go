package analytics

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
)

func TestLogDroppedOnlyWarnsOnIncrease(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	if got := logDropped(logger, 0, 5); got != 5 {
		t.Fatalf("logDropped() = %d, want 5", got)
	}
	if !strings.Contains(buf.String(), `"dropped":5`) {
		t.Fatalf("log = %q, want a dropped count of 5", buf.String())
	}

	buf.Reset()
	if got := logDropped(logger, 5, 5); got != 5 {
		t.Fatalf("logDropped() with no change = %d, want 5", got)
	}
	if buf.Len() != 0 {
		t.Fatalf("log = %q, want silence when nothing changed", buf.String())
	}
}

func TestRunFlushesBufferedClicksBeforeDone(t *testing.T) {
	pool, _ := dbtest.Setup(t)
	ctx := context.Background()

	var userID, linkID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ('flush@shortie.test', 'x') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO links (user_id, slug, destination) VALUES ($1, 'flush', 'https://example.test') RETURNING id`,
		userID,
	).Scan(&linkID); err != nil {
		t.Fatalf("insert link: %v", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	rec := NewRecorder(8)
	go rec.Run(runCtx, pool, slog.New(slog.NewJSONHandler(io.Discard, nil)))
	rec.Record(Event{LinkID: linkID, At: time.Now().UTC(), DeviceClass: "desktop"})

	cancel()
	select {
	case <-rec.Done():
	case <-time.After(6 * time.Second):
		t.Fatal("Done() never closed; the shutdown flush did not finish")
	}

	var clicks int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM clicks WHERE link_id = $1`, linkID).Scan(&clicks); err != nil {
		t.Fatalf("count clicks: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("clicks after Done() = %d, want 1; the buffered click was lost", clicks)
	}
}

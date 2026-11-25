package analytics_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

func TestRecordNeverBlocksWhenFull(t *testing.T) {
	rec := analytics.NewRecorder(2)
	ev := analytics.Event{LinkID: 1, At: time.Now()}

	start := time.Now()
	accepted := 0
	for i := 0; i < 5; i++ {
		if rec.Record(ev) {
			accepted++
		}
	}
	elapsed := time.Since(start)

	if accepted != 2 {
		t.Fatalf("accepted = %d, want 2", accepted)
	}
	if got := rec.Dropped(); got != 3 {
		t.Fatalf("Dropped() = %d, want 3", got)
	}
	if elapsed > 10*time.Millisecond {
		t.Fatalf("Record blocked for %v, want under 10ms", elapsed)
	}
}

func TestWorkerFlushesBatchToDatabase(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()

	user, err := q.CreateUser(ctx, sqlcgen.CreateUserParams{Email: "clicks@shortie.test", PasswordHash: "x"})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{UserID: user.ID, Slug: "klik", Destination: "https://example.test"})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	rec := analytics.NewRecorder(16)
	go rec.Run(runCtx, pool, slog.New(slog.NewTextHandler(io.Discard, nil)))

	for i := 0; i < 3; i++ {
		if !rec.Record(analytics.Event{LinkID: link.ID, At: time.Now(), Country: "ID"}) {
			t.Fatal("Record() = false, want true")
		}
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		var rows int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM clicks WHERE link_id = $1", link.ID).Scan(&rows); err != nil {
			t.Fatalf("count clicks error = %v", err)
		}
		if rows == 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("clicks rows = %d after 3s, want 3", rows)
		}
		time.Sleep(50 * time.Millisecond)
	}

	var clickCount int64
	if err := pool.QueryRow(ctx, "SELECT click_count FROM links WHERE id = $1", link.ID).Scan(&clickCount); err != nil {
		t.Fatalf("read click_count error = %v", err)
	}
	if clickCount != 3 {
		t.Fatalf("click_count = %d, want 3", clickCount)
	}
}

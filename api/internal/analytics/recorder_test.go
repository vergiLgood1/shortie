package analytics_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/diyoanggara/shortie/api/internal/analytics"
	"github.com/diyoanggara/shortie/api/internal/db"
	"github.com/diyoanggara/shortie/api/internal/db/sqlcgen"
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
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE users, links, clicks RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate error = %v", err)
	}

	q := db.New(pool)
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
	go rec.Run(runCtx, pool)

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

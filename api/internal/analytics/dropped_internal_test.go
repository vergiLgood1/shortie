package analytics

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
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

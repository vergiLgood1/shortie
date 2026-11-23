package httpx_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diyoanggara/shortie/api/internal/httpx"
)

func TestAccessLogIncludesRequestID(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))

	h := httpx.RequestID(httpx.AccessLog(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	id := rec.Header().Get("X-Request-Id")
	if id == "" {
		t.Fatal("response has no X-Request-Id header")
	}

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &entry); err != nil {
		t.Fatalf("log line is not JSON: %v (%q)", err, logs.String())
	}
	if entry["request_id"] != id {
		t.Fatalf("log request_id = %v, want %q", entry["request_id"], id)
	}
	if entry["status"] != float64(http.StatusTeapot) {
		t.Fatalf("log status = %v, want %d", entry["status"], http.StatusTeapot)
	}
	if entry["path"] != "/health" {
		t.Fatalf("log path = %v, want /health", entry["path"])
	}
}

func TestRequestIDKeepsIncomingHeader(t *testing.T) {
	h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", "abc-123-def")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if got := rec.Header().Get("X-Request-Id"); got != "abc-123-def" {
		t.Fatalf("X-Request-Id = %q, want the incoming value", got)
	}
}

func TestRequestIDReplacesHostileHeader(t *testing.T) {
	h := httpx.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-Id", strings.Repeat("z", 300))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	got := rec.Header().Get("X-Request-Id")
	if got == "" || len(got) > 64 {
		t.Fatalf("X-Request-Id = %q, want a generated id of at most 64 characters", got)
	}
}

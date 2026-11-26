package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

func TestHealthNoDB(t *testing.T) {
	rec := httptest.NewRecorder()
	httpx.HealthHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	if body := rec.Body.String(); !strings.HasPrefix(body, `{"status":"ok"`) {
		t.Fatalf("body = %q, want prefix %q", body, `{"status":"ok"`)
	}
	if body := rec.Body.String(); strings.Contains(body, "version") {
		t.Fatalf("body = %q, the version is disclosed", body)
	}
}

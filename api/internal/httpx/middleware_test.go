package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/config"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

func TestRealIPIgnoresSpoofedHeader(t *testing.T) {
	cfg := config.Config{OriginSecret: "rahasia", IPSalt: "salt"}

	var gotIP string
	capture := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotIP = httpx.ClientIP(r.Context())
	})
	h := httpx.RealIP(cfg)(capture)

	// No origin secret: the request never reaches the app.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("CF-Connecting-IP", "203.0.113.9")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("without secret status = %d, want 403", rec.Code)
	}

	// With the secret the forwarded client address wins over everything else.
	gotIP = ""
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Origin-Secret", "rahasia")
	req.Header.Set("X-Client-IP", "203.0.113.9")
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("with secret status = %d, want 200", rec.Code)
	}
	if gotIP != "203.0.113.9" {
		t.Fatalf("ClientIP = %q, want 203.0.113.9", gotIP)
	}

	// CF-Connecting-IP still works for a direct Cloudflare hop.
	gotIP = ""
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Origin-Secret", "rahasia")
	req.Header.Set("CF-Connecting-IP", "203.0.113.9")
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("with secret status = %d, want 200", rec.Code)
	}
	if gotIP != "203.0.113.9" {
		t.Fatalf("ClientIP = %q, want 203.0.113.9", gotIP)
	}
}

func TestRealIPFallsBackToRemoteAddrInDev(t *testing.T) {
	var gotIP string
	capture := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotIP = httpx.ClientIP(r.Context())
	})
	h := httpx.RealIP(config.Config{})(capture)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("CF-Connecting-IP", "203.0.113.9")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if gotIP != "192.0.2.1" {
		t.Fatalf("ClientIP = %q, want 192.0.2.1", gotIP)
	}
}

func TestRequireOriginBlocksCrossSite(t *testing.T) {
	cfg := config.Config{BaseURL: "https://shorte.id"}
	h := httpx.RequireOrigin(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	cases := []struct {
		name   string
		method string
		origin string
		sfs    string
		want   int
	}{
		{name: "cross site origin", method: http.MethodPost, origin: "https://evil.test", want: http.StatusForbidden},
		{name: "same origin", method: http.MethodPost, origin: "https://shorte.id", want: http.StatusNoContent},
		{name: "fetch metadata cross site", method: http.MethodPost, sfs: "cross-site", want: http.StatusForbidden},
		{name: "curl without headers", method: http.MethodPost, want: http.StatusNoContent},
		{name: "get is never blocked", method: http.MethodGet, origin: "https://evil.test", want: http.StatusNoContent},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/links", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.sfs != "" {
				req.Header.Set("Sec-Fetch-Site", tc.sfs)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestRateLimitTenPerMinute(t *testing.T) {
	limiter := httpx.NewLimiter(10, time.Minute)
	h := limiter.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for i := 1; i <= 10; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/links", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d status = %d, want 200", i, rec.Code)
		}
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/links", nil))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("request 11 status = %d, want 429", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("429 response has no Retry-After header")
	}
}

func TestSecurityHeaders(t *testing.T) {
	cases := []struct {
		name string
		base string
		hsts bool
	}{
		{"production", "https://shorte.id", true},
		{"local", "http://localhost:8080", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := httpx.SecurityHeaders(tc.base)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
			}
			if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
				t.Fatalf("X-Frame-Options = %q, want DENY", got)
			}
			if got := rec.Header().Get("Referrer-Policy"); got != "strict-origin-when-cross-origin" {
				t.Fatalf("Referrer-Policy = %q", got)
			}
			if got := rec.Header().Get("Strict-Transport-Security"); (got != "") != tc.hsts {
				t.Fatalf("Strict-Transport-Security = %q, want present=%v", got, tc.hsts)
			}
		})
	}
}

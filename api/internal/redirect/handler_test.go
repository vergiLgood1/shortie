package redirect_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/links"
	"github.com/vergiLgood1/shortie/api/internal/redirect"
)

type fakeStore struct {
	links   map[string]links.Link
	lookups int
}

func (f *fakeStore) Lookup(ctx context.Context, slug string) (links.Link, error) {
	f.lookups++
	l, ok := f.links[slug]
	if !ok {
		return links.Link{}, links.ErrNotFound
	}
	return l, nil
}

func newHandler(store links.Store) (http.Handler, *links.Cache) {
	cache := links.NewCache(16, time.Minute)
	mux := http.NewServeMux()
	mux.Handle("GET /{slug}", redirect.New(store, cache, nil))
	return mux, cache
}

func TestRedirectReturns302NoStore(t *testing.T) {
	store := &fakeStore{links: map[string]links.Link{
		"promo": {ID: 1, Slug: "promo", Destination: "https://example.test/promo"},
	}}
	h, _ := newHandler(store)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/promo", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusFound)
	}
	if got := rec.Header().Get("Location"); got != "https://example.test/promo" {
		t.Fatalf("Location = %q, want %q", got, "https://example.test/promo")
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
}

func TestRedirectServesFromCacheOnSecondHit(t *testing.T) {
	store := &fakeStore{links: map[string]links.Link{
		"promo": {ID: 1, Slug: "promo", Destination: "https://example.test/promo"},
	}}
	h, _ := newHandler(store)

	for i := 0; i < 2; i++ {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/promo", nil))
		if rec.Code != http.StatusFound {
			t.Fatalf("hit %d status = %d, want 302", i, rec.Code)
		}
	}
	if store.lookups != 1 {
		t.Fatalf("store lookups = %d, want 1", store.lookups)
	}
}

func TestRedirectUnknownAndReservedAre404(t *testing.T) {
	store := &fakeStore{links: map[string]links.Link{}}
	h, _ := newHandler(store)

	for _, path := range []string{"/missing", "/login", "/api"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want 404", path, rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Fatalf("%s Cache-Control = %q, want no-store", path, got)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
			t.Fatalf("%s Content-Type = %q, want text/html", path, got)
		}
		if got := rec.Header().Get("X-Robots-Tag"); got != "noindex" {
			t.Fatalf("%s X-Robots-Tag = %q, want noindex", path, got)
		}
		if body := rec.Body.String(); !strings.Contains(body, "Back to Shortie") {
			t.Fatalf("%s body has no way back: %q", path, body)
		}
	}
}

func TestRedirectIsCaseInsensitiveOnSlug(t *testing.T) {
	store := &fakeStore{links: map[string]links.Link{
		"promo": {ID: 1, Slug: "promo", Destination: "https://example.test/promo"},
	}}
	h, _ := newHandler(store)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/PROMO", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
}

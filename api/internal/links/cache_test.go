package links_test

import (
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/links"
)

func TestCacheDeleteIsImmediate(t *testing.T) {
	cache := links.NewCache(10, time.Minute)
	cache.Set("promo", links.Link{ID: 1, Slug: "promo", Destination: "https://example.test"})

	if _, ok := cache.Get("promo"); !ok {
		t.Fatal("Get() before Delete = miss, want hit")
	}

	cache.Delete("promo")

	if _, ok := cache.Get("promo"); ok {
		t.Fatal("Get() after Delete = hit, want miss")
	}
}

func TestCacheExpiresAfterTTL(t *testing.T) {
	cache := links.NewCache(10, time.Minute)
	cache.Set("promo", links.Link{ID: 1, Slug: "promo", Destination: "https://example.test"})

	if _, ok := cache.GetAt("promo", time.Now().Add(2*time.Minute)); ok {
		t.Fatal("GetAt() past TTL = hit, want miss")
	}
}

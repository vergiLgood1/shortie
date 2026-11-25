package redirect

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/vergiLgood1/shortie/api/internal/links"
)

// ClickFunc is called after the response headers are set, so recording a click
// can never delay the redirect.
type ClickFunc func(linkID int64, r *http.Request)

type handler struct {
	store   links.Store
	cache   *links.Cache
	onClick ClickFunc
}

func New(store links.Store, cache *links.Cache, onClick ClickFunc) http.Handler {
	return &handler{store: store, cache: cache, onClick: onClick}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(r.PathValue("slug"))
	if slug == "" || links.IsReserved(slug) {
		notFound(w)
		return
	}

	link, ok := h.cache.Get(slug)
	if !ok {
		found, err := h.store.Lookup(r.Context(), slug)
		if err != nil {
			if errors.Is(err, links.ErrNotFound) {
				notFound(w)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		link = found
		h.cache.Set(slug, link)
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Location", link.Destination)
	w.WriteHeader(http.StatusFound)
	if h.onClick != nil {
		h.onClick(link.ID, r)
	}
}

func notFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Not found</title></head><body><h1>Link not found</h1><p>This short link does not exist or has been disabled.</p><p><a href="/">Shortie</a></p></body></html>`)
}

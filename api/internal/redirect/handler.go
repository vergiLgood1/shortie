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
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Robots-Tag", "noindex")
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprint(w, notFoundPage)
}

// notFoundPage is served from the web origin, so its relative links land on the
// real Shortie pages. One self-contained document: no fonts, no scripts, and
// nothing that can fail while the API is already answering 404. It never says
// whether the slug was never issued or was turned off, so the response cannot
// be used to probe for deleted links.
const notFoundPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>Link not here · Shortie</title>
<style>
  :root { color-scheme: light; }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    min-height: 100svh;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 40px 20px;
    background: #f2efe5;
    color: #2b2927;
    font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif;
    -webkit-font-smoothing: antialiased;
  }
  .wrap { width: 100%; max-width: 560px; margin: 0 auto; }
  .brand {
    margin: 0 0 56px;
    font-family: ui-serif, Georgia, "Times New Roman", serif;
    font-size: 22px;
    font-style: italic;
    letter-spacing: -0.01em;
  }
  .kicker {
    margin: 0 0 14px;
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.16em;
    text-transform: uppercase;
    color: #6b665f;
  }
  h1 {
    margin: 0;
    font-family: ui-serif, Georgia, "Times New Roman", serif;
    font-weight: 400;
    font-size: clamp(38px, 8vw, 60px);
    line-height: 1.04;
    letter-spacing: -0.02em;
  }
  h1 em { font-style: italic; }
  p { margin: 0; }
  .body {
    margin-top: 20px;
    max-width: 44ch;
    font-size: 16px;
    line-height: 1.6;
    color: #6b665f;
  }
  .body + .body { margin-top: 12px; }
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 12px 20px;
    margin-top: 32px;
  }
  a { color: inherit; }
  .primary {
    display: inline-flex;
    align-items: center;
    height: 44px;
    padding: 0 22px;
    border-radius: 12px;
    background: #62644e;
    color: #fcfbf4;
    font-size: 14px;
    font-weight: 500;
    text-decoration: none;
  }
  .primary:hover { background: #555742; }
  .secondary {
    font-size: 14px;
    font-weight: 500;
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .abuse {
    margin-top: 40px;
    padding-top: 20px;
    border-top: 1px solid #dad7ce;
    font-size: 13px;
    color: #6b665f;
  }
  .abuse a { color: #2b2927; text-decoration: underline; text-underline-offset: 3px; }
  a:focus-visible { outline: 2px solid #62644e; outline-offset: 3px; border-radius: 4px; }
  @media (prefers-reduced-motion: no-preference) {
    .wrap { animation: rise 320ms ease-out both; }
    @keyframes rise { from { opacity: 0; transform: translateY(8px); } }
  }
</style>
</head>
<body>
  <main class="wrap">
    <p class="brand">Shortie</p>
    <p class="kicker">Error 404</p>
    <h1>This link <em>isn&rsquo;t here.</em></h1>
    <p class="body">The address may be mistyped, or the owner may have turned it off. Short links are not case sensitive.</p>
    <p class="body">If someone sent it to you, ask them for a fresh one.</p>
    <div class="actions">
      <a class="primary" href="/">Back to Shortie</a>
      <a class="secondary" href="/signup">Create an account</a>
    </div>
    <p class="abuse">Think this link is abusive? <a href="/report">Report it</a>.</p>
  </main>
</body>
</html>`

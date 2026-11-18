package httpx

import (
	"net/http"
)

// Deps carries what the router needs. New fields arrive as later tasks land.
type Deps struct {
	Version string
}

// NewRouter wires every route the service serves.
func NewRouter(deps Deps) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /health", health(deps.Version))
	return mux
}

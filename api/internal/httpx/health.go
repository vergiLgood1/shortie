package httpx

import (
	"encoding/json"
	"net/http"
)

// HealthHandler reports liveness only. It never touches the database, so a
// sleeping Postgres cannot make the uptime monitor think the app is down.
func HealthHandler(version string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"version": version,
		})
	})
}

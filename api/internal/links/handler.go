package links

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

type Handler struct {
	svc     *Service
	baseURL string
}

func NewHandler(svc *Service, baseURL string) http.Handler {
	h := &Handler{svc: svc, baseURL: baseURL}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/links", h.list)
	mux.HandleFunc("GET /api/links/{id}", h.get)
	mux.HandleFunc("GET /api/links/{id}/qr.svg", h.qr)
	mux.HandleFunc("POST /api/links", h.create)
	mux.HandleFunc("PATCH /api/links/{id}", h.update)
	mux.HandleFunc("DELETE /api/links/{id}", h.remove)
	return mux
}

type createRequest struct {
	Destination string `json:"destination"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
}

type updateRequest struct {
	Destination *string `json:"destination"`
	Title       *string `json:"title"`
	Disabled    *bool   `json:"disabled"`
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}
	// Unverified accounts are cheap to create, so they must not be able to
	// publish links that other people will click.
	if !user.EmailVerified {
		writeError(w, http.StatusForbidden, "email_unverified", "verify your email before creating links")
		return
	}

	var in createRequest
	if !decodeJSON(w, r, &in) {
		return
	}

	link, err := h.svc.Create(r.Context(), user.ID, CreateInput{
		Destination: in.Destination,
		CustomSlug:  in.Slug,
		Title:       in.Title,
	})
	if err != nil {
		writeLinkError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"link": Payload(link)})
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}

	afterCreated, afterID, err := decodeCursor(r.URL.Query().Get("cursor"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_cursor", "cursor is not valid")
		return
	}

	links, err := h.svc.List(r.Context(), user.ID, afterCreated, afterID, r.URL.Query().Get("q"), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not list links")
		return
	}

	out := make([]map[string]any, 0, len(links))
	for _, l := range links {
		out = append(out, Payload(l))
	}
	next := ""
	if len(links) == 50 {
		last := links[len(links)-1]
		next = encodeCursor(last.CreatedAt, last.ID)
	}
	writeJSON(w, http.StatusOK, map[string]any{"links": out, "next_cursor": next})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "link id must be a number")
		return
	}

	link, err := h.svc.Get(r.Context(), user.ID, id)
	if err != nil {
		writeLinkError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"link": Payload(link)})
}

// qr serves the code as SVG. The payload is built from the configured origin,
// never from the request host.
func (h *Handler) qr(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "link not found")
		return
	}

	link, err := h.svc.Get(r.Context(), user.ID, id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "link not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not load the link")
		return
	}

	scale := parseQRScale(r.URL.Query().Get("scale"))
	var svg bytes.Buffer
	if err := writeQRSVG(&svg, QRPayload(h.baseURL, link.Slug), scale); err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not render the QR code")
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(svg.Bytes())
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "link not found")
		return
	}

	var in updateRequest
	if !decodeJSON(w, r, &in) {
		return
	}

	link, err := h.svc.Update(r.Context(), user.ID, id, UpdateInput(in))
	if err != nil {
		writeLinkError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"link": Payload(link)})
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "link not found")
		return
	}

	if err := h.svc.Delete(r.Context(), user.ID, id); err != nil {
		writeLinkError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func Payload(l Link) map[string]any {
	return map[string]any{
		"id":          l.ID,
		"slug":        l.Slug,
		"destination": l.Destination,
		"title":       l.Title,
		"click_count": l.ClickCount,
		"created_at":  l.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":  l.UpdatedAt.UTC().Format(time.RFC3339),
		"disabled":    l.Disabled,
	}
}

func writeLinkError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidURL):
		writeError(w, http.StatusBadRequest, "invalid_destination", "destination must be a public http or https url")
	case errors.Is(err, ErrTitleTooLong):
		writeError(w, http.StatusBadRequest, "title_too_long", "title must be 200 characters or fewer")
	case errors.Is(err, ErrReservedSlug):
		writeError(w, http.StatusBadRequest, "reserved_slug", "that slug is reserved")
	case errors.Is(err, ErrInvalidSlug):
		writeError(w, http.StatusBadRequest, "invalid_slug", "slug must be 3-32 characters of a-z, 0-9, dash or underscore")
	case errors.Is(err, ErrSlugTaken):
		writeError(w, http.StatusConflict, "slug_taken", "that slug is already taken")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "link not found")
	case errors.Is(err, ErrSlugExhausted):
		writeError(w, http.StatusServiceUnavailable, "slug_exhausted", "could not allocate a slug, try again")
	default:
		writeError(w, http.StatusInternalServerError, "internal", "something went wrong")
	}
}

func encodeCursor(created time.Time, id int64) string {
	raw := strconv.FormatInt(created.UTC().UnixNano(), 10) + "|" + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(cursor string) (*time.Time, *int64, error) {
	if cursor == "" {
		return nil, nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, nil, err
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return nil, nil, errors.New("links: malformed cursor")
	}
	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, nil, err
	}
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return nil, nil, err
	}
	created := time.Unix(0, nanos).UTC()
	return &created, &id, nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

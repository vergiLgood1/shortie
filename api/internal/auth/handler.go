package auth

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strings"

	"github.com/vergiLgood1/shortie/api/internal/config"
)

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Option adjusts the auth handler without changing the common call site.
type Option func(*handler)

// WithSignupVerification sends a verification email after a new account is
// created. Failures are logged by the callback; signup still succeeds.
func WithSignupVerification(fn func(ctx context.Context, userID int64)) Option {
	return func(h *handler) { h.onSignup = fn }
}

// WithEmailFlows mounts the routes reached from an email link: verification and
// password reset.
func WithEmailFlows(flows *EmailFlows) Option {
	return func(h *handler) { h.flows = flows }
}

// NewHandler serves the JSON auth endpoints. CSRF protection arrives with the
// middleware in the next task; today the handler is mounted behind it.
func NewHandler(svc *Service, cfg config.Config, opts ...Option) http.Handler {
	h := &handler{svc: svc, secureCookie: strings.HasPrefix(cfg.BaseURL, "https://")}
	for _, opt := range opts {
		opt(h)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/signup", h.signup)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.HandleFunc("POST /api/auth/logout", h.logout)

	if h.flows != nil {
		eh := &emailHandler{flows: h.flows, baseURL: cfg.BaseURL, page: template.Must(template.New("email").Parse(emailPage))}
		mux.HandleFunc("GET /api/auth/verify", eh.verify)
		mux.HandleFunc("POST /api/auth/password/reset", eh.requestReset)
		mux.HandleFunc("GET /api/auth/password/reset/confirm", eh.resetForm)
		mux.HandleFunc("POST /api/auth/password/reset/confirm", eh.resetSubmit)
	}
	return mux
}

type handler struct {
	svc          *Service
	flows        *EmailFlows
	secureCookie bool
	onSignup     func(ctx context.Context, userID int64)
}

func (h *handler) signup(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decodeJSON(w, r, &in) {
		return
	}

	user, token, err := h.svc.Signup(r.Context(), in.Email, in.Password)
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", "email is invalid or password is shorter than 12 characters")
		return
	case errors.Is(err, ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "email is already registered")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", "could not create account")
		return
	}

	if h.onSignup != nil {
		h.onSignup(r.Context(), user.ID)
	}
	h.setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, map[string]any{"user": UserPayload(user)})
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var in credentials
	if !decodeJSON(w, r, &in) {
		return
	}

	user, token, err := h.svc.Login(r.Context(), in.Email, in.Password, nil)
	if errors.Is(err, ErrTooManyAttempts) {
		w.Header().Set("Retry-After", "900")
		writeError(w, http.StatusTooManyRequests, "too_many_attempts", "too many failed attempts, try again later")
		return
	}
	if errors.Is(err, ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "email or password is wrong")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "could not sign in")
		return
	}

	h.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, map[string]any{"user": UserPayload(user)})
}

func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		cookie, err = r.Cookie(SecureSessionCookieName)
	}
	if err == nil {
		if err := h.svc.Logout(r.Context(), cookie.Value); err != nil {
			writeError(w, http.StatusInternalServerError, "internal", "could not sign out")
			return
		}
	}
	// Clear both names so a cookie left by the other mode cannot survive.
	ClearSessionCookies(w, h.secureCookie)
	w.WriteHeader(http.StatusNoContent)
}

// ClearSessionCookies removes both cookie names, so a cookie written in the
// other mode cannot survive.
func ClearSessionCookies(w http.ResponseWriter, secure bool) {
	for _, name := range []string{SessionCookieName, SecureSessionCookieName} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   secure || name == SecureSessionCookieName,
			SameSite: http.SameSiteLaxMode,
		})
	}
}

func (h *handler) sessionCookieName() string {
	if h.secureCookie {
		return SecureSessionCookieName
	}
	return SessionCookieName
}

func (h *handler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.sessionCookieName(),
		Value:    token,
		Path:     "/",
		MaxAge:   int(SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})
}

func UserPayload(u User) map[string]any {
	return map[string]any{
		"id":             u.ID,
		"email":          u.Email,
		"email_verified": u.EmailVerified,
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

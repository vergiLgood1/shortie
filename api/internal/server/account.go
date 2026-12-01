package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
)

// These handlers sit here rather than in internal/auth because httpx imports
// auth for the user context, and auth importing httpx would cycle.

func handleChangePassword(svc *auth.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := httpx.UserFrom(r.Context())
		if !ok {
			writeAccountError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
			return
		}

		var in struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if !decodeAccountJSON(w, r, &in) {
			return
		}
		if in.CurrentPassword == "" {
			writeAccountError(w, http.StatusBadRequest, "invalid_input", "the current password is required")
			return
		}

		err := svc.ChangePassword(r.Context(), user.ID, sessionToken(r), in.CurrentPassword, in.NewPassword)
		switch {
		case errors.Is(err, auth.ErrInvalidInput):
			writeAccountError(w, http.StatusBadRequest, "invalid_input", "the new password must be 12-256 characters and different from the current one")
			return
		case errors.Is(err, auth.ErrInvalidPassword):
			writeAccountError(w, http.StatusUnauthorized, "invalid_password", "that password is not correct")
			return
		case err != nil:
			writeAccountError(w, http.StatusInternalServerError, "internal", "could not update the account")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleLogoutAll(svc *auth.Service, secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := httpx.UserFrom(r.Context())
		if !ok {
			writeAccountError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
			return
		}
		if err := svc.LogoutAll(r.Context(), user.ID); err != nil {
			writeAccountError(w, http.StatusInternalServerError, "internal", "could not sign out")
			return
		}
		auth.ClearSessionCookies(w, secure)
		w.WriteHeader(http.StatusNoContent)
	}
}

func handleDeleteAccount(svc *auth.Service, secure bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok := httpx.UserFrom(r.Context())
		if !ok {
			writeAccountError(w, http.StatusUnauthorized, "unauthorized", "sign in required")
			return
		}

		var in struct {
			Password string `json:"password"`
		}
		if !decodeAccountJSON(w, r, &in) {
			return
		}
		if in.Password == "" {
			writeAccountError(w, http.StatusBadRequest, "invalid_input", "the password is required")
			return
		}

		err := svc.DeleteAccount(r.Context(), user.ID, in.Password)
		switch {
		case errors.Is(err, auth.ErrInvalidPassword):
			writeAccountError(w, http.StatusUnauthorized, "invalid_password", "that password is not correct")
			return
		case err != nil:
			writeAccountError(w, http.StatusInternalServerError, "internal", "could not delete the account")
			return
		}
		auth.ClearSessionCookies(w, secure)
		w.WriteHeader(http.StatusNoContent)
	}
}

// sessionToken returns the raw session cookie, whichever name carried it.
func sessionToken(r *http.Request) string {
	if cookie, err := r.Cookie(auth.SessionCookieName); err == nil {
		return cookie.Value
	}
	if cookie, err := r.Cookie(auth.SecureSessionCookieName); err == nil {
		return cookie.Value
	}
	return ""
}

func decodeAccountJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeAccountError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return false
	}
	return true
}

func writeAccountError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

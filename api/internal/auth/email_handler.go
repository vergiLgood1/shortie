package auth

import (
	"encoding/json"
	"errors"
	"html/template"
	"net/http"
	"strings"
)

// NewEmailHandler serves the routes reached from an email link. The pages are
// deliberately plain: they exist so a link works before the styled site ships.
func NewEmailHandler(flows *EmailFlows) http.Handler {
	h := &emailHandler{flows: flows, page: template.Must(template.New("email").Parse(emailPage))}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/auth/verify", h.verify)
	mux.HandleFunc("POST /api/v1/auth/password/reset", h.requestReset)
	mux.HandleFunc("GET /api/v1/auth/password/reset/confirm", h.resetForm)
	mux.HandleFunc("POST /api/v1/auth/password/reset/confirm", h.resetSubmit)
	return mux
}

type emailHandler struct {
	flows *EmailFlows
	page  *template.Template
}

// emailPage renders one message, or the reset form when Token is set.
const emailPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
</head>
<body>
<main>
<h1>{{.Title}}</h1>
<p>{{.Body}}</p>
{{if .Token}}
<form method="post" action="/api/v1/auth/password/reset/confirm">
<input type="hidden" name="token" value="{{.Token}}">
<p><label for="password">New password (at least 8 characters)</label><br>
<input id="password" name="password" type="password" required minlength="8" maxlength="256" autocomplete="new-password"></p>
<button type="submit">Set new password</button>
</form>
{{end}}
<p><a href="/">Shortie</a></p>
</main>
</body>
</html>
`

type pageData struct {
	Title string
	Body  string
	Token string
}

func (h *emailHandler) render(w http.ResponseWriter, status int, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "same-origin")
	w.WriteHeader(status)
	_ = h.page.Execute(w, data)
}

func (h *emailHandler) verify(w http.ResponseWriter, r *http.Request) {
	if err := h.flows.Verify(r.Context(), r.URL.Query().Get("token")); err != nil {
		if errors.Is(err, ErrInvalidToken) {
			h.render(w, http.StatusBadRequest, pageData{
				Title: "Link not usable",
				Body:  "This verification link is expired or was already used. Sign in and request a new one.",
			})
			return
		}
		h.render(w, http.StatusInternalServerError, pageData{
			Title: "Could not verify",
			Body:  "Something went wrong. Please try the link again in a minute.",
		})
		return
	}
	h.render(w, http.StatusOK, pageData{
		Title: "Email verified",
		Body:  "Your address is confirmed. You can close this tab.",
	})
}

func (h *emailHandler) requestReset(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeEmailError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}

	if err := h.flows.SendReset(r.Context(), body.Email); err != nil {
		writeEmailError(w, http.StatusInternalServerError, "internal", "could not send the reset email")
		return
	}
	// Same answer whether or not the address exists.
	writeEmailJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (h *emailHandler) resetForm(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, pageData{
		Title: "Choose a new password",
		Body:  "Pick something you have not used here before. Signing in again will be required on every device.",
		Token: r.URL.Query().Get("token"),
	})
}

func (h *emailHandler) resetSubmit(w http.ResponseWriter, r *http.Request) {
	jsonRequest := strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	token := ""
	password := ""
	if jsonRequest {
		var body struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeEmailError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
			return
		}
		token, password = body.Token, body.Password
	} else {
		if err := r.ParseForm(); err != nil {
			writeEmailError(w, http.StatusBadRequest, "invalid_form", "could not read the form")
			return
		}
		token, password = r.PostFormValue("token"), r.PostFormValue("password")
	}

	err := h.flows.ResetPassword(r.Context(), token, password)
	switch {
	case errors.Is(err, ErrInvalidInput):
		if jsonRequest {
			writeEmailError(w, http.StatusBadRequest, "weak_password", "password must be 8 to 256 characters")
			return
		}
		h.render(w, http.StatusBadRequest, pageData{
			Title: "Password not changed",
			Body:  "The new password must be 8 to 256 characters. Request a new reset link and try again.",
		})
	case errors.Is(err, ErrInvalidToken):
		if jsonRequest {
			writeEmailError(w, http.StatusBadRequest, "invalid_token", "reset link is expired or already used")
			return
		}
		h.render(w, http.StatusBadRequest, pageData{
			Title: "Link not usable",
			Body:  "This reset link is expired or was already used. Request a new one.",
		})
	case err != nil:
		if jsonRequest {
			writeEmailError(w, http.StatusInternalServerError, "internal", "could not change the password")
			return
		}
		h.render(w, http.StatusInternalServerError, pageData{
			Title: "Could not change password",
			Body:  "Something went wrong. Please request a new reset link.",
		})
	default:
		if jsonRequest {
			writeEmailJSON(w, http.StatusOK, map[string]string{"status": "password_changed"})
			return
		}
		h.render(w, http.StatusOK, pageData{
			Title: "Password changed",
			Body:  "Sign in with the new password. Every old session was signed out.",
		})
	}
}

func writeEmailJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeEmailError(w http.ResponseWriter, status int, code, message string) {
	writeEmailJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

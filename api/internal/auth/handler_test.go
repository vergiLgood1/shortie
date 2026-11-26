package auth_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/config"
	"github.com/vergiLgood1/shortie/api/internal/db/dbtest"
)

func setupHandler(t *testing.T) http.Handler {
	t.Helper()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	cfg := config.Config{BaseURL: "http://localhost:8080"}
	return auth.NewHandler(svc, cfg)
}

func postJSON(t *testing.T, h http.Handler, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal error = %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestSignupRejectsDuplicateEmail(t *testing.T) {
	h := setupHandler(t)

	first := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "Owner@Shortie.test", "password": "rahasia12345",
	})
	if first.Code != http.StatusCreated {
		t.Fatalf("first signup status = %d, want 201: %s", first.Code, first.Body)
	}

	second := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "owner@shortie.test", "password": "rahasia12345",
	})
	if second.Code != http.StatusConflict {
		t.Fatalf("duplicate signup status = %d, want 409: %s", second.Code, second.Body)
	}
}

func TestLoginSetsCookieThenLogoutInvalidates(t *testing.T) {
	h := setupHandler(t)

	signup := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "login@shortie.test", "password": "rahasia12345",
	})
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup status = %d, want 201: %s", signup.Code, signup.Body)
	}

	login := postJSON(t, h, "/api/v1/auth/login", map[string]string{
		"email": "login@shortie.test", "password": "rahasia12345",
	})
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200: %s", login.Code, login.Body)
	}
	var cookie *http.Cookie
	for _, c := range login.Result().Cookies() {
		if c.Name == "shortie_session" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("login response has no shortie_session cookie")
	}
	if !cookie.HttpOnly {
		t.Fatal("session cookie is not HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("SameSite = %v, want Lax", cookie.SameSite)
	}

	logout := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
	logout.AddCookie(cookie)
	logoutRec := httptest.NewRecorder()
	h.ServeHTTP(logoutRec, logout)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("logout status = %d, want 204", logoutRec.Code)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	h := setupHandler(t)
	postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "wrong@shortie.test", "password": "rahasia12345",
	})

	rec := postJSON(t, h, "/api/v1/auth/login", map[string]string{
		"email": "wrong@shortie.test", "password": "salah-sekali",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestSignupRejectsShortPassword(t *testing.T) {
	h := setupHandler(t)

	rec := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "short@shortie.test", "password": "sebelaschar",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for an 11 character password: %s", rec.Code, rec.Body)
	}
}

func TestSecureSessionCookieUsesHostPrefix(t *testing.T) {
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	h := auth.NewHandler(svc, config.Config{BaseURL: "https://shorte.id"})

	rec := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "prefix@shortie.test", "password": "rahasia12345",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup status = %d, want 201: %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}

	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SecureSessionCookieName {
			if !c.Secure || !c.HttpOnly || c.Path != "/" || c.Domain != "" {
				t.Fatalf("cookie = %+v, want Secure, HttpOnly, Path /, no Domain", c)
			}
			return
		}
	}
	t.Fatalf("no %s cookie in %v", auth.SecureSessionCookieName, rec.Result().Cookies())
}

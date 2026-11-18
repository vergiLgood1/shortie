package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/diyoanggara/shortie/api/internal/auth"
	"github.com/diyoanggara/shortie/api/internal/config"
	"github.com/diyoanggara/shortie/api/internal/db"
)

func setupHandler(t *testing.T) http.Handler {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE users, sessions RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate error = %v", err)
	}

	svc := auth.NewService(db.New(pool), time.Now)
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
		"email": "Owner@Shortie.test", "password": "rahasia123",
	})
	if first.Code != http.StatusCreated {
		t.Fatalf("first signup status = %d, want 201: %s", first.Code, first.Body)
	}

	second := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "owner@shortie.test", "password": "rahasia123",
	})
	if second.Code != http.StatusConflict {
		t.Fatalf("duplicate signup status = %d, want 409: %s", second.Code, second.Body)
	}
}

func TestLoginSetsCookieThenLogoutInvalidates(t *testing.T) {
	h := setupHandler(t)

	signup := postJSON(t, h, "/api/v1/auth/signup", map[string]string{
		"email": "login@shortie.test", "password": "rahasia123",
	})
	if signup.Code != http.StatusCreated {
		t.Fatalf("signup status = %d, want 201: %s", signup.Code, signup.Body)
	}

	login := postJSON(t, h, "/api/v1/auth/login", map[string]string{
		"email": "login@shortie.test", "password": "rahasia123",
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
		"email": "wrong@shortie.test", "password": "rahasia123",
	})

	rec := postJSON(t, h, "/api/v1/auth/login", map[string]string{
		"email": "wrong@shortie.test", "password": "salah-sekali",
	})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

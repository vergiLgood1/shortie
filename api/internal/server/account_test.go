package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/auth"
)

func loginCookie(t *testing.T, h http.Handler, email, password string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := do(t, h, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s = %d: %s", email, rec.Code, rec.Body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	t.Fatalf("login %s set no session cookie", email)
	return nil
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body, err)
	}
	return body.Error.Code
}

func postJSON(t *testing.T, h http.Handler, path, payload string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	return do(t, h, req)
}

func TestAccountRoutesRequireSession(t *testing.T) {
	h, _, _ := newRouter(t)

	for _, path := range []string{"/api/auth/password", "/api/auth/logout-all", "/api/auth/account"} {
		method := http.MethodPost
		if path == "/api/auth/account" {
			method = http.MethodDelete
		}
		req := httptest.NewRequest(method, path, strings.NewReader(`{"current_password":"x","new_password":"y","password":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		if rec := do(t, h, req); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without a cookie = %d, want 401", path, rec.Code)
		}
	}
}

func TestChangePasswordEndpoint(t *testing.T) {
	h, _, _ := newRouter(t)
	cookie := signupCookie(t, h, "pw-endpoint@shortie.test")
	other := loginCookie(t, h, "pw-endpoint@shortie.test", "rahasia12345")

	short := postJSON(t, h, "/api/auth/password", `{"current_password":"rahasia12345","new_password":"short"}`, cookie)
	if short.Code != http.StatusBadRequest {
		t.Fatalf("short new password = %d, want 400: %s", short.Code, short.Body)
	}
	if code := errorCode(t, short); code != "invalid_input" {
		t.Fatalf("short new password code = %q, want invalid_input", code)
	}

	empty := postJSON(t, h, "/api/auth/password", `{"current_password":"","new_password":"rahasia123456"}`, cookie)
	if empty.Code != http.StatusBadRequest {
		t.Fatalf("empty current password = %d, want 400: %s", empty.Code, empty.Body)
	}
	if code := errorCode(t, empty); code != "invalid_input" {
		t.Fatalf("empty current password code = %q, want invalid_input", code)
	}

	wrong := postJSON(t, h, "/api/auth/password", `{"current_password":"not-it-12345","new_password":"rahasia123456"}`, cookie)
	if wrong.Code != http.StatusUnauthorized {
		t.Fatalf("wrong current password = %d, want 401: %s", wrong.Code, wrong.Body)
	}
	if code := errorCode(t, wrong); code != "invalid_password" {
		t.Fatalf("wrong current password code = %q, want invalid_password", code)
	}

	ok := postJSON(t, h, "/api/auth/password", `{"current_password":"rahasia12345","new_password":"rahasia123456"}`, cookie)
	if ok.Code != http.StatusNoContent {
		t.Fatalf("change password = %d, want 204: %s", ok.Code, ok.Body)
	}
	if body := ok.Body.String(); body != "" {
		t.Fatalf("change password body = %q, want empty", body)
	}

	// The session that asked for the change stays: it is the same cookie.
	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(cookie)
	if rec := do(t, h, me); rec.Code != http.StatusOK {
		t.Fatalf("me after the change = %d, want 200", rec.Code)
	}

	// The other session does not.
	otherMe := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	otherMe.AddCookie(other)
	if rec := do(t, h, otherMe); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me on the second session after the change = %d, want 401", rec.Code)
	}
}

func TestLogoutAllEndpointClearsCookieAndEndsSession(t *testing.T) {
	h, _, _ := newRouter(t)
	cookie := signupCookie(t, h, "logout-all@shortie.test")

	rec := postJSON(t, h, "/api/auth/logout-all", "", cookie)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("logout-all = %d, want 204: %s", rec.Code, rec.Body)
	}

	cleared := map[string]bool{}
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			cleared[c.Name] = true
		}
	}
	for _, name := range []string{auth.SessionCookieName, auth.SecureSessionCookieName} {
		if !cleared[name] {
			t.Fatalf("%s was not cleared: %v", name, rec.Header().Values("Set-Cookie"))
		}
	}

	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(cookie)
	if rec := do(t, h, me); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout-all = %d, want 401", rec.Code)
	}
}

func TestDeleteAccountEndpoint(t *testing.T) {
	h, _, _ := newRouter(t)
	cookie := signupCookie(t, h, "delete-endpoint@shortie.test")

	wrong := httptest.NewRequest(http.MethodDelete, "/api/auth/account", strings.NewReader(`{"password":"not-it-12345"}`))
	wrong.Header.Set("Content-Type", "application/json")
	wrong.AddCookie(cookie)
	wrongRec := do(t, h, wrong)
	if wrongRec.Code != http.StatusUnauthorized {
		t.Fatalf("delete with a wrong password = %d, want 401: %s", wrongRec.Code, wrongRec.Body)
	}

	me := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	me.AddCookie(cookie)
	if rec := do(t, h, me); rec.Code != http.StatusOK {
		t.Fatalf("me after a rejected delete = %d, want 200", rec.Code)
	}

	right := httptest.NewRequest(http.MethodDelete, "/api/auth/account", strings.NewReader(`{"password":"rahasia12345"}`))
	right.Header.Set("Content-Type", "application/json")
	right.AddCookie(cookie)
	rightRec := do(t, h, right)
	if rightRec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d, want 204: %s", rightRec.Code, rightRec.Body)
	}

	if rec := do(t, h, me); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after deletion = %d, want 401", rec.Code)
	}
}

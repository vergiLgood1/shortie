# Shortie Backend Polish Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Menutup empat celah operasional Tingkat 1: kirim ulang verifikasi email, endpoint status pengguna, pembersihan sesi/token kedaluwarsa, dan pelaporan klik yang dibuang.

**Architecture:** Semua tambahan menempel pada proses tunggal yang sudah ada. Tiga endpoint baru hidup di `internal/server` karena memerlukan konteks pengguna dari `httpx`, sedangkan janitor adalah goroutine dengan ticker satu jam dan pekerjaan yang idempoten. Tidak ada migrasi baru; hanya dua query hapus dan satu pengecekan flag di respons.

**Tech Stack:** Go 1.27, `net/http` stdlib, pgx/v5, sqlc, Postgres 16, `log/slog`.

**Spec:** `docs/superpowers/specs/2026-11-23-shortie-backend-polish-design.md`

## Global Constraints

- Go 1.27. Module path `github.com/diyoanggara/shortie/api`.
- Semua query lewat sqlc (`go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`). Tidak ada SQL mentah di kode produk.
- IP mentah tidak pernah disimpan; rate limit memakai hash dari middleware `RealIP`.
- Satu instance produksi. Janitor hidup di memory proses, tidak ada cron eksternal.
- Respons error tetap `{"error": {"code": "...", "message": "..."}}`.
- Tidak ada migrasi baru.

## Review Focus

1. **Resend tanpa sesi.** Cookie hilang atau token sesi sudah dihapus harus 401, bukan 500 atau 204. Test di Task 16.
2. **Resend berulang.** Lebih dari 3 permintaan per jam per IP harus 429, bukan kirim email tanpa batas. Test di Task 16.
3. **Janitor menghapus data hidup.** Perbandingan waktu yang salah bisa me-logout semua pengguna atau mematikan tautan reset yang masih berlaku. Test di Task 17.
4. **`/me` membocorkan kolom internal.** Respons hanya boleh `id`, `email`, `email_verified`; tidak ada `password_hash`, `token_hash`, atau `ip_hash`. Test di Task 15.
5. **Rate limit memakai IP palsu.** Tanpa `X-Origin-Secret` yang benar, `CF-Connecting-IP` harus diabaikan dan limiter memakai koneksi langsung. Perilaku ini sudah dikunci test Task 6; limiter resend di Task 16 memakai `ClientKey` yang sama, jadi tidak ada test baru untuk header.

---

## File Structure

```
api/
  internal/server/server.go          # tiga endpoint baru + wiring janitor-facing deps
  internal/auth/handler.go           # ekspor UserPayload untuk dipakai ulang
  internal/janitor/janitor.go        # Sweep + Run
  internal/janitor/janitor_test.go   # test integrasi
  internal/analytics/recorder.go     # logDropped + ticker laporan
  internal/analytics/recorder_test.go
  internal/db/queries/email_tokens.sql   # tambah DeleteExpiredEmailTokens
  internal/db/queries/sessions.sql       # DeleteExpiredSessions jadi :execrows
  internal/server/server_test.go         # test end-to-end dua endpoint baru
```

---

### Task 15: `GET /api/v1/auth/me`

**Files:**
- Modify: `api/internal/auth/handler.go` (ekspor `UserPayload`, pakai di signup/login)
- Modify: `api/internal/server/server.go` (route baru)
- Test: `api/internal/server/server_test.go`

**Interfaces:**
- Consumes: `httpx.UserFrom(ctx context.Context) (auth.User, bool)`; `auth.UserPayload(u auth.User) map[string]any`
- Produces: `GET /api/v1/auth/me` → `200 {"user": {"id": int64, "email": string, "email_verified": bool}}`, `401` tanpa sesi

- [ ] **Step 1: Tulis test yang gagal**

Tambah ke `api/internal/server/server_test.go`:

```go
func TestMeRequiresSessionAndReturnsVerificationFlag(t *testing.T) {
	h, _, _ := newRouter(t)

	anon := do(t, h, httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous /me = %d, want 401", anon.Code)
	}

	cookie := signupCookie(t, h, "me@shortie.test")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.AddCookie(cookie)
	rec := do(t, h, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/me = %d, want 200: %s", rec.Code, rec.Body)
	}

	var body struct {
		User map[string]any `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode /me: %v", err)
	}
	if body.User["email"] != "me@shortie.test" {
		t.Fatalf("email = %v, want me@shortie.test", body.User["email"])
	}
	if body.User["email_verified"] != false {
		t.Fatalf("email_verified = %v, want false before verification", body.User["email_verified"])
	}
	for _, leaked := range []string{"password_hash", "token_hash", "ip_hash"} {
		if _, ok := body.User[leaked]; ok {
			t.Fatalf("/me leaked %s", leaked)
		}
	}
}
```

Tambah helper di file yang sama, dipakai juga oleh Task 16:

```go
func signupCookie(t *testing.T, h http.Handler, email string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": "rahasia123"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/signup", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := do(t, h, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup %s = %d: %s", email, rec.Code, rec.Body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	t.Fatalf("signup %s set no session cookie", email)
	return nil
}
```

- [ ] **Step 2: Jalankan test, pastikan gagal**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/server/ -run TestMeRequiresSession -v`
Expected: FAIL, `/me = 404` karena route belum ada.

- [ ] **Step 3: Implementasi**

Di `api/internal/auth/handler.go`, ganti nama `userPayload` menjadi `UserPayload` dan perbarui dua pemanggil di `signup` dan `login`.

Di `api/internal/server/server.go`, tambah setelah handler stats:

```go
// me reports who the session belongs to. The dashboard reads email_verified
// from here to decide whether to show the reminder banner.
func me(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"sign in required"}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": auth.UserPayload(user)})
}
```

dan daftarkan route:

```go
mux.Handle("GET /api/v1/auth/me", httpx.RequireUser(d.Auth)(http.HandlerFunc(me)))
```

- [ ] **Step 4: Jalankan test, pastikan lulus**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/server/ -run TestMeRequiresSession -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add api/internal/auth/handler.go api/internal/server/server.go api/internal/server/server_test.go
git commit -m "feat: add current user endpoint"
```

---

### Task 16: `POST /api/v1/auth/verify/resend`

**Files:**
- Modify: `api/internal/server/server.go`
- Test: `api/internal/server/server_test.go`

**Interfaces:**
- Consumes: `auth.EmailFlows.SendVerification(ctx context.Context, userID int64) error` (sudah no-op bila sudah terverifikasi), `httpx.UserFrom`, `httpx.NewLimiter(3, time.Hour)`
- Produces: `POST /api/v1/auth/verify/resend` → `204` tanpa body, `401` tanpa sesi, `429` saat limit

- [ ] **Step 1: Tulis test yang gagal**

Tambah ke `api/internal/server/server_test.go`:

```go
func TestResendVerificationIsSessionBoundRateLimitedAndIdempotent(t *testing.T) {
	h, fake, _ := newRouter(t)

	anon := do(t, h, httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify/resend", nil))
	if anon.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous resend = %d, want 401", anon.Code)
	}

	cookie := signupCookie(t, h, "resend@shortie.test")
	if fake.Messages() != 1 {
		t.Fatalf("signup emails = %d, want 1", fake.Messages())
	}

	post := func() int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify/resend", nil)
		req.AddCookie(cookie)
		return do(t, h, req).Code
	}

	if code := post(); code != http.StatusNoContent {
		t.Fatalf("first resend = %d, want 204", code)
	}
	if fake.Messages() != 2 {
		t.Fatalf("emails after resend = %d, want 2", fake.Messages())
	}

	token := tokenFromMessage(t, fake.LastMessage().HTML)
	verify := do(t, h, httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?token="+token, nil))
	if verify.Code != http.StatusOK {
		t.Fatalf("verify = %d, want 200: %s", verify.Code, verify.Body)
	}

	if code := post(); code != http.StatusNoContent {
		t.Fatalf("resend after verification = %d, want 204", code)
	}
	if fake.Messages() != 2 {
		t.Fatalf("emails after verified resend = %d, want 2, no new mail", fake.Messages())
	}

	// Third request still fits the quota; the fourth must be refused.
	if code := post(); code != http.StatusNoContent {
		t.Fatalf("third resend = %d, want 204", code)
	}
	if code := post(); code != http.StatusTooManyRequests {
		t.Fatalf("fourth resend = %d, want 429", code)
	}
}
```

Tambah helper:

```go
var emailTokenPattern = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func tokenFromMessage(t *testing.T, html string) string {
	t.Helper()
	m := emailTokenPattern.FindStringSubmatch(html)
	if len(m) != 2 {
		t.Fatalf("email has no token link: %q", html)
	}
	return m[1]
}
```

- [ ] **Step 2: Jalankan test, pastikan gagal**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/server/ -run TestResendVerification -v`
Expected: FAIL, resend pertama `404`.

- [ ] **Step 3: Implementasi**

Di `api/internal/server/server.go`:

```go
resendLimit := httpx.NewLimiter(3, time.Hour)

// RequireUser sits outside the limiter so an anonymous caller cannot burn a
// signed-in user's quota.
mux.Handle("POST /api/v1/auth/verify/resend", httpx.RequireUser(d.Auth)(resendLimit.Handler(http.HandlerFunc(
	func(w http.ResponseWriter, r *http.Request) {
		user, ok := httpx.UserFrom(r.Context())
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if err := d.EmailFlows.SendVerification(r.Context(), user.ID); err != nil {
			d.Logger.Error("resend verification failed", "error", err, "user_id", user.ID)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":{"code":"internal","message":"could not send the email"}}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}),
)))
```

`SendVerification` sudah mengembalikan `nil` tanpa mengirim apa pun bila
`email_verified_at` terisi, jadi tidak perlu cabang tambahan.

- [ ] **Step 4: Jalankan test, pastikan lulus**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/server/ -run TestResendVerification -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add api/internal/server/server.go api/internal/server/server_test.go
git commit -m "feat: resend verification email"
```

---

### Task 17: Janitor for expired sessions and tokens

**Files:**
- Modify: `api/internal/db/queries/sessions.sql` (`DeleteExpiredSessions` → `:execrows`)
- Modify: `api/internal/db/queries/email_tokens.sql` (tambah `DeleteExpiredEmailTokens`)
- Create: `api/internal/janitor/janitor.go`
- Create: `api/internal/janitor/janitor_test.go`
- Modify: `api/cmd/shortie/main.go`

**Interfaces:**
- Consumes: `sqlcgen.Queries`
- Produces: `janitor.Sweep(ctx context.Context, q Querier) (Result, error)`; `janitor.Run(ctx context.Context, q Querier, logger *slog.Logger, interval time.Duration)`; `type Result struct { Sessions, Tokens int64 }`

- [ ] **Step 1: Tambah query sqlc**

Di `api/internal/db/queries/sessions.sql`, ubah:

```sql
-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions
WHERE expires_at < now();
```

Di `api/internal/db/queries/email_tokens.sql`, tambah:

```sql
-- name: DeleteExpiredEmailTokens :execrows
DELETE FROM email_tokens
WHERE expires_at < now() OR used_at IS NOT NULL;
```

Regenerate: `cd api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`
Expected: `DeleteExpiredSessions(ctx) (int64, error)` dan `DeleteExpiredEmailTokens(ctx) (int64, error)` ada di `internal/db/sqlcgen/`.

- [ ] **Step 2: Tulis test yang gagal**

`api/internal/janitor/janitor_test.go`:

```go
package janitor_test

import (
	"context"
	"testing"

	"github.com/diyoanggara/shortie/api/internal/db/dbtest"
	"github.com/diyoanggara/shortie/api/internal/janitor"
)

func TestSweepRemovesOnlyDeadRows(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)

	var userID int64
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ('sweep@shortie.test', 'x') RETURNING id`,
	).Scan(&userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("exec %q: %v", sql, err)
		}
	}

	exec(`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1, '\x01', now() - interval '1 hour')`, userID)
	exec(`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1, '\x02', now() + interval '1 hour')`, userID)
	exec(`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at) VALUES ($1, 'verify', '\x03', now() - interval '1 hour')`, userID)
	exec(`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at) VALUES ($1, 'verify', '\x04', now() + interval '1 hour')`, userID)
	exec(`INSERT INTO email_tokens (user_id, kind, token_hash, expires_at, used_at) VALUES ($1, 'reset', '\x05', now() + interval '1 hour', now())`, userID)

	got, err := janitor.Sweep(ctx, q)
	if err != nil {
		t.Fatalf("Sweep() error = %v", err)
	}
	if got.Sessions != 1 || got.Tokens != 2 {
		t.Fatalf("Sweep() = %+v, want Sessions 1 Tokens 2", got)
	}

	var sessions, tokens int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM sessions`).Scan(&sessions); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM email_tokens`).Scan(&tokens); err != nil {
		t.Fatalf("count tokens: %v", err)
	}
	if sessions != 1 || tokens != 1 {
		t.Fatalf("rows left = %d sessions, %d tokens, want 1 and 1", sessions, tokens)
	}

	// A second sweep on clean data must report zero and touch nothing.
	again, err := janitor.Sweep(ctx, q)
	if err != nil {
		t.Fatalf("second Sweep() error = %v", err)
	}
	if again.Sessions != 0 || again.Tokens != 0 {
		t.Fatalf("second Sweep() = %+v, want zeros", again)
	}
}
```

- [ ] **Step 3: Jalankan test, pastikan gagal**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/janitor/ -v`
Expected: FAIL, `package .../janitor is not in std` / undefined `janitor.Sweep`.

- [ ] **Step 4: Implementasi**

`api/internal/janitor/janitor.go`:

```go
// Package janitor deletes rows that already expired. It runs inside the web
// process because the free tier has no scheduler and one instance is a hard
// design invariant.
package janitor

import (
	"context"
	"log/slog"
	"time"
)

// Querier is the slice of sqlc the sweep needs.
type Querier interface {
	DeleteExpiredSessions(ctx context.Context) (int64, error)
	DeleteExpiredEmailTokens(ctx context.Context) (int64, error)
}

// Result reports how many rows each table lost.
type Result struct {
	Sessions int64
	Tokens   int64
}

// Sweep deletes expired sessions and expired or already used email tokens.
// Deletion is safe to repeat; a failure in one table does not stop the other.
func Sweep(ctx context.Context, q Querier) (Result, error) {
	var res Result
	sessions, errSessions := q.DeleteExpiredSessions(ctx)
	tokens, errTokens := q.DeleteExpiredEmailTokens(ctx)
	res.Sessions, res.Tokens = sessions, tokens
	if errSessions != nil {
		return res, errSessions
	}
	return res, errTokens
}

// Run sweeps once at boot and then every interval until ctx ends.
func Run(ctx context.Context, q Querier, logger *slog.Logger, interval time.Duration) {
	sweep := func() {
		res, err := Sweep(ctx, q)
		if err != nil {
			logger.Error("janitor sweep failed", "error", err)
			return
		}
		if res.Sessions > 0 || res.Tokens > 0 {
			logger.Info("janitor swept rows", "sessions", res.Sessions, "tokens", res.Tokens)
		}
	}

	sweep()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}
```

Di `api/cmd/shortie/main.go`, setelah `go recorder.Run(ctx, pool)`:

```go
go janitor.Run(ctx, q, logger, time.Hour)
```

- [ ] **Step 5: Jalankan test, pastikan lulus**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/janitor/ -race -v`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add api/internal/db/queries api/internal/db/sqlcgen api/internal/janitor api/cmd/shortie/main.go
git commit -m "feat: sweep expired sessions and email tokens"
```

---

### Task 18: Report dropped clicks

**Files:**
- Modify: `api/internal/analytics/recorder.go`
- Create: `api/internal/analytics/dropped_internal_test.go`

**Interfaces:**
- Consumes: `Recorder.Dropped() uint64`
- Produces: `logDropped(logger *slog.Logger, prev, cur uint64) uint64` (unexported, dipakai `Run`); log `clicks dropped` tiap jam bila naik, dan total akhir saat shutdown

- [ ] **Step 1: Tulis test yang gagal**

Buat file baru `api/internal/analytics/dropped_internal_test.go`. Paketnya
`analytics` (bukan `analytics_test`) supaya `logDropped` yang belum diekspor bisa
diuji:

```go
package analytics

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestLogDroppedOnlyWarnsOnIncrease(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	if got := logDropped(logger, 0, 5); got != 5 {
		t.Fatalf("logDropped() = %d, want 5", got)
	}
	if !strings.Contains(buf.String(), `"dropped":5`) {
		t.Fatalf("log = %q, want a dropped count of 5", buf.String())
	}

	buf.Reset()
	if got := logDropped(logger, 5, 5); got != 5 {
		t.Fatalf("logDropped() with no change = %d, want 5", got)
	}
	if buf.Len() != 0 {
		t.Fatalf("log = %q, want silence when nothing changed", buf.String())
	}
}
```

- [ ] **Step 2: Jalankan test, pastikan gagal**

Run: `cd api && go test ./internal/analytics/ -run TestLogDropped -v`
Expected: FAIL, undefined `logDropped`.

- [ ] **Step 3: Implementasi**

Di `api/internal/analytics/recorder.go`, tambah `reportInterval = time.Hour` ke blok
`const`, lalu:

```go
// logDropped reports a new drop total once, and returns it so the caller can
// remember what it already reported.
func logDropped(logger *slog.Logger, prev, cur uint64) uint64 {
	if cur <= prev {
		return prev
	}
	logger.Warn("clicks dropped", "dropped", cur-prev, "total", cur)
	return cur
}
```

Di `Run`, sebelum loop:

```go
report := time.NewTicker(reportInterval)
defer report.Stop()
lastDropped := r.Dropped()
```

Tambah case di `select`:

```go
case <-report.C:
	lastDropped = logDropped(slog.Default(), lastDropped, r.Dropped())
```

Dan di case `<-ctx.Done()`, setelah flush terakhir:

```go
if final := r.Dropped(); final > 0 {
	slog.Warn("clicks dropped at shutdown", "total", final)
}
```

- [ ] **Step 4: Jalankan test, pastikan lulus**

Run: `cd api && go test ./internal/analytics/ -race -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add api/internal/analytics
git commit -m "feat: report dropped clicks hourly and at shutdown"
```

---

## Verification

```bash
cd api && gofmt -l . && go vet ./... && \
TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' \
  go test -race -count=1 ./...
```

Expected: tidak ada file dari `gofmt -l`, vet bersih, semua paket `ok`.

Smoke manual: jalankan server, signup, `GET /api/v1/auth/me` dengan cookie
mengembalikan `email_verified:false`, `POST /api/v1/auth/verify/resend` 204,
permintaan keempat 429.

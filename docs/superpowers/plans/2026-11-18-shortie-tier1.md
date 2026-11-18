# Shortie Tingkat 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Membangun URL shortener publik dengan akun, dashboard, dan analytics klik, live di Render free tier dan dipakai orang selain pembuat.

**Architecture:** Satu binary Go yang melayani redirect, JSON API, dan halaman HTML server-rendered. Slug di-cache di memori proses, klik masuk buffered channel lalu ditulis batch oleh worker. Cloudflare di depan untuk geo dan proteksi header, Neon untuk Postgres, semua dalam satu instance.

**Tech Stack:** Go 1.27, `net/http` stdlib, pgx/v5, sqlc, goose, html/template, HTMX, Postgres 16, Docker, GitHub Actions, Render, Neon, Cloudflare.

**Spec:** `docs/superpowers/specs/2026-11-18-shortie-design.md`

## Global Constraints

- Go 1.27. Module path `github.com/diyoanggara/shortie/api`. Ganti bila handle GitHub berbeda.
- Postgres 16 atau lebih baru. Semua query lewat sqlc, semua migrasi lewat goose.
- Redirect selalu `302 Found` dengan `Cache-Control: no-store`.
- Satu instance produksi. Cache, rate limiter, dan buffer klik hidup di memori proses.
- IP mentah tidak pernah disimpan. Hanya `sha256(ip + ip_salt)`.
- Password memakai argon2id: time 1, memory 64 MB, threads 4, key 32 byte, salt 16 byte.
- Cookie sesi: nama `shortie_session`, `HttpOnly`, `Secure` saat produksi, `SameSite=Lax`, `Path=/`, umur 30 hari.
- Slug acak 7 karakter base62. Slug kustom 3 sampai 32 karakter, `[a-zA-Z0-9_-]`, disimpan huruf kecil.
- Slug terlarang: `api`, `admin`, `dashboard`, `login`, `signup`, `logout`, `report`, `health`, `static`, `favicon.ico`, `robots.txt`.
- Tautan pendek yang ditampilkan ke pengguna selalu dibentuk dari `BASE_URL` + slug.
- Rate limit per IP: buat link 10/menit, login 10/menit, signup 5/jam, report 5/jam.
- HTML memakai `html/template` dan header `Content-Security-Policy: default-src 'self'`.
- Tidak ada layanan berbayar. Tidak ada secret di repo. Semua lewat environment.
- CI wajib: `go vet`, `staticcheck`, `go test -race`, build Docker.

## Review Focus

1. **Destinasi jahat di dashboard.** Link dengan tujuan berisi `<script>` harus tampil sebagai teks, bukan jalan. Test di Task 9.
2. **Slug yang menabrak route.** Slug kustom `login` atau `api` harus ditolak, bukan menimpa halaman. Test di Task 7.
3. **Takedown yang tidak berlaku.** Link yang dinonaktifkan harus langsung 404 walau ada di cache. Test di Task 7 dan Task 3.
4. **IP palsu lewat header.** Tanpa `X-Origin-Secret` yang benar, `CF-Connecting-IP` harus diabaikan. Test di Task 6.
5. **Input ekstrem.** Destinasi 8 KB dan slug unicode harus ditolak dengan 400, bukan error 500. Test di Task 7.

---

## File Structure

```
api/
  go.mod
  cmd/shortie/main.go              # entrypoint server + dispatch subcommand admin
  internal/config/config.go        # baca env, validasi saat start
  internal/httpx/                  # helper HTTP, error envelope, middleware
  internal/db/db.go                # pool pgx, migrasi goose
  internal/db/migrations/*.sql     # skema
  internal/db/queries/*.sql        # query sqlc
  internal/db/sqlcgen/             # hasil generate sqlc
  internal/auth/                   # argon2id, sesi, service
  internal/links/                  # service, cache LRU, handler API
  internal/redirect/               # handler 302
  internal/analytics/              # recorder, worker, stats
  internal/abuse/                  # blocklist, report
  internal/mailer/                 # Resend + fake untuk test
  internal/web/                    # halaman HTML, template, CSS
  internal/admin/                  # perintah CLI
  sqlc.yaml
infra/
  Dockerfile
  render.yaml
  RUNBOOK.md
  scripts/measure.sh
.github/workflows/ci.yml
```

## Tasks

### Task 1: Skeleton, config, health, CI

**Files:**
- Create: `api/go.mod`, `api/cmd/shortie/main.go`, `api/internal/config/config.go`, `api/internal/httpx/httpx.go`, `api/internal/httpx/health.go`, `api/internal/config/config_test.go`, `api/internal/httpx/health_test.go`, `.github/workflows/ci.yml`, `infra/Dockerfile`, `infra/render.yaml`

**Interfaces:**
- Consumes: none
- Produces: `config.Load() (Config, error)`, `httpx.NewRouter(deps Deps) http.Handler`, `GET /health` mengembalikan `{"status":"ok","version":"<git sha>"}` tanpa menyentuh DB.

- [ ] **Step 1:** `git init` di root `shortie/`, buat `.gitignore` berisi `*.env`, `api/bin/`, `api/tmp/`.
- [ ] **Step 2:** Tulis `api/internal/httpx/health_test.go` dengan `TestHealthNoDB`: panggil handler langsung, harap status 200 dan body `{"status":"ok"`, dan handler tidak menerima parameter DB.
- [ ] **Step 3:** Jalankan `go test ./internal/httpx/ -run TestHealth -v`. Harap gagal karena paket belum ada.
- [ ] **Step 4:** Tulis `config.Load` yang membaca `PORT`, `BASE_URL`, `DATABASE_URL`, `ORIGIN_SECRET`, `IP_SALT`, `RESEND_API_KEY`, `FROM_EMAIL`, `MIGRATE_ON_START`. Gagal start bila `DATABASE_URL` atau `IP_SALT` kosong. Handler `/health` mengirim `Cache-Control: no-store`.
- [ ] **Step 5:** Tulis `main.go`: `http.Server` dengan `ReadHeaderTimeout: 5s`, `WriteTimeout: 10s`, `IdleTimeout: 60s`, graceful shutdown saat SIGINT, log `slog` JSON ke stdout.
- [ ] **Step 6:** Jalankan `go test ./... && go vet ./...`. Harap PASS.
- [ ] **Step 7:** Tulis `infra/Dockerfile` multi-stage (`golang:1.27` build, `gcr.io/distroless/static` runtime, salin CA certs) dan `infra/render.yaml` (`runtime: docker`, `plan: free`, `numInstances: 1`, health check `/health`).
- [ ] **Step 8:** Tulis `.github/workflows/ci.yml`: job test pada `ubuntu-latest` dengan service `postgres:16`, jalankan `go vet`, `staticcheck`, `go test -race ./...`. Job deploy terpisah, hanya `main`, memanggil `RENDER_DEPLOY_HOOK_URL`.
- [ ] **Step 9:** Commit: `chore: scaffold go service with health and ci`.

- [ ] **Step 10 (manual, butuh akun):** Buat Render web service dari repo, Neon database, Cloudflare DNS, dan monitor Better Stack tiap 5 menit ke `/health`. Set semua env. Verifikasi `curl -s https://<domain>/health`. Ini bukti milestone minggu 1.

### Task 2: Database, migrations, sqlc

**Files:**
- Create: `api/internal/db/db.go`, `api/internal/db/migrations/00001_init.sql`, `api/internal/db/queries/users.sql`, `api/internal/db/queries/links.sql`, `api/internal/db/queries/clicks.sql`, `api/internal/db/queries/reports.sql`, `api/sqlc.yaml`, `api/internal/db/db_test.go`

**Interfaces:**
- Consumes: `config.Config`
- Produces: `db.Open(ctx, url string) (*pgxpool.Pool, error)`, `db.Migrate(ctx, pool *pgxpool.Pool) error`, `db.New(pool) *sqlcgen.Queries`

- [ ] **Step 1:** Tulis `00001_init.sql` dengan tabel: `users`, `sessions`, `email_tokens`, `links`, `clicks`, `blocked_domains`, `link_reports`. Kolom sesuai spec bagian 7. Tambah index `links(user_id, created_at, id)`, `clicks(link_id, clicked_at)`, unique `links(slug)`.
- [ ] **Step 2:** Tulis `db_test.go` `TestMigrateAndInsertLink`: buka `TEST_DATABASE_URL`, migrasi, insert user dan link, baca kembali slug-nya. Skip dengan `t.Skip` bila env kosong.
- [ ] **Step 3:** Jalankan `TEST_DATABASE_URL=... go test ./internal/db/ -run TestMigrate -v`. Harap gagal karena belum ada kode.
- [ ] **Step 4:** Implementasi `Open` (pgxpool dengan `MaxConns: 5`), `Migrate` (goose dengan `embed.FS`), dan konfigurasi sqlc (`engine: postgresql`, `emit_interface: true`).
- [ ] **Step 5:** Tulis query minimal di `users.sql` dan `links.sql`, lalu generate: `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`.
- [ ] **Step 6:** Jalankan test. Harap PASS. Lalu `go vet ./...`.
- [ ] **Step 7:** Commit: `feat: add postgres schema and sqlc queries`.

### Task 3: Redirect, cache, 404

**Files:**
- Create: `api/internal/links/cache.go`, `api/internal/links/store.go`, `api/internal/redirect/handler.go`, `api/internal/links/cache_test.go`, `api/internal/redirect/handler_test.go`

**Interfaces:**
- Consumes: `db.Queries`, `config.Config`
- Produces: `links.NewCache(capacity int, ttl time.Duration) *Cache` dengan `Get(slug string) (Link, bool)`, `Set(slug string, l Link)`, `Delete(slug string)`. `redirect.New(store links.Store, cache *links.Cache) http.Handler`.

- [ ] **Step 1:** Tulis `TestCacheDeleteIsImmediate`: set slug, delete, `Get` harus miss walau TTL belum habis.
- [ ] **Step 2:** Tulis `TestRedirectReturns302NoStore`: slug aktif mengembalikan 302, `Location` benar, `Cache-Control: no-store`. Slug nonaktif dan slug tidak ada mengembalikan 404.
- [ ] **Step 3:** Jalankan dua test di atas. Harap gagal.
- [ ] **Step 4:** Implementasi `Cache` dengan map + `container/list` (LRU), mutex, TTL per entri. Implementasi `Store.Lookup(ctx, slug)` yang membaca DB hanya saat cache miss, dan tidak menyimpan link berstatus nonaktif.
- [ ] **Step 5:** Implementasi handler: normalisasi slug ke huruf kecil, tolak slug terlarang dengan 404, set header, redirect.
- [ ] **Step 6:** Jalankan `go test ./internal/links/ ./internal/redirect/ -v`. Harap PASS.
- [ ] **Step 7:** Commit: `feat: redirect with lru cache and no-store`.

### Task 4: Click ingestion worker

**Files:**
- Create: `api/internal/analytics/recorder.go`, `api/internal/analytics/worker.go`, `api/internal/analytics/recorder_test.go`

**Interfaces:**
- Consumes: `db.Queries`
- Produces: `analytics.NewRecorder(buffer int) *Recorder` dengan `Record(Event) bool` non-blocking dan `Dropped() uint64`. `(*Recorder).Run(ctx)` menulis batch tiap 2 detik atau 200 baris. `Event{LinkID int64, At time.Time, ReferrerHost, Country, DeviceClass string, IsBot bool}`.

- [ ] **Step 1:** Tulis `TestRecordNeverBlocksWhenFull`: buffer 2, worker tidak dijalankan, panggil `Record` 5 kali. Harap 2 pertama `true`, sisanya `false`, `Dropped()` bernilai 3, dan total waktu di bawah 10 ms.
- [ ] **Step 2:** Tulis `TestWorkerFlushesBatch`: worker jalan, kirim 3 event, tunggu 3 detik, verifikasi 3 baris di tabel `clicks`.
- [ ] **Step 3:** Jalankan test. Harap gagal.
- [ ] **Step 4:** Implementasi channel buffered plus `select` dengan `default` untuk drop. Worker mengumpulkan sampai batch penuh atau ticker, memakai `pgx.Batch` dalam satu transaksi, dan menghitung ulang `links.click_count` lewat `UPDATE ... SET click_count = click_count + n`.
- [ ] **Step 5:** Pasang pemanggilan `Record` di handler redirect, setelah header dikirim, dengan `LinkID` dari cache.
- [ ] **Step 6:** Jalankan `go test ./internal/analytics/ -v -race`. Harap PASS.
- [ ] **Step 7:** Commit: `feat: non-blocking click ingestion worker`.

### Task 5: Password, sessions, auth endpoints

**Files:**
- Create: `api/internal/auth/password.go`, `api/internal/auth/session.go`, `api/internal/auth/service.go`, `api/internal/auth/handler.go`, `api/internal/auth/password_test.go`, `api/internal/auth/service_test.go`

**Interfaces:**
- Consumes: `db.Queries`, `config.Config`
- Produces: `auth.HashPassword(pw string) (string, error)`, `auth.VerifyPassword(encoded, pw string) bool`, `auth.NewService(q *sqlcgen.Queries, now func() time.Time) *Service` dengan `Signup`, `Login`, `Logout`, `UserFromToken`. `auth.NewHandler(svc *Service, cfg config.Config) http.Handler` melayani `POST /api/v1/auth/{signup,login,logout}`.

- [ ] **Step 1:** Tulis `TestArgon2idRoundTrip`: hash lalu verify benar, verify password salah gagal, dua hash password sama menghasilkan string berbeda.
- [ ] **Step 2:** Tulis `TestSignupRejectsDuplicateEmail` (409) dan `TestLoginSetsCookieThenLogoutInvalidates` (cookie `shortie_session` terpasang, setelah logout token tidak lagi valid).
- [ ] **Step 3:** Jalankan test. Harap gagal.
- [ ] **Step 4:** Implementasi hash dengan format `$argon2id$v=19$m=65536,t=1,p=4$<salt>$<key>`. Session token 32 byte acak base64url, disimpan sebagai `sha256` di DB, umur 30 hari.
- [ ] **Step 5:** Implementasi endpoint. Signup membuat user tanpa verifikasi (soft gate), login membandingkan hash dengan waktu konstan, logout menghapus baris sesi.
- [ ] **Step 6:** Jalankan `go test ./internal/auth/ -race -v`. Harap PASS.
- [ ] **Step 7:** Commit: `feat: signup login logout with argon2id sessions`.

### Task 6: Middleware (IP asli, Origin, rate limit, auth)

**Files:**
- Create: `api/internal/httpx/middleware.go`, `api/internal/httpx/ratelimit.go`, `api/internal/httpx/middleware_test.go`

**Interfaces:**
- Consumes: `auth.Service`, `config.Config`
- Produces: `httpx.RealIP(cfg)`, `httpx.RequireOrigin(cfg)`, `httpx.RateLimit(r *Ratings)` yang membungkus `http.Handler`, `httpx.RequireUser(svc *auth.Service)`. Semua mengembalikan `http.Handler`.

- [ ] **Step 1:** Tulis `TestRealIPIgnoresSpoofedHeader`: `ORIGIN_SECRET=rahasia`, request tanpa header `X-Origin-Secret` harus 403 dan `RemoteAddr` dipakai. Request dengan secret benar memakai `CF-Connecting-IP`.
- [ ] **Step 2:** Tulis `TestRequireOriginBlocksCrossSite`: `POST` dengan `Origin` domain lain harus 403, `Origin` sama harus lolos, `GET` tanpa `Origin` harus lolos.
- [ ] **Step 3:** Tulis `TestRateLimitTenPerMinute`: panggilan ke-11 dalam semenit harus 429 dengan header `Retry-After`.
- [ ] **Step 4:** Jalankan test. Harap gagal.
- [ ] **Step 5:** Implementasi token bucket per `ip_hash` dengan pembersihan entri setiap 10 menit. Implementasi pemeriksaan `Origin` dan `Sec-Fetch-Site` untuk metode selain GET/HEAD.
- [ ] **Step 6:** Jalankan `go test ./internal/httpx/ -race -v`. Harap PASS.
- [ ] **Step 7:** Commit: `feat: trusted ip origin check and rate limiting`.

### Task 7: Link CRUD API

**Files:**
- Create: `api/internal/links/service.go`, `api/internal/links/handler.go`, `api/internal/links/service_test.go`, `api/internal/links/handler_test.go`
- Modify: `api/internal/db/queries/links.sql`

**Interfaces:**
- Consumes: `db.Queries`, `links.Cache`, `HostBlocker` (interface lokal `Blocked(ctx, host string) (bool, error)`; implementasi nyata dipasang di Task 10, sebelum itu pakai noop)
- Produces: `links.Service` dengan `Create(ctx, userID int64, in CreateInput) (Link, error)`, `List(ctx, userID, cursor, q) ([]Link, string, error)`, `Update(ctx, userID, id int64, in UpdateInput) error`, `Delete(ctx, userID, id int64) error`, `Disable(ctx, slug string) error`. Error sentinel: `ErrSlugTaken`, `ErrInvalidURL`, `ErrReservedSlug`, `ErrNotFound`.

- [ ] **Step 1:** Tulis `TestCreateRejectsReservedSlug` (`slug=login` menghasilkan `ErrReservedSlug`).
- [ ] **Step 2:** Tulis `TestCreateRejectsNonHTTPAndOversized` (`javascript:alert(1)` dan tujuan 8192 byte menghasilkan `ErrInvalidURL`).
- [ ] **Step 3:** Tulis `TestCreateRetriesRandomSlugCollision`: sisipkan link dengan slug hasil generator pertama, lalu create random harus sukses dengan slug berbeda setelah maksimal 5 percobaan.
- [ ] **Step 4:** Tulis `TestDisableEvictsCacheImmediately`: isi cache, panggil `Disable`, `cache.Get` harus miss.
- [ ] **Step 5:** Jalankan test. Harap gagal.
- [ ] **Step 6:** Implementasi validasi: skema `http`/`https` saja, panjang ≤ 2048, host tidak ada di `blocked_domains`, slug kustom dicocokkan regex `^[a-z0-9_-]{3,32}$` setelah lowercase.
- [ ] **Step 7:** Implementasi handler JSON: `POST`, `GET`, `PATCH`, `DELETE /api/v1/links`, dengan envelope error `{"error":{"code":"...","message":"..."}}` dan cursor pagination `(created_at, id)`.
- [ ] **Step 8:** Jalankan `go test ./internal/links/ -race -v`. Harap PASS.
- [ ] **Step 9:** Commit: `feat: link crud with validation and cache eviction`.

### Task 8: Stats API

**Files:**
- Create: `api/internal/analytics/stats.go`, `api/internal/analytics/stats_test.go`, `api/internal/db/queries/stats.sql`

**Interfaces:**
- Consumes: `db.Queries`
- Produces: `analytics.Stats(ctx, linkID int64, from, to time.Time) (StatsResult, error)` dengan `StatsResult{Total int64, ClicksByDay []DayCount, TopReferrers []NamedCount, Countries []NamedCount, Devices []NamedCount, Bots int64}`.

- [ ] **Step 1:** Tulis `TestStatsExcludesBotsFromTotals` dan `TestStatsBucketsByDayInUTC`: seed klik lintas tengah malam UTC, verifikasi dua bucket.
- [ ] **Step 2:** Jalankan test. Harap gagal.
- [ ] **Step 3:** Implementasi query agregat dengan `date_trunc('day', clicked_at AT TIME ZONE 'UTC')`, filter `is_bot = false`, `limit 5` untuk referrer, negara, device.
- [ ] **Step 4:** Implementasi handler `GET /api/v1/links/{id}/stats?range=7d|30d`, validasi kepemilikan link, default `7d`.
- [ ] **Step 5:** Jalankan `go test ./internal/analytics/ -race -v`. Harap PASS.
- [ ] **Step 6:** Commit: `feat: click stats aggregation endpoint`.

### Task 9: Web pages and templates

**Files:**
- Create: `api/internal/web/pages.go`, `api/internal/web/templates/layout.html`, `landing.html`, `login.html`, `signup.html`, `dashboard.html`, `stats.html`, `404.html`, `api/internal/web/static/app.css`, `api/internal/web/pages_test.go`

**Interfaces:**
- Consumes: `links.Service`, `auth.Service`, `analytics`
- Produces: `web.New(deps Deps) http.Handler` melayani `/`, `/login`, `/signup`, `/dashboard`, `/links/{slug}`, `/dashboard/links` (fragmen HTMX). Template di-`embed` dengan `embed.FS`.

- [ ] **Step 1:** Tulis `TestDashboardEscapesDestination`: link dengan tujuan `https://x.test/<script>alert(1)</script>` harus muncul sebagai `&lt;script&gt;` di HTML.
- [ ] **Step 2:** Tulis `TestDashboardEmptyState`: user tanpa link menampilkan teks empty state, bukan tabel kosong tanpa keterangan.
- [ ] **Step 3:** Jalankan test. Harap gagal.
- [ ] **Step 4:** Buat template dengan `html/template`, layout tunggal, form create memakai `hx-post="/dashboard/links"` dan target `#link-list`. Semua form memakai POST dan dilindungi middleware Origin. Halaman stats memakai `analytics.Stats` untuk grafik per hari serta tabel referrer, negara, dan device. Bila `email_verified_at` kosong, dashboard menampilkan banner verifikasi.
- [ ] **Step 5:** Tulis CSS tulis tangan di `app.css` (tanpa Node, tanpa CDN). Palet dan tipografi ditentukan lebih dulu bersama pemilik produk.
- [ ] **Step 6:** Tambah header `Content-Security-Policy: default-src 'self'`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`.
- [ ] **Step 7:** Jalankan test dan cek manual di browser: signup, login, buat link, buka short link, lihat dashboard.
- [ ] **Step 8:** Commit: `feat: server rendered dashboard and stats pages`.

### Task 10: Abuse handling

**Files:**
- Create: `api/internal/abuse/blocklist.go`, `api/internal/abuse/handler.go`, `api/internal/abuse/blocklist_test.go`
- Create: `api/internal/db/migrations/00002_seed_blocked_domains.sql`

**Interfaces:**
- Consumes: `db.Queries`
- Produces: `abuse.NewBlocklist(q *sqlcgen.Queries, refresh time.Duration) *Blocklist` dengan `Blocked(ctx, host string) (bool, error)`. `abuse.NewHandler(...)` melayani `GET /report` dan `POST /api/v1/report`.

- [ ] **Step 1:** Tulis `TestBlocklistMatchesSubdomain`: domain `evil.test` di blocklist harus memblokir `sub.evil.test`, bukan `notevil.test`.
- [ ] **Step 2:** Tulis `TestReportStoresAndReturns202`: laporan valid tersimpan, slug tidak dikenal menghasilkan 404.
- [ ] **Step 3:** Jalankan test. Harap gagal.
- [ ] **Step 4:** Implementasi cache blocklist in-memory, refresh tiap 5 menit, pencocokan suffix pada label domain.
- [ ] **Step 5:** Implementasi halaman report sederhana dan endpoint yang menyimpan `reporter_email`, `reason`, lalu rate limit 5/jam per IP.
- [ ] **Step 6:** Jalankan test. Harap PASS.
- [ ] **Step 7:** Commit: `feat: blocklist and abuse report flow`.

### Task 11: Admin CLI

**Files:**
- Create: `api/internal/admin/admin.go`, `api/internal/admin/admin_test.go`
- Modify: `api/cmd/shortie/main.go`

**Interfaces:**
- Consumes: `db`, `links.Service`
- Produces: `admin.Run(ctx, args []string, deps Deps) error` dengan subcommand `disable <slug>`, `reports`, `reconcile <slug>`. `main.go` mendispatch bila `os.Args[1] == "admin"`.

- [ ] **Step 1:** Tulis `TestAdminDisableSetsDisabledAtAndEvicts`: setelah `admin disable promo`, lookup slug menghasilkan 404 dan kolom `disabled_at` terisi.
- [ ] **Step 2:** Jalankan test. Harap gagal.
- [ ] **Step 3:** Implementasi subcommand memakai `DATABASE_URL` dari env, tanpa route HTTP baru.
- [ ] **Step 4:** `reconcile` menghitung ulang `links.click_count` dari tabel `clicks` untuk satu slug.
- [ ] **Step 5:** Jalankan `go test ./internal/admin/ -v`. Harap PASS.
- [ ] **Step 6:** Dokumentasikan perintah di `infra/RUNBOOK.md` beserta contoh `DATABASE_URL=... go run ./cmd/shortie admin disable promo`.
- [ ] **Step 7:** Commit: `feat: admin cli for takedown and reconciliation`.

### Task 12: Email verification and password reset

**Files:**
- Create: `api/internal/mailer/mailer.go`, `api/internal/mailer/resend.go`, `api/internal/mailer/fake.go`, `api/internal/auth/email_flow.go`, `api/internal/auth/email_flow_test.go`

**Interfaces:**
- Consumes: `auth.Service`, `db.Queries`
- Produces: `mailer.Mailer` interface dengan `Send(ctx, to, subject, html string) error`. `auth.EmailFlows` dengan `SendVerification(ctx, userID)`, `Verify(ctx, token string) error`, `SendReset(ctx, email string) error`, `ResetPassword(ctx, token, newPassword string) error`.

- [ ] **Step 1:** Tulis `TestVerifyTokenSingleUse` dan `TestResetTokenExpiresAfterOneHour` memakai `mailer.Fake` yang menyimpan pesan terakhir.
- [ ] **Step 2:** Jalankan test. Harap gagal.
- [ ] **Step 3:** Implementasi token acak 32 byte, disimpan sebagai hash di `email_tokens` dengan `kind` (`verify`, `reset`) dan `expires_at`. Verifikasi menandai `used_at` dan mengisi `email_verified_at`.
- [ ] **Step 4:** Implementasi klien Resend lewat HTTP POST ke `https://api.resend.com/emails`, timeout 5 detik. Bila `RESEND_API_KEY` kosong, pakai `mailer.Log` yang hanya menulis ke log (untuk dev).
- [ ] **Step 5:** Tambah route `GET /api/v1/auth/verify` dan `POST /api/v1/auth/password/reset{,/confirm}`.
- [ ] **Step 6:** Jalankan test. Harap PASS.
- [ ] **Step 7:** Commit: `feat: email verification and password reset`.

### Task 13: Logging, deployment, runbook

**Files:**
- Modify: `api/cmd/shortie/main.go`, `infra/Dockerfile`
- Create: `api/internal/httpx/logging.go`, `api/internal/httpx/logging_test.go`, `infra/RUNBOOK.md`

**Interfaces:**
- Consumes: all
- Produces: `httpx.RequestID` dan `httpx.AccessLog(logger *slog.Logger)` middleware. Setiap request punya `X-Request-Id`, log berisi method, path, status, durasi, `ip_hash`.

- [ ] **Step 1:** Tulis `TestAccessLogIncludesRequestID`: request tanpa header mendapat `X-Request-Id` baru, log memuat id yang sama.
- [ ] **Step 2:** Jalankan test. Harap gagal.
- [ ] **Step 3:** Implementasi middleware dan pasang `MIGRATE_ON_START` agar migrasi hanya jalan saat env bernilai `true`.
- [ ] **Step 4:** Tulis `RUNBOOK.md`: cara rotate `IP_SALT`, cara takedown, cara cek dropped clicks, cara rollback lewat Render deploy sebelumnya.
- [ ] **Step 5:** Jalankan `go test ./... -race` dan build image lokal: `docker build -f infra/Dockerfile -t shortie:local .`.
- [ ] **Step 6:** Deploy ke Render. Verifikasi `/health`, redirect, dan satu signup dari HP.
- [ ] **Step 7:** Commit: `feat: request logging and operational runbook`.

### Task 14: Measurement, README, evidence

**Files:**
- Create: `infra/scripts/measure.sh`, `README.md`
- Modify: `docs/superpowers/specs/2026-11-18-shortie-design.md` (isi angka hasil ukur)

**Interfaces:**
- Consumes: live deployment
- Produces: `measure.sh` yang mencetak p50/p95 warm dan durasi cold start.

- [ ] **Step 1:** Tulis `measure.sh`: 20 request berurutan dengan `curl -w '%{time_total}'` ke short link yang sudah hangat, cetak p50 dan p95. Mode `--cold` menunggu 16 menit idle lalu mengukur satu request.
- [ ] **Step 2:** Jalankan `--warm` dari luar Indonesia (atau lewat Cloudflare). Catat angka.
- [ ] **Step 3:** Jalankan `--cold`. Catat angka.
- [ ] **Step 4:** Tulis `README.md`: URL live, arsitektur (diagram teks), keputusan teknis dan alasannya, cara menjalankan lokal, hasil ukur warm dan cold, dan bagian "bukti" berisi jumlah pengguna dan klik nyata. Tanpa angka karangan; kosongkan bila belum ada.
- [ ] **Step 5:** Tambah screenshot dashboard asli setelah ada minimal 100 klik. Jangan pakai data contoh.
- [ ] **Step 6:** Update bagian Acceptance di spec dengan angka terukur.
- [ ] **Step 7:** Commit: `docs: add readme with measured latency and evidence`.

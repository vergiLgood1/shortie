# Shortie: Desain Produk dan Teknis

Tanggal: 2026-11-18
Status: draf, menunggu persetujuan

## 1. Intent

Shortie adalah URL shortener publik dengan akun, dashboard, dan analytics klik. Tujuannya portofolio junior developer: memperlihatkan kemampuan membangun dan **mengoperasikan** aplikasi yang benar-benar hidup dan dipakai orang lain, bukan demo yang hanya jalan di laptop.

Ukuran keberhasilan bukan jumlah fitur, tapi bukti:

- URL publik dengan TLS valid dan domain sendiri.
- Ada pengguna selain pembuat, dengan link yang masih aktif saat rekruter membuka repo.
- Angka klik di dashboard berasal dari trafik nyata.
- Repo punya CI hijau, test, dan riwayat commit yang menunjukkan progres.

## 2. Goals

1. Siapapun bisa mendaftar, membuat short link, dan mengelola linknya.
2. Redirect cepat dan andal. Pencatatan analytics tidak memperlambat redirect.
3. Dashboard menampilkan daftar link dan statistik klik per link.
4. Aplikasi live, selalu bangun, dan termonitor.
5. Biaya mendekati nol: domain sekitar $10/tahun, sisanya free tier.

## 3. Non-goals (Tingkat 1)

Sengaja tidak dibangun sekarang, dicatat agar tidak menyusup ke scope:

- Tim, kolaborasi, role, dan billing.
- Branded domain per pengguna.
- Link-in-bio, halaman profil publik.
- API key publik dan webhook.
- QR code, tag, expiry, password link (kandidat Tingkat 2).
- Analytics mendalam: kota, browser, OS, funnel.
- Aplikasi mobile dan ekstensi browser.
- Multi-region, Redis, message broker, Kubernetes.

## 4. Anti-goals

Kondisi yang membuat project ini gagal walaupun secara teknis jalan:

- Fitur setengah jadi yang menumpuk, sementara aplikasi tidak pernah live.
- Screenshot dashboard berisi data palsu.
- Klik pertama yang gagal total setelah idle. Tidur singkat yang pulih sendiri masih diterima, gagal tidak.
- Menyimpan IP mentah pengguna.
- Redirect 301 yang membuat analytics salah dan perubahan tujuan tidak berlaku.

## 5. Constraints

- Solo, junior, paruh waktu. Asumsi kerja 10 jam/minggu, sekitar 4 minggu sampai live dan 2 minggu tambahan untuk pemakaian nyata. Angka ini boleh dikoreksi.
- Go 1.27 sudah terpasang. Monorepo: `api/`, `web/`, `infra/`.
- Tanpa tim desain. Identitas visual ditentukan sendiri sebelum UI dibangun.
- Anggaran: domain saja, sekitar $10/tahun. Hosting, database, dan monitoring wajib free tier. Tidak ada tagihan bulanan.

## 6. Approaches yang dipertimbangkan

**A. Live-first (dipilih).** Redirect core, auth, CRUD link, analytics dasar, dashboard. Deploy sejak minggu pertama. Cepat mencapai status live, lalu fitur ditambah di atas yang sudah jalan.

**B. Engineered.** Sama seperti A plus Redis cache, worker queue, expiry, QR, API key. Sinyal rekayasa lebih kuat, tapi risiko besar belum selesai dan tidak pernah live. Repo setengah jadi merusak tujuan utama.

**C. API-first.** Shortener sebagai API publik ber-OpenAPI. Menunjukkan desain API, tapi "berguna bagi orang lain" sulit dibuktikan karena penggunanya developer dan jumlahnya sedikit.

A dipilih karena tujuan eksplisit adalah aplikasi nyata yang dipakai orang. Cache dan worker tetap mungkin menyusul sebagai riwayat commit, bukan syarat awal.

## 7. Keputusan teknis

Keputusan di bawah ini adalah panggilan perancang, bukan permintaan eksplisit. Semuanya boleh dikoreksi.

### Stack

| Bagian | Pilihan | Alasan |
|---|---|---|
| HTTP | `net/http` stdlib dengan pola routing Go 1.22+ | Tanpa dependensi router, memperlihatkan Go modern |
| DB | PostgreSQL + `pgx/v5` + `sqlc` | SQL eksplisit, tipe aman, mudah dibaca rekruter |
| Migrasi | `goose`, dijalankan saat start | Satu langkah deploy, tidak ada langkah manual |
| Auth | Email + password (argon2id), sesi opaque di cookie httpOnly | Tanpa JWT, menghilangkan seluruh kelas bug signature |
| Email | Resend (free tier) untuk verifikasi dan reset password | Diperlukan agar pendaftaran publik nyata, bukan mainan |
| UI | Template `html/template` + HTMX + CSS tulis tangan, di-`embed` ke binary | Satu deploy, tanpa toolchain Node, halaman tetap ringan |
| Interaksi form | Cookie `SameSite=Lax` + pemeriksaan `Origin`/`Sec-Fetch-Site` | Cukup untuk CSRF pada form, tanpa token state ganda |
| Cache slug | LRU in-process, TTL 60 detik | Menghindari query DB di jalur redirect tanpa menambah Redis |
| Rate limit | Token bucket in-process per IP | Cukup untuk satu instance, batasnya didokumentasikan |
| Hosting | Render free web service, Dockerfile Go, 1 instance | Gratis tanpa kartu, dan bisa dijaga bangun di dalam kuota 750 jam/bulan |
| CDN dan DNS | Cloudflare free, proxy aktif | `CF-IPCountry` untuk analytics, header rahasia ke origin, DNS dan TLS dalam satu tempat |
| DB host | Neon Postgres free tier | Autosuspend sekitar 5 menit, wake di bawah 1 detik, tertutup cache |
| Monitor | Better Stack free, cek `/health` tiap 5 menit | Menjaga instance tetap bangun sekaligus jadi bukti uptime |
| CI | GitHub Actions: vet, staticcheck, test dengan service Postgres, build, deploy lewat deploy hook | Deploy hanya dari CI, tidak dari laptop |

### Topologi produksi

```
pengguna -> Cloudflare (proxy, TLS) -> Render (Go, 1 instance) -> Neon Postgres
                                             |
                                             +- LRU slug cache
                                             +- worker klik (in-process)
```

- Cloudflare mengirim `CF-Connecting-IP` dan header `X-Origin-Secret`. Origin menolak semua request tanpa secret itu, jadi IP tidak bisa dipalsukan lewat `X-Forwarded-For`.
- Render free tidur setelah 15 menit idle. Monitor 5 menit membuatnya praktis selalu bangun, masih di dalam kuota 750 jam/bulan (bulan terpanjang 744 jam).
- Satu instance adalah invarian keras, bukan saran. Cache, rate limiter, dan buffer klik hidup di memori proses.
- Migrasi goose hanya jalan bila `MIGRATE_ON_START=true`, dan flag itu hanya dipakai saat deploy, tidak di runtime normal.
- `/health` tidak menyentuh DB dan dikirim dengan `Cache-Control: no-store`. Redirect 302 juga `no-store` supaya CF dan browser tidak menyimpannya.
- Perintah admin dijalankan dari laptop dengan `DATABASE_URL` produksi: `go run ./cmd/shortie admin disable <slug>`. Tanpa route admin, tanpa SSH, tanpa permukaan serangan baru.
- Kalau Render mengubah kebijakan spin-down, pindah ke Cloud Run tanpa mengubah kode. Cold start Go di sana sekitar 1 sampai 2 detik.

### Perilaku redirect

- Selalu `302 Found`, tidak pernah `301`. Analytics tetap akurat dan pemilik bisa mengubah tujuan.
- Respons redirect dikirim dengan `Cache-Control: no-store` supaya tidak tersimpan di Cloudflare maupun browser.
- Resolusi slug: cache LRU, lalu DB. Link nonaktif atau tidak ada mengembalikan halaman 404 milik sendiri.
- Setiap PATCH, DELETE, dan disable menghapus entri cache slug secara sinkron. TTL 60 detik hanya jaring pengaman, bukan andalan.
- Pencatatan klik masuk ke buffered channel, ditulis batch oleh worker. Bila buffer penuh, klik dibuang dan dihitung di metrik `clicks_dropped`. Redirect tidak pernah menunggu DB.

### Analytics Tingkat 1

Field yang disimpan per klik: `link_id`, `clicked_at`, `referrer_host`, `country`, `device_class`, `is_bot`.

- `country` diambil dari header `CF-IPCountry` yang dikirim Cloudflare. Tidak ada lookup IP. IP pengguna tidak disimpan; hanya hash dengan salt untuk rate limit.
- `device_class` dari user-agent sederhana: mobile, desktop, bot.
- Klik bot tetap dicatat dengan `is_bot = true` dan dikecualikan dari tampilan default.

### Abuse

Shortener publik akan dipakai untuk phishing. Tingkat 1:

- Hanya menerima skema `http` dan `https`.
- Daftar blokir domain statis di DB, dicek saat pembuatan link.
- Halaman `/report` untuk melaporkan link, masuk ke tabel `link_reports`.
- Penonaktifan manual lewat CLI dari laptop: `go run ./cmd/shortie admin disable <slug>`, ditambah `admin reports` untuk melihat laporan masuk.

### Aturan auth

- Verifikasi email bersifat lunak. Pengguna bisa login dan membuat link sebelum verifikasi; yang muncul hanya banner pengingat.
- Alasan: milestone minggu 2 tidak boleh bergantung pada deliverability email.
- Verifikasi tetap wajib untuk reset password lewat email, dan DNS Resend disiapkan di minggu 1.

Web Risk API dan pengecekan otomatis menyusul di Tingkat 2.

### Model data

```sql
users(id, email citext unique, password_hash, email_verified_at, created_at)
sessions(id, user_id, token_hash, expires_at, last_seen_at, ip_hash)
links(id, user_id, slug citext unique, destination, title, created_at, updated_at, disabled_at, click_count)
clicks(id, link_id, clicked_at, referrer_host, country, device_class, is_bot)
blocked_domains(id, domain, reason, created_at)
link_reports(id, link_id, reporter_email, reason, created_at, resolved_at)
```

`click_count` didenormalisasi di `links` agar daftar link tidak perlu agregasi. Sumber kebenaran tetap tabel `clicks`, dan job rekonsiliasi dijalankan manual bila perlu.

### Endpoint

```
GET    /{slug}                      redirect 302
GET    /                            halaman depan
GET    /signup  /login  /dashboard  /links/{slug}/stats
POST   /api/v1/auth/signup
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
GET    /api/v1/auth/verify?token=
POST   /api/v1/auth/password/reset
POST   /api/v1/auth/password/reset/confirm
GET    /api/v1/links?cursor=&q=
POST   /api/v1/links
PATCH  /api/v1/links/{id}
DELETE /api/v1/links/{id}
GET    /api/v1/links/{id}/stats?range=7d|30d
POST   /api/v1/report
GET    /health
```

Bentuk respons API: JSON dengan error `{"error": {"code": "...", "message": "..."}}`. Pagination cursor berbasis `(created_at, id)`.

## 8. Milestone

| Minggu | Isi | Bukti |
|---|---|---|
| 1 | Skeleton, DB, migrasi, `/health`, Docker, CI, deploy Render, DNS Cloudflare, monitor 5 menit | URL live dengan TLS, CI hijau |
| 2 | Auth lengkap, CRUD link, redirect, pencatatan klik | Bisa daftar dan membuat link dari HP |
| 3 | Dashboard, halaman stats, rate limit, blocklist, halaman report | Dashboard berisi data klik nyata |
| 4 | Test, README, monitor uptime, domain, ajak pengguna | 3 pengguna selain pembuat, 100+ klik |

## 9. Acceptance

- URL publik, TLS valid, domain pendek milik sendiri.
- Redirect p95 warm di bawah 100 ms, diukur dari luar Indonesia.
- Cold start dilaporkan terpisah di README: wake DB di bawah 1,5 detik, spin-up penuh platform di bawah 60 detik. Angka buruk tidak disembunyikan.
- Minimal 3 akun selain pembuat dan 100 klik nyata.
- CI hijau, `go vet` dan `staticcheck` bersih, test integrasi memakai Postgres asli.
- Tidak ada secret di repo. Semua lewat environment.
- Dashboard tidak menampilkan data contoh atau angka palsu.
- Uptime monitor punya riwayat minimal 30 hari saat repo dilihat rekruter. Spin-down platform free tier, bila terjadi, dicatat apa adanya di README.

## 10. Yang diserahkan ke builder

- Sistem visual: palet, tipografi, dan karakter halaman. Wajib ditentukan sebelum UI dibangun.
- Copy halaman.
- Cara render grafik klik per hari (SVG server-side atau pustaka kecil).
- Panjang slug acak dan aturan validasi slug kustom.
- Struktur test dan jumlah cakupan.
- Detail pagination dan pencarian.

## 11. Risiko

| Risiko | Mitigasi |
|---|---|
| Cold start DB Neon | Cache slug, `/health` tanpa DB, ukur dan laporkan p95 warm serta cold terpisah |
| Render mengubah kebijakan spin-down | Pindah ke Cloud Run, kode tidak berubah |
| Kuota 750 jam Render terlampaui | Satu instance saja, monitor 5 menit, cek pemakaian bulanan |
| Scope creep ke Tingkat 2 | Non-goals ditulis dan dipakai sebagai penolakan |
| Abuse phishing | Blocklist, halaman report, penonaktifan manual |
| Analytics tidak akurat karena bot | Tandai `is_bot`, sembunyikan dari tampilan default |
| Setup DNS dan TLS memakan waktu | Diselesaikan di minggu 1, bukan di akhir |
| Waktu habis sebelum live | Deploy skeleton di hari ke-3, fitur menyusul |

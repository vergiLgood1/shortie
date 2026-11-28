# Shortie web: fondasi, auth, dan links

Tanggal: 2026-11-28
Status: usul
Cakupan: item 1-3 dari daftar halaman

## Intent

Dashboard Next.js masih berupa template. Isinya nav ke halaman yang tidak ada
(`Documents`, `Data Library`, `Reports`, `Word Assistant`), KPI palsu, user
`shadcn / m@example.com`, dan tabel data contoh. Tidak satu pun terhubung ke API
Go.

Dokumen ini menetapkan cara menghubungkan keduanya untuk tiga item pertama:
fondasi transport dan shell, halaman auth, dan halaman links. Dashboard yang
sudah ada dipertahankan bentuknya, tapi diisi data nyata dari endpoint baru.

## Goals

1. **Fondasi.** Satu jalur transport browser ke Go, guard sesi di server, app
   shell dengan nav ke route nyata, dan penghapusan seluruh placeholder.
2. **Auth.** `/login`, `/signup`, `/forgot-password`, `/reset-password`,
   `/verify-email`, logout, dan banner email belum terverifikasi.
3. **Links.** Daftar dengan pencarian dan cursor, buat, ubah, hapus.
4. **Dashboard nyata.** Empat kartu, area chart, pie chart, bar chart, dan tabel
   link terbaru, semuanya diisi `GET /api/overview`.
5. **Tiga endpoint baru di Go.** Lihat bagian Kontrak API.

## Non-goals

- Halaman stats per link dan settings akun.
- Landing publik lengkap, halaman error kustom, dan form report abuse di Next.
- CAPTCHA/Turnstile. Menunggu kunci Cloudflare.
- Analitik unik per pengunjung. Tabel `clicks` tidak menyimpan identitas
  pengunjung, jadi metrik "unique visitors" tidak akan dibuat.

## Daftar halaman

| # | Route | Cakupan | Keterangan |
|---|---|---|---|
| 1 | `/` | 1 | Landing minimal, jujur, dua CTA |
| 2 | `/login` | 2 | Form email + password |
| 3 | `/signup` | 2 | Form email + password, auto-login |
| 4 | `/forgot-password` | 2 | Kirim tautan reset |
| 5 | `/reset-password` | 2 | Form password baru, token dari email |
| 6 | `/verify-email` | 2 | Hasil verifikasi, token dari email |
| 7 | `/dashboard` | 1 | Kartu, area chart, tabel link terbaru, pie, bar |
| 8 | `/dashboard/links` | 3 | Daftar, cari, buat, ubah, hapus |
| 9 | `/dashboard/analytics` | 4 | Perlu endpoint agregat lanjutan |
| 10 | `/dashboard/settings` | 4 | Email, password, hapus akun |
| 11 | `/report` | - | Sudah ada di Go, dipakai apa adanya |

Nav sidebar boleh memuat Analytics dan Settings walau halamannya belum ada.
Keduanya tujuan yang sudah pasti, dan item tanpa tujuan nyata tetap dilarang.

## Approaches: bentuk aplikasi

**A. Hybrid: RSC untuk baca, fetch same-origin untuk tulis (dipilih).**
Halaman dan layout adalah Server Component. Cookie diteruskan ke Go saat render,
jadi guard sesi dan data awal terjadi di server tanpa flash. Form dan aksi link
memakai `fetch` ke `/api/*` yang diteruskan BFF, sehingga `Set-Cookie` dan
`Origin` ditangani browser dan middleware Go.

**B. Client SPA penuh.** Semua halaman `use client` dengan SWR. Ditolak: guard
hanya di client, data sensitif sempat dirender sebelum redirect, dan ada loading
flash di setiap navigasi.

**C. Server Actions untuk semua mutasi.** Ditolak: setiap aksi harus menyalin
`Set-Cookie` dari Go dan membangun ulang atributnya. Logout Go mengirim dua
cookie (`shortie_session` dan `__Host-shortie_session`); salah satu atribut
salah dan browser membuang cookie tanpa pesan. Perlindungan CSRF juga berpindah
dari Go ke Next. Kode rawan salah lebih banyak untuk keuntungan kecil.

## Approaches: transport browser ke Go

**A. `rewrites` di `next.config.ts` (ditolak).** Paling sedikit kode, tapi
`RealIP` menolak setiap request tanpa `X-Origin-Secret` di luar loopback
(`httpx/middleware.go:49`, `config/config.go:53`), dan rewrite tidak bisa
menambah header request sendiri. Di production hasilnya 403. Memenuhi syarat itu
lewat Transform Rule Cloudflare membuat preview deployment mati, karena preview
tidak lewat Cloudflare.

**B. Route Handler BFF (dipilih).** `app/api/[...path]/route.ts` meneruskan
dengan allowlist path, menyuntik `X-Origin-Secret`, dan meneruskan IP klien.
Jalan di localhost, di preview, dan di production tanpa konfigurasi edge.

**C. `proxy.ts` (ditolak).** Docs Next menyebut Proxy sebagai upaya terakhir
(`proxy.md:783`) dan ia berjalan sebelum filesystem, sehingga matcher yang salah
sedikit ikut menelan `/_next/*` dan Server Actions.

## Keputusan

1. **BFF menyuntik rahasia, bukan Cloudflare.** Satu tempat, terlihat di repo,
   bisa diuji dengan `curl`.
2. **IP klien diteruskan.** Tanpa ini, semua request sampai ke Go dari IP server
   Next dan limiter per-IP di Go menjadi satu bucket global. Login brute force
   jadi dibatasi global, bukan per penyerang. BFF mengambil `x-real-ip`, lalu
   `x-forwarded-for` hop pertama, lalu `127.0.0.1`.
3. **BFF memakai allowlist path.** Bukan validasi tipe, tapi pencegahan agar BFF
   tidak menjadi proxy terbuka ke seluruh origin Go.
4. **Server Component memanggil Go langsung**, tidak lewat BFF. BFF ada untuk
   browser. Dua jalur berbagi satu helper header di `lib/upstream.ts`.
5. **`Set-Cookie` tidak diubah.** BFF menyalin apa adanya lewat `getSetCookie()`,
   termasuk atribut `Secure` dan `Path=/` yang diwajibkan prefix `__Host-`.
6. **Redirect memakai `redirect: "manual"`.** Supaya 302 dari Go sampai ke
   browser, tidak diikuti di server.
7. **Seluruh UI baru ada di Next.** Tautan email diarahkan ke `/verify-email` dan
   `/reset-password`. Halaman HTML Go lama tetap hidup sebagai fallback untuk
   email yang sudah terlanjur terkirim, lalu dipensiunkan.
8. **Zod hanya untuk input yang tidak pernah sampai ke Go.** Lihat bagian
   Validasi.
9. **Dashboard dipertahankan bentuknya.** Empat kartu, area chart, dan tabel
   dipakai ulang. Dua chart baru ditambahkan di bawah tabel.

## Kontrak API

Semua path tanpa segmen versi. Sudah begitu sejak commit `7e895b4`.

### Sudah ada

| Method | Path | Dipakai di |
|---|---|---|
| `POST` | `/api/auth/signup` | `/signup` |
| `POST` | `/api/auth/login` | `/login` |
| `POST` | `/api/auth/logout` | tombol logout |
| `GET` | `/api/auth/me` | guard sesi, banner verifikasi |
| `POST` | `/api/auth/verify/resend` | banner |
| `POST` | `/api/auth/password/reset` | `/forgot-password` |
| `POST` | `/api/auth/password/reset/confirm` | `/reset-password` (JSON sudah didukung, `email_handler.go:111`) |
| `GET` | `/api/links?cursor=&q=` | tabel links |
| `POST` | `/api/links` | dialog buat |
| `PATCH` | `/api/links/{id}` | dialog ubah |
| `DELETE` | `/api/links/{id}` | dialog hapus |
| `GET` | `/{slug}` | `app/[slug]/route.ts` |

### Baru

**1. `GET /api/links/{id}`**

Query `GetLinkByID` sudah ada di `internal/db/queries/links.sql`. Yang belum ada
hanya lapisan service dan handler.

- `Service.Get(ctx, userID, id) (Link, error)` memakai `GetLinkByID`, lalu
  mengembalikan `ErrNotFound` bila `row.UserID != userID`. Kepemilikan diperiksa
  di service, bukan di handler, supaya aturannya satu tempat dengan `Update` dan
  `Delete`.
- `200` dengan `{"link": <payload>}`, payload yang sama seperti satu baris `list`.
  `401` tanpa sesi, `400 invalid_id` untuk id non-numerik, `404 not_found` untuk
  link milik orang lain.
- Milik orang lain dan tidak ada dijawab sama, supaya tidak ada oracle
  keberadaan link.

**2. `GET /api/overview?range=7d|30d|90d`**

Satu request untuk seluruh halaman dashboard. Wajib sesi. Default `7d`. Batas
hari memakai UTC, sama seperti `stats.sql`. `clicks_previous` adalah jumlah klik
pada rentang sepanjang itu tepat sebelum `from`, dipakai untuk badge delta.

```json
{
  "range": "7d",
  "from": "2026-11-21T00:00:00Z",
  "to": "2026-11-28T00:00:00Z",
  "links_total": 12,
  "links_active": 10,
  "clicks_all_time": 4821,
  "clicks": 312,
  "clicks_previous": 280,
  "bots": 19,
  "clicks_by_day": [{ "day": "2026-11-21", "clicks": 42 }],
  "device_split": [
    { "name": "mobile", "clicks": 180 },
    { "name": "desktop", "clicks": 120 },
    { "name": "tablet", "clicks": 8 },
    { "name": "unknown", "clicks": 4 }
  ],
  "top_links": [
    { "id": 3, "slug": "launch", "title": "", "clicks": 141 }
  ],
  "recent_links": [
    { "id": 9, "slug": "abc1234", "destination": "https://example.com",
      "title": "", "click_count": 0, "created_at": "2026-11-27T10:00:00Z",
      "updated_at": "2026-11-27T10:00:00Z", "disabled": false }
  ]
}
```

Query baru di `internal/db/queries/stats.sql`, semuanya `JOIN links` dan difilter
`links.user_id`. `recent_links` memakai `links.Service.List` yang sudah ada
dengan limit 5. Bot dihitung terpisah dan tidak pernah masuk seri chart.

**3. Perubahan pada alur email**

- `email_flow.go:81` → `baseURL + "/verify-email?token="`.
- `email_flow.go:128` → `baseURL + "/reset-password?token="`.
- `GET /api/auth/verify` menjawab JSON bila `Accept: application/json`, HTML bila
  tidak. Halaman Next memanggilnya di server. Tautan lama di kotak masuk tetap
  berfungsi.
- `GET /api/auth/password/reset/confirm` menjadi `302` ke
  `/reset-password?token=...`, bukan form HTML. Tautan lama tetap berfungsi dan
  form ganda hilang.

`BASE_URL` sudah berisi origin web, bukan origin Go, karena `RequireOrigin`
membandingkannya dengan `Origin` browser. Jadi tautan email otomatis menunjuk ke
domain yang benar.


## Dashboard: apa yang ditampilkan dan kenapa

Setiap blok menjawab satu pertanyaan. Tidak ada dua blok yang menjawab hal sama.

| Blok | Pertanyaan | Sumber |
|---|---|---|
| 4 kartu | Seberapa besar, dan naik atau turun? | `clicks_all_time`, `clicks`, `links_*`, `bots` |
| Area chart | Kapan klik terjadi? | `clicks_by_day`, satu seri |
| Tabel link terbaru | Apa yang baru saya buat? | `recent_links`, 5 baris |
| Pie chart | Dari perangkat apa? | `device_split`, klik manusia saja |
| Bar chart horizontal | Link mana yang bekerja? | `top_links`, 5 teratas |

Kartu template dipetakan begini:

| Kartu template | Isi nyata | Footer |
|---|---|---|
| Total Revenue | `clicks_all_time` | "All time, bots excluded" |
| New Customers | `clicks` | delta dari `clicks_previous`, "vs previous {range}" |
| Active Accounts | `links_total` | "{links_active} active, {total - active} disabled" |
| Growth Rate | bot share `bots / (clicks + bots)` | "{bots} bot clicks in {range}" |

**Area chart jadi satu seri.** Sebelumnya dua seri (`desktop`, `mobile`). Setelah
ada pie chart, pembagian perangkat sudah dijawab di sana, dan dua blok yang
menjawab hal sama membuat halaman terasa berulang. Area chart kembali ke
pertanyaannya sendiri: volume per hari.

**Pie = perangkat, bukan negara atau referrer.** Dua alasan. Pertama, `country`
diisi dari `CF-IPCountry`, yang tidak ada di localhost dan tidak ada di preview,
jadi pie akan berisi satu irisan "unknown" saat didemokan. Kedua, referrer
panjang ekornya panjang dan banyak klik tanpa referrer, sehingga pie perlu
bucket "other" yang besar dan tidak informatif. `device_class` selalu terisi
dari User-Agent, di lingkungan mana pun.

**Bar = link teratas, bukan referrer.** Alasannya sama: `top_links` selalu ada
begitu user punya satu klik, sedangkan referrer sering kosong.

**Pie hanya berisi klik manusia.** Bot punya kartu sendiri. Mencampur keduanya
membuat "perangkat" tidak lagi berarti perangkat.

Komponen mengikuti pola resmi shadcn: `ChartPie` dengan `ChartLegend`, dan
`ChartBar` horizontal (`layout="vertical"`, `XAxis type="number" hide`,
`YAxis type="category"`). Keduanya memakai `ChartContainer` yang sudah ada di
`components/ui/chart.tsx`, jadi tidak ada dependency baru.

Warna memakai `--chart-1` sampai `--chart-4`, ramp indigo yang sudah ada di
`globals.css`. Satu aksen tetap dipegang: semua irisan adalah keluarga warna
yang sama, bukan lima warna acak.

Label sumbu bar adalah slug. Dipotong di 12 karakter lewat `tickFormatter`;
slug penuh tetap muncul di tooltip.

Keadaan kosong ditangani per blok, bukan satu pesan untuk seluruh halaman:

- Belum punya link: tabel dan bar chart menampilkan ajakan membuat link pertama.
- Sudah punya link, belum ada klik: area dan pie menampilkan "No clicks in this
  range yet", bukan bidang kosong.

Tabel di dashboard adalah pratinjau baca saja: 5 link terbaru, satu baris per
link, menuju `/dashboard/links`. Semua aksi (buat, ubah, hapus, cari, halaman
berikutnya) hanya ada di `/dashboard/links`, supaya dialog tidak hidup di dua
tempat. Tombol utama "New link" ada di header dan memakai dialog yang sama.

## Struktur file

```
web/
  app/
    (app)/
      layout.tsx              shell: sidebar, header, guard sesi
      dashboard/
        page.tsx              kartu + chart dari /api/overview
        links/page.tsx        tabel links
    (auth)/
      layout.tsx              layout terpusat, tanpa sidebar
      login/page.tsx
      signup/page.tsx
      forgot-password/page.tsx
      reset-password/page.tsx
      verify-email/page.tsx
    api/[...path]/route.ts    BFF
    [slug]/route.ts           redirect ke Go
    page.tsx                  landing minimal
  components/
    dashboard/overview-cards.tsx
    dashboard/clicks-area-chart.tsx
    dashboard/device-pie-chart.tsx
    dashboard/top-links-bar-chart.tsx
    dashboard/recent-links-table.tsx
    links/link-table.tsx
    links/create-link-dialog.tsx
    links/edit-link-dialog.tsx
    links/delete-link-dialog.tsx
    unverified-banner.tsx
    empty-state.tsx
  lib/
    upstream.ts               server-only: header Go, allowlist, IP
    api-server.ts             server-only: fetch ke Go
    api-client.ts             browser: fetch ke BFF
    session.ts                server-only: guard, cache()
    errors.ts                 pemetaan kode error Go ke pesan
    next-path.ts              validasi ?next=
```

Route group `(app)` dan `(auth)` memisahkan dua layout tanpa mengubah URL.

## Validasi

Input klien tidak dipercaya. Karena itu validasi domain tetap di Go, dan sudah
terbukti menolak request tanpa browser:

```
password 1 karakter        -> 400 invalid_input
JSON rusak                 -> 400 invalid_json
POST /api/links tanpa sesi -> 401 unauthorized
```

Aturan yang tidak bisa ditiru klien: blocklist host di `links/service.go:259`
butuh database. Jadi Zod tidak bisa menjadi sumber kebenaran, hanya lapisan
kedua yang harus terus disamakan dengan Go.

Pemakaian Zod dibatasi pada input yang tidak pernah sampai ke Go:

1. **`?next=` setelah login.** Harus path relatif dan tidak boleh diawali `//`.
   Ini vektor open redirect.
2. **Allowlist path BFF.** Union dari literal path dan pola id numerik.

Tidak ada cookie yang kita tulis sendiri: `next-themes` menyimpan tema di
`localStorage`, dan banner verifikasi tidak bisa ditutup di cakupan ini. Jadi
tidak ada skema cookie yang perlu dibuat.

Form memakai atribut HTML (`required`, `type="email"`, `minLength`, `pattern`)
untuk UX. Error dari Go ditampilkan lewat `error.code`. Tidak ada schema Zod
untuk field form, supaya aturan tidak bercabang dua.

## Alur

**Login.** Form client `fetch("/api/auth/login")` → BFF → Go. Go menyetel cookie,
BFF menyalinnya, browser menyimpannya. Lalu `router.replace(nextPath)` dan
`router.refresh()`.

**Guard sesi.** `lib/session.ts` membaca cookie lewat `cookies()`, memanggil
`GET /api/auth/me` ke Go dengan `cache: "no-store"`, dibungkus `cache()` React
supaya satu render hanya satu request. `401` → `redirect("/login")`.

**Verifikasi email.** `/verify-email` adalah Server Component. Ia memanggil
`GET /api/auth/verify?token=` dengan `Accept: application/json` lalu merender
tiga keadaan: berhasil, token kedaluwarsa, dan galat server. Tidak ada request
dari browser, jadi token tidak bocor ke riwayat atau Referer.

**Reset password.** `/reset-password` membaca `?token=`, menampilkan form, lalu
`POST /api/auth/password/reset/confirm` dengan JSON. Sukses mengarahkan ke
`/login` dengan pesan bahwa semua sesi lama sudah keluar.

**Buat link.** `POST /api/links`. `403 email_unverified` memunculkan banner, bukan
toast generik. Sukses → `router.refresh()`.

**Cari dan halaman berikutnya.** Tabel adalah client component yang memanggil
`/api/links?q=&cursor=`. Query masuk ke URL lewat `useSearchParams` supaya bisa
di-refresh dan dibagikan.

## Desain

Mengikuti `DESIGN.md` tanpa pengecualian:

- Satu aksen `--primary` untuk aksi utama, nav aktif, dan deret chart pertama.
- Radius 8 untuk nav inline, 12 untuk kontrol, 16 untuk kartu, pill untuk badge.
- Kartu memakai ring 1px, bukan bayangan.
- `tabular-nums` pada setiap angka, jumlah, dan waktu.
- Tidak ada metrik, testimoni, atau nav tanpa tujuan nyata.

Komponen baru: `OverviewCards`, `ClicksAreaChart`, `DevicePieChart`,
`TopLinksBarChart`, `RecentLinksTable`, `LinkTable`, `CreateLinkDialog`,
`EditLinkDialog`, `DeleteLinkDialog`, `UnverifiedBanner`, `EmptyState`.
`section-cards.tsx` dan `chart-area-interactive.tsx` yang lama digantikan versi
berprops di `components/dashboard/`, bukan ditumpuk di sampingnya.

Keadaan kosong harus menjelaskan langkah berikutnya, bukan hanya "No data".

## Test

**Go.**

- `Service.Get`: pemilik dapat, bukan pemilik `ErrNotFound`, id tidak ada
  `ErrNotFound`.
- Handler links: `200`, `401`, `400 invalid_id`, `404` untuk link milik user
  lain.
- Overview: hanya menghitung link milik user yang meminta; rentang tepat di
  batas `from` dan `to`; bot tidak masuk `clicks`, seri chart, maupun
  `device_split`; `top_links` dan `recent_links` masing-masing maksimal 5 dan
  tidak memuat link user lain; user tanpa link mendapat nol dan slice kosong,
  bukan galat.
- Email: tautan verify dan reset menunjuk ke `/verify-email` dan
  `/reset-password`; `Accept: application/json` mengembalikan JSON; `GET
  /api/auth/password/reset/confirm` mengembalikan `302`.
- Regresi: `PATCH` dan `DELETE` tetap menolak link milik user lain.

**Web.**

- `bun run build`, `bun run lint`, `bun run typecheck`.
- Smoke manual: signup → banner muncul → buat link ditolak `403` → resend →
  verifikasi lewat tautan di log → buat link berhasil → ubah → hapus → dashboard
  menampilkan angka yang cocok dengan daftar.
- `impeccable detect --json` setelah perubahan UI.
- Desktop dan 390px, terang dan gelap, tanpa overflow horizontal.

## Risiko

1. **`app/[slug]/route.ts` menangkap path yang salah.** Route statis menang atas
   dynamic, jadi `/login` dan `/dashboard` aman. Aturannya: setiap halaman
   top-level baru harus route statis. Dicatat di `AGENTS.md` web.
2. **BFF menjadi permukaan serangan baru.** Dibatasi allowlist, host upstream
   tetap dari env, dan header klien tidak diteruskan kecuali yang dibutuhkan.
3. **Dua jalur fetch bisa menyimpang.** Satu helper `lib/upstream.ts` dipakai
   keduanya.
4. **Tautan email lama.** Sudah terkirim dengan path lama. Verify tetap HTML,
   reset diarahkan `302`. Keduanya diuji sebelum halaman HTML dipensiunkan.
5. **`__Host-` cookie rapuh.** BFF tidak boleh mengubah atribut. Diuji dengan
   login lalu `GET /api/auth/me` dari browser.
6. **Overview menambah beban query.** Tujuh query per muat dashboard, semua
   memakai indeks `clicks_link_clicked_idx` lewat join. Bila lambat, agregat
   dipindah ke tabel harian. Tidak dikerjakan sekarang.
7. **Pie chart hanya membedakan warna.** Tanpa legenda, irisan tidak bisa dibaca
   oleh pengguna buta warna atau pembaca layar. Karena itu `ChartLegend` wajib,
   dan setiap irisan juga muncul sebagai teks di tooltip. Angka mentah tetap
   tersedia di kartu dan tabel, jadi tidak ada informasi yang hanya ada di pie.
8. **Pie dengan satu kategori.** User yang baru punya satu jenis perangkat akan
   melihat lingkaran penuh satu warna. Itu benar, bukan bug; legendanya yang
   menjelaskan.

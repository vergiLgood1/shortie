# Shortie backend polish: desain

Tanggal: 2026-11-23
Status: disetujui

## Intent

Menutup empat celah operasional yang tersisa setelah Tingkat 1 selesai: pengguna
tidak bisa meminta ulang tautan verifikasi, tabel `sessions` dan `email_tokens`
tumbuh tanpa batas, UI belum punya cara membaca status verifikasi, dan klik yang
dibuang tidak pernah dilaporkan.

## Goals

1. `POST /api/v1/auth/verify/resend` mengirim ulang tautan verifikasi. Wajib
   sesi aktif, batas 3 per jam per IP, jawaban `204` baik email sudah
   terverifikasi maupun belum.
2. Janitor in-process tiap jam menghapus sesi kedaluwarsa dan token email
   kedaluwarsa atau sudah terpakai, lalu mencatat jumlahnya.
3. `GET /api/v1/auth/me` mengembalikan `id`, `email`, `email_verified`.
4. Klik yang dibuang dilaporkan: peringatan tiap jam bila jumlahnya naik, dan
   jumlah akhir saat shutdown.

## Non-goals

- Tidak ada migrasi baru, cron eksternal, `pg_cron`, atau tabel audit.
- Tidak menyentuh Task 9 (halaman web, CSS, DESIGN.md).
- Tidak menambah endpoint resend reset password; pengguna cukup meminta tautan
  baru lewat `/api/v1/auth/password/reset`.

## Approaches

**A. Janitor sebagai goroutine di proses web (dipilih).** Sesuai invarian satu
instance: cache, limiter, dan buffer sudah hidup di memori proses. Tidak ada
penjadwal baru, tidak ada kredensial baru. Biaya: berhenti saat proses mati,
yang tidak masalah karena pekerjaannya idempoten dan dijalankan ulang saat boot.

**B. Cron eksternal / `pg_cron`.** Ditolak: free tier Render tidak punya
penjadwal, dan menambah satu komponen operasional untuk pekerjaan yang bisa
diselesaikan 20 baris goroutine.

**C. Hapus baris saat dibaca.** Ditolak: token yang tidak pernah dipakai tetap
menumpuk, dan itu kasus yang paling sering.

## Keputusan

- Token terpakai dihapus langsung, bukan disimpan sebagai audit. Jawaban untuk
  token tidak dikenal, kedaluwarsa, dan terpakai memang sudah identik
  (`ErrInvalidToken`), jadi tidak ada informasi yang hilang.
- `DeleteExpiredSessions` yang sudah ada diubah dari `:exec` menjadi
  `:execrows` agar jumlah baris bisa dicatat.
- Sweep memakai `now()` dari Postgres, bukan jam Go, supaya tidak ada selisih
  zona waktu antara aplikasi dan database.
- `GET /api/v1/auth/me` memakai `userPayload` yang sama dengan signup dan login,
  jadi bentuk respons tidak pernah bercabang.
- Pelaporan klik yang dibuang diekstrak ke `logDropped(logger, prev, cur) uint64`
  supaya bisa diuji tanpa menunggu satu jam.

## Test

- Resend tanpa sesi → 401; resend saat sudah terverifikasi → 204 tanpa email;
  resend sebelum terverifikasi → 204 dan satu email.
- `/me` tanpa sesi → 401; dengan sesi → payload benar.
- Sweep menghapus sesi basi, token basi, token terpakai; tidak menyentuh sesi
  dan token yang masih valid.
- `logDropped` menulis satu baris peringatan saat angka naik, tidak menulis apa
  pun saat tetap.

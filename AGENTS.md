# AGENTS.md — Pedoman Wajib AI Coding Agent: nasibWNI

> **File ini adalah pedoman utama bagi AI coding agent.**
> Arsitektur disetujui: **Go backend + Redis + Next.js frontend** (mengikuti struktur `Ash2-bit/Projek-nasibWNI`), fitur nasibWNI: bank soal SKD + tryout + komunitas Threads-style + Web/APK.

## 0. Instruksi Pertama (Wajib)

Sebelum menulis kode, baca seluruh dokumentasi di **root repo**:
`README.md`, `PRD.md`, `DESIGN.md`, `TECH_STACK.md`, `ARCHITECTURE.md`, `DATABASE.md`, `TASKS.md`, `AGENTS.md` (ini), `DEPLOY.md`.

**Pemisahan direktori (mutlak):**
- Dokumentasi & panduan operasional → **root repo** (`*.md`, `deploy/`).
- Backend Go → `backend/` (`cmd/`, `internal/`, `migrations/`, `queries/`, `sqlc.yaml`).
- Frontend Next.js + APK Capacitor → `frontend/` (`src/`, `public/`, `capacitor.config.ts`, `scripts/`).
- Infrastruktur & CI → `docker-compose.yml`, `deploy/`, `.github/workflows/`.
- Dilarang mencampur dokumentasi ke dalam kode atau kode ke dalam dokumentasi.

## 1. Identitas & Tujuan

- **nasibWNI** = bank soal SKD (TWK/TIU/TKP) + tryout + komunitas bergaya **Threads** (bukan forum Reddit/VIP/payment).
- Filosofi: *"Belajar bersama, berjuang bersama, menghadapi nasib seleksi bersama."*
- Dua pilar MVP: **Akademik** & **Komunitas**; satu codebase UI untuk Web + Android APK.

## 2. Larangan Keras

- **JANGAN** mulai coding/menginstal dependency/menjalankan migrasi/deploy/membeli layanan tanpa persetujuan pemilik proyek.
- **JANGAN** mengubah arsitektur, stack, skema ERD, atau cakupan MVP tanpa persetujuan & pembaruan dokumentasi root terlebih dahulu.
- **JANGAN** meng-hardcode konfigurasi penilaian SKD; semuanya dari `scoring_profiles`.
- **JANGAN** meng-hardcode secret, password, token, atau IP produksi.
- **JANGAN** menyalin soal/konten berhak cipta pihak lain.
- **JANGAN** mempercayai perhitungan nilai, RBAC, atau waktu ujian dari klien.

## 3. Aturan Backend (Go)

- Go 1.24, `net/http` ServeMux (`"METHOD /path/{param}"`), `pgx/v5/pgxpool` (MaxConns 5), `go-redis/v9`.
- Envelope respons: sukses `{ "data": ..., "meta"? }`; error `{ "error": { "code", "message", "details"? } }` via `internal/pkg/response`.
- Modul di `internal/modules/<nama>/{handler.go,service.go}`; `main.go` hanya wiring. Dependensi: `cmd → modules → app/pkg`.
- Autentikasi: JWT HS256 (`internal/pkg/jwt`) di cookie `HttpOnly; Secure; SameSite=Lax`; password Argon2id `m=19 MiB, t=2, p=1`.
- RBAC dicek di server lewat `middleware.Auth` + `middleware.Role`. CSRF: `middleware.SameOrigin` + SameSite.
- Redis dipakai untuk: cache (TTL pendek), rate limit (`INCR`+`EXPIRE`), Pub/Sub notifikasi SSE, job queue & delayed job (`ZSET` + `LIST`), trending (`ZINCRBY`).
- Semua query SQL wajib memakai **parameter binding** (`$1`, `$2`, ...) — dilarang interpolasi string untuk nilai pengguna; setiap query user-owned wajib di-scope `user_id` dari JWT.
- Mutasi multi-tabel wajib dalam transaksi (`DB.Begin`/`Commit`).
- Handler yang memblokir (worker) wajib memproses job secara bertahap & idempoten.
- Migrasi SQL hanya lewat `backend/migrations/*.up.sql` yang dijalankan `backend/migrations/run.sh` (idempoten, tercatat di `schema_migrations`); dilarang `DROP`/`TRUNCATE` di produksi tanpa persetujuan.
- Fungsi penilaian `internal/pkg/scoring` wajib murni & memiliki unit test (`go test ./...`).

## 4. Aturan Frontend (Next.js)

- TypeScript strict, React 19, App Router, Tailwind v4, Lucide Icons; **Server Components default**, `'use client'` hanya untuk interaksi.
- Semua data dari `/api/v1/*` (Go API lewat proxy Caddy); `src/lib/api.ts` menormalisasi snake_case → camelCase. Dilarang mengakses DB langsung dari frontend.
- Ikuti `DESIGN.md`: CSS variable token, mobile-first, target sentuh ≥ 44 px, kontras ≥ 4.5:1, `aria-label`, `safe-area-inset-bottom`.
- Bundle target First Load JS ≤ 130 kB; dilarang menambah library UI/animasi berat.
- Service worker hanya cache aset statis; **dilarang** cache `/api/v1/*` privat.
- APK: Capacitor WebView → `APP_URL` HTTPS produksi; `cleartext: false`; satu codebase Web + APK.

## 5. Aturan Database & Keamanan

- Skema, tabel, enum, index mengikuti `DATABASE.md`; perubahan skema → perbarui `DATABASE.md` + migration baru **sebelum** kode.
- Soft delete `users`, `posts`, `comments`, `questions`; query publik menyaring `deleted_at IS NULL`.
- `tryout_attempts` & `tryout_answers` bersifat append-only setelah submit.
- Upload: validasi magic bytes, ≤ 5 MB & 4 gambar/post (foto profil ≤ 2 MB), nama file UUID, header `X-Content-Type-Options: nosniff`.
- Anti-spam & rate limit pada login/register/post/komentar/lapor/upload; tindakan admin dicatat di `audit_logs` + `moderation_actions`.

## 6. Aturan Testing & Dokumentasi

- Backend: `go build ./...` & `go test ./...` wajib lolos; penilaian & auth wajib ada tes.
- Frontend: `npm run typecheck` & `npm run build` wajib lolos.
- Setiap perubahan spesifikasi memperbarui dokumen root terkait lebih dulu, baru kode.
- Jika dokumen saling bertentangan: **berhenti**, laporkan, usulkan perbaikan — jangan memutuskan sendiri.

## 7. Definition of Done
1. `go build ./...` & `go test ./...` lolos.
2. `npm run typecheck` & `npm run build` lolos.
3. RBAC, validasi, rate limit, CSRF, error envelope sesuai aturan.
4. Tidak ada secret di source/git.
5. Dokumen root masih konsisten dengan implementasi.

## 8. Titik Berhenti
Tunggu persetujuan eksplisit sebelum deploy ke VPS, menjalankan migrasi produksi, membeli layanan, atau merilis APK.

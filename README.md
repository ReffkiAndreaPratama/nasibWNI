# nasibWNI

> **Status: implementasi selesai, siap deploy.** Belum ada VPS/database produksi atau APK biner yang dibuat.

**nasibWNI** = platform persiapan SKD (TWK/TIU/TKP) yang menggabungkan **bank soal + tryout** dengan **komunitas bergaya Threads**.

Filosofi: *"Belajar bersama, berjuang bersama, dan menghadapi nasib seleksi bersama."*

Satu codebase UI untuk **Web** dan **Android APK** (Capacitor WebView ke `APP_URL` HTTPS yang sama).

## Fitur Utama (MVP)
- **Akun**: registrasi, login/logout, JWT di cookie HttpOnly, **OAuth Google / Discord / Facebook**, verifikasi & reset password, profil + upload foto profil, follow/unfollow, block/mute, saran akun.
- **Akademik**: bank soal TWK/TIU/TKP + filter & pencarian, latihan dengan pembahasan, penanda & favorit, lapor soal, tryout bertimer dengan autosave & penilaian konfigurabel (`scoring_profiles`), hasil & pembahasan, dashboard progres.
- **Komunitas (Threads-style)**: feed *Untuk Kamu* & *Mengikuti*, postingan teks + gambar, like, komentar/balasan ≤ 3 level, **repost**, bookmark, hashtag, **trending 24 jam**, pencarian, notifikasi realtime via SSE, laporan.
- **Admin & Moderasi**: statistik, CRUD soal & tryout, profil penilaian, laporan, pengumuman, pengguna.

## Stack
| Lapisan | Teknologi |
| --- | --- |
| Frontend | Next.js 15 App Router + React 19 + TypeScript strict + Tailwind v4 + Lucide |
| Backend | Go 1.24 (`net/http`, `pgx/v5`, `go-redis/v9`, Argon2id, JWT HS256) + worker |
| Database | PostgreSQL 16 + SQL migrasi (`backend/migrations/`) + `sqlc.yaml` |
| Cache/Queue/Realtime | Redis 7 (cache, rate limit, Pub/Sub SSE, antrean & delayed job, trending) |
| Infrastruktur | Docker Compose + Caddy 2 + Let's Encrypt, backup `pg_dump | zstd`, Uptime Kuma |
| APK | Capacitor 7 + PWA manifest; build via GitHub Actions |

VPS target: **1 vCPU / 2 GB RAM / 30–40 GB NVMe**, Ubuntu 24.04 LTS.

## Struktur Repo
```text
nasibWNI/
├── README.md, PRD.md, DESIGN.md, TECH_STACK.md,
│   ARCHITECTURE.md, DATABASE.md, TASKS.md, AGENTS.md, DEPLOY.md
├── backend/                 # Go API, worker, seed, migrasi, sqlc
├── frontend/                # Next.js + PWA + Capacitor APK
├── deploy/                  # Caddyfile, .env.prod.example, skrip setup/deploy SSH
├── docker-compose.yml
└── .github/workflows/       # apk.yml, deploy-vps.yml
```

## Menjalankan lokal tanpa Docker (Windows)
`.\deploy\local-run.ps1 -PgBin <folder-bin-postgresql> -RedisExe <path-redis-server.exe>` — otomatis menyiapkan cluster PostgreSQL + Redis, menjalankan migrasi & seed, lalu menyalakan Go API (:8081; default diubah dari 8080 karena Steam sering memakai 8080), Go worker, dan Next.js (:3000).

## Persetujuan & Aturan
Baca [`AGENTS.md`](./AGENTS.md) sebelum bekerja di kode, [`DEPLOY.md`](./DEPLOY.md) untuk deploy VPS, OAuth & build APK, dan [`PRD.md`](./PRD.md) untuk cakupan produk.

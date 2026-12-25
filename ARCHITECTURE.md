# ARCHITECTURE — Arsitektur Sistem: nasibWNI

| Field | Nilai |
| --- | --- |
| Versi | 2.0 (Go backend + Redis + Next.js frontend) |
| Gaya | Monolit Go (API + worker terpisah) + Next.js UI + PostgreSQL + Redis, satu VPS |

## 1. Prinsip
1. **PostgreSQL = sumber kebenaran**; Redis untuk cache, rate limit, Pub/Sub, antrean & delayed job.
2. **Semua logika kritikal di Go backend**: penilaian tryout, RBAC, timer `expires_at`, rate limit, validasi.
3. **Snapshot regulasi**: `tryout_attempts.scoring_profile_id` menjaga hasil lama immutable.
4. **Envelope konsisten** `{ data, meta? }` / `{ error: { code, message } }`; frontend menormalisasi snake_case → camelCase.
5. **Satu codebase UI** untuk Web & APK Capacitor.

## 2. Diagram Arsitektur
```mermaid
flowchart TB
  subgraph CLIENT["Klien"]
    WEB["Browser / PWA"]
    APK["Android APK (Capacitor WebView)"]
  end
  subgraph VPS["VPS Ubuntu 24.04 — Docker Compose"]
    CADDY["Caddy 2<br/>TLS, /api/* → api:8080, /* → web:3000"]
    WEBAPP["web: Next.js 15 (RSC + Client Component)"]
    API["api: Go net/http<br/>cmd/api/main.go + internal/modules/*"]
    WORKER["worker: Go<br/>cmd/worker/main.go"]
    PG[("PostgreSQL 16")]
    RD[("Redis 7<br/>cache · ratelimit · pubsub · jobs")]
    FS[("Uploads lokal")]
  end
  WEB --> CADDY
  APK --> CADDY
  CADDY --> WEBAPP
  CADDY --> API
  API --> PG
  API --> RD
  API --> FS
  WORKER --> PG
  WORKER --> RD
```

## 3. Struktur Modul
```text
nasibWNI/
├── backend/
│   ├── cmd/{api,worker,seed}/main.go
│   ├── internal/app/app.go                 # App context, cache, decode, publish
│   ├── internal/config/config.go
│   ├── internal/database/{postgres,redis}.go
│   ├── internal/middleware/                # Auth(JWT), Role, SameOrigin, RateLimit
│   ├── internal/pkg/{response,jwt,scoring,queue,storage}/
│   ├── internal/modules/
│   │   ├── auth/          # register, login, logout, me, verify, reset
│   │   ├── account/       # profil, avatar, follow/block/mute, suggestions, media
│   │   ├── question/      # kategori, daftar/filter/cari, bookmark, mark, lapor
│   │   ├── practice/      # sesi latihan, jawab, selesai, riwayat
│   │   ├── tryout/        # daftar, mulai, autosave, submit, pembahasan
│   │   ├── community/     # post, upload, feed, like, komentar, repost, bookmark, trending, cari
│   │   ├── notification/  # daftar, tandai dibaca, SSE via Redis Pub/Sub
│   │   ├── dashboard/     # ringkasan & rekomendasi
│   │   └── admin/         # stats, soal, profil penilaian, tryout, moderasi, pengumuman, pengguna
│   ├── migrations/        # *.up.sql / *.down.sql + run.sh
│   ├── queries/ + sqlc.yaml
│   └── Dockerfile
├── frontend/              # Next.js App Router + Capacitor
│   ├── src/app/{ (auth),(main) }
│   ├── src/components/    # AppShell, AuthProvider, PostCard, FeedScreen, ...
│   ├── src/lib/{api,capacitor,types}.ts
│   ├── public/            # manifest, ikon, sw.js
│   ├── capacitor.config.ts, scripts/build-apk.mjs
│   └── Dockerfile
├── deploy/                # Caddyfile, .env.prod.example, setup-vps.sh, deploy-vps.*
├── docker-compose.yml
└── .github/workflows/     # apk.yml, deploy-vps.yml
```

## 4. RBAC (dicek di server)
| Hak | GUEST | USER | MODERATOR | ADMIN | SUPER_ADMIN |
| --- | :---: | :---: | :---: | :---: | :---: |
| Landing, login/register, soal PUBLISHED terbatas | ✅ | ✅ | ✅ | ✅ | ✅ |
| Latihan, tryout, komunitas, notifikasi, profil | ❌ | ✅ | ✅ | ✅ | ✅ |
| Proses laporan & sembunyikan konten | ❌ | ❌ | ✅ | ✅ | ✅ |
| CRUD soal/tryout/profil penilaian/pengumuman, suspend | ❌ | ❌ | ❌ | ✅ | ✅ |
| Ubah role & audit log | ❌ | ❌ | ❌ | ❌ | ✅ |

## 5. Alur Utama

### 5.1 Autentikasi
`POST /api/v1/auth/register` → Argon2id + insert `users` + token verifikasi queued → JWT HS256 di cookie `HttpOnly; SameSite=Lax`. `POST /api/v1/auth/login` → verifikasi Argon2id → cookie. Middleware `Auth` memverifikasi JWT & `Role` memeriksa rank; akun `is_suspended` ditolak.

**OAuth Google/Discord/Facebook:** `GET /api/v1/auth/oauth/{provider}/start` menyimpan `state` di Redis (TTL 10 mnt) & redirect ke provider → `callback` memverifikasi state, menukar `code` menjadi token, mengambil profil, lalu mencocokkan `oauth_accounts` → email terverifikasi → membuat akun baru (`is_verified=true`, password acak tidak bisa ditebak) → menerbitkan JWT cookie & redirect ke frontend.

### 5.2 Tryout (Kritis)
1. `POST /api/v1/tryout-attempts` → transaksi PG: buat `tryout_attempts` dengan snapshot `scoring_profile_id`, `expires_at = now() + duration`, dan `tryout_answers` kosong; enqueue delayed job `AUTO_SUBMIT_TRYOUT` di Redis ZSET pada `expires_at`.
2. `PUT /api/v1/tryout-attempts/{id}/answers/{questionId}` → cek `status=IN_PROGRESS` & `now()<expires_at`, update jawaban/flag + hitung ulang `empty_count`/`flagged_count`.
3. `POST /api/v1/tryout-attempts/{id}/submit` → idempoten (status bukan `IN_PROGRESS` mengembalikan nilai lama); `internal/pkg/scoring.ScoreAttempt` menghitung TWK/TIU/TKP & `passed` dari snapshot profil; update attempt & `score_awarded` dalam transaksi.
4. Worker memindahkan job jatuh tempo (`MoveDue`) lalu memanggil `tryout.SubmitAttempt(..., "EXPIRED")`; guard request tetap menjadi pengaman utama.

### 5.3 Komunitas (Threads-style)
- `POST /api/v1/posts` → transaksi: `posts` + `post_media` + `hashtags`/`post_hashtags` + `ZINCRBY nasibwni:trending`; invalidasi cache `feed:*`.
- `GET /api/v1/feed?tab=following|for-you&cursor=...` → cache Redis TTL 20 dtk, cursor `(created_at,id)`, saring blokir/mute; sertakan `repostedFrom`.
- Like/komentar/balasan/repost/follow → transaksi counters + `notifications` → `Redis.Publish("notif:<userId>")` → SSE `/api/v1/notifications/stream`; fallback polling 30 dtk.
- `POST /api/v1/posts/{id}/repost` → buat post dengan `repost_of_id`, naikkan `repost_count`, notifikasi `POST_REPOST`.

### 5.4 Worker & Job Redis
Job di `nasibwni:jobs` (list) dan `nasibwni:jobs:delayed` (ZSET): `AUTO_SUBMIT_TRYOUT`, `TRENDING_REFRESH`, `SEND_EMAIL`, `COUNTER_RECONCILE`, `DAILY_ROLLUP`, `NOTIFICATION_FANOUT`. Worker `BRPOP` 5 dtk + `MoveDue` tiap 5 dtk; handler wajib idempoten.

## 5.5 Matriks CRUD & Sistem Upload

| Entitas | Create | Read | Update | Delete |
| --- | --- | --- | --- | --- |
| Postingan | `POST /api/v1/posts` | `GET /posts/{id}`, `/feed`, `/search`, `/hashtags/{name}` | `PATCH /posts/{id}` (owner) | `DELETE /posts/{id}` (owner) |
| Komentar | `POST /posts/{id}/comments` | `GET /posts/{id}/comments` | `PATCH /comments/{id}` (owner) | `DELETE /comments/{id}` (owner/moderator) |
| Foto profil | `POST /me/avatar` (≤2 MB) | `GET /media/{key}` | `POST /me/avatar` (ganti) | `PATCH /me/profile` (`avatar_key: null`) |
| Soal (Admin) | `POST /admin/questions` | `GET /questions`, `/admin/questions` | `PATCH /admin/questions/{id}` | `DELETE /admin/questions/{id}` (soft) |
| Kategori & Materi (Admin) | `POST /admin/categories`, `/admin/topics` | `GET /categories`, `/admin/categories` | `PATCH /admin/{categories,topics}/{id}` | `DELETE /admin/{categories,topics}/{id}` |
| Tryout (Admin) | `POST /admin/tryouts` | `GET /tryouts`, `/admin/tryouts` | `PATCH /admin/tryouts/{id}` | `DELETE /admin/tryouts/{id}` (archive) |
| Profil Penilaian (Admin) | `POST /admin/scoring-profiles` | `GET /admin/scoring-profiles` | `PATCH /admin/scoring-profiles/{id}`, activate | `DELETE /admin/scoring-profiles/{id}` (bila tak dipakai) |
| Pengumuman (Admin) | `POST /admin/announcements` | `GET /admin/announcements` | `PATCH /admin/announcements/{id}` | `DELETE /admin/announcements/{id}` |
| Pengguna (Admin) | `POST /auth/register` / OAuth | `GET /me/profile`, `/users/by-username/{u}`, `/admin/users` | `PATCH /admin/users` (suspend/role), `PATCH /me/profile` | `DELETE /admin/users/{id}` (soft) |

**Upload gambar:** `POST /api/v1/uploads` menerima `multipart/form-data` field `files` (1–4 berkas, ≤ 5 MB/file), memeriksa magic bytes (JPEG/PNG/WebP/GIF), menyimpan dengan nama UUID di `UPLOAD_DIR` lewat `internal/pkg/storage`, mengembalikan `storageKey`. Gambar disajikan publik dan immutable di `GET /api/v1/media/{key}` (`X-Content-Type-Options: nosniff`, `Cache-Control: max-age=31536000`).

## 6. Observabilitas & Backup
Log teks terstruktur Go di stdout (Docker), rotasi oleh Docker logging; Uptime Kuma eksternal. Backup `pg_dump | zstd` harian via systemd timer di VPS → `/var/backups/nasibwni` (retensi 30 hari) + opsional rclone offsite. RPO ≤ 24 jam, RTO ≤ 2 jam.

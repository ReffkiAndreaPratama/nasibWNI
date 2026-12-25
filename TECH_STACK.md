# TECH_STACK — Analisis & Rekomendasi Teknologi: nasibWNI

| Field | Nilai |
| --- | --- |
| Versi | 2.0 (Go backend + Redis + Next.js frontend, sesuai struktur `Ash2-bit/Projek-nasibWNI`) |
| Prioritas | Biaya operasional terjangkau, mudah dikembangkan/dipelihara, aman, satu VPS, siap Web + APK |
| Constraint | VPS sendiri; target **1 vCPU / 2 GB RAM / 30–40 GB NVMe**, Ubuntu 24.04 LTS |

## 1. Perbandingan & Keputusan

| Lapisan | Opsi | Keputusan & Alasan |
| --- | --- | --- |
| Frontend | **Next.js 15 App Router + React 19 + TypeScript strict + Tailwind v4** vs SvelteKit vs SPA | **✅ Next.js**: SEO landing, RSC → JS klien kecil (~103 kB shared), satu codebase Web + APK |
| Backend | **Go 1.24 (`net/http` ServeMux)** vs Node/Fastify vs Django | **✅ Go**: biner statis tunggal, RAM ~30–60 MB, concurrent tinggi, cocok untuk API + worker di VPS kecil (mengikuti struktur repo referensi) |
| DB Driver | **`pgx/v5/pgxpool` + `sqlc`** (`sqlc.yaml` & `queries/`) vs ORM | **✅ pgx + sqlc**: SQL murni type-safe, minim overhead, aman dari SQLi dengan parameter binding |
| Database | **PostgreSQL 16** | Source of truth ACID, `citext`, `pg_trgm`, JSONB, row lock |
| Cache / Queue / PubSub | **Redis 7 (`go-redis/v9`)** | Cache feed/kategori/trending, rate limit `INCR+EXPIRE`, SSE Pub/Sub, delayed job `ZSET` + antrean `LIST`, trending `ZINCRBY` (sesuai keputusan pemilik proyek untuk mengikuti repo referensi) |
| Autentikasi | **JWT HS256 (stdlib) + Argon2id** di cookie `HttpOnly; Secure; SameSite=Lax` | Aman dari XSS, sesi bisa dicabut lewat `user_sessions`/suspend; tanpa vendor eksternal |
| Migrasi | SQL `backend/migrations/*.up.sql` + `run.sh` idempoten | Reproducible, tanpa binary tambahan, tercatat di `schema_migrations` |
| Realtime | SSE `/api/v1/notifications/stream` via Redis Pub/Sub + fallback polling | Satu arah, ringan, Caddy `flush_interval -1` |
| Storage | Disk lokal + validasi magic bytes (UUID) → S3/R2 di V2 | Hemat, aman, `StorageService` mudah diganti |
| Deploy | Docker Compose: `api`, `worker`, `web`, `postgres`, `redis`, `caddy` | Satu VPS, TLS otomatis Let's Encrypt |
| Backup | `pg_dump | zstd` harian (systemd timer) + offsite opsional | Retensi 30 hari, restore drill wajib |
| Monitoring | Uptime Kuma eksternal + log terstruktur Go/JSON | Ringan; Netdata opsional ≥ 2 GB |
| Android APK | **Capacitor 7** WebView → `APP_URL` HTTPS + PWA manifest | Satu codebase UI, build via GitHub Actions |

## 2. Topologi

```mermaid
flowchart LR
  U[Browser / PWA / APK Capacitor] -->|HTTPS| C[Caddy 2 + Let's Encrypt]
  C -->|/api/*| API[Go API :8080]
  C -->|/*| WEB[Next.js :3000]
  API --> PG[(PostgreSQL 16)]
  API --> RD[(Redis 7)]
  WK[Go Worker] --> PG
  WK --> RD
  API --> FS[(Uploads lokal)]
```

## 3. Anggaran RAM (1 vCPU / 2 GB)
| Proses | Perkiraan |
| --- | --- |
| OS + Caddy | ~150 MB |
| PostgreSQL (`shared_buffers=128MB`, `max_connections=30`) | ~250 MB |
| Redis (`maxmemory=128mb`, noeviction) | ~80–130 MB |
| Go API + Go Worker | ~80–120 MB |
| Next.js (`--max-old-space-size=384`) | ~250–350 MB |
| Headroom | ~1 GB |

Jika VPS 1 GB + swap: turunkan `NODE_OPTIONS=--max-old-space-size=256`, Redis `maxmemory=64mb`, PG `shared_buffers=64MB`.

## 4. Build Web + APK
Lihat [`DEPLOY.md`](./DEPLOY.md) untuk urutan lengkap: push repo → setup VPS → isi `.env` → `deploy-vps.ps1` → GitHub Secrets → workflow `Build APK nasibWNI`.

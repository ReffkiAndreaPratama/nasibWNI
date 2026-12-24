# Technology Stack — nasibWNI

## 1. Frontend (Web Client)
| Kategori | Teknologi | Peran & Alasan |
| :--- | :--- | :--- |
| Framework | Next.js (App Router) | SEO landing page kuat, struktur route bersih, performa tinggi |
| Library & Bahasa | React 19 + TypeScript (`strict`) | Keamanan tipe data dan produktivitas komponen |
| Styling | Tailwind CSS v4 | Pengembangan UI responsif (*mobile-first* & *desktop-first* CAT) |
| State & Data | TanStack Query + Zustand | Caching API, invalidasi *feed*/progres/status VIP, state timer ujian |
| Form & Validasi | React Hook Form + Zod | Validasi form Verifikasi Tahap 2, modal profil, report, admin |
| Visualisasi Grafik | `recharts` | Grafik tren skor, *bar/radar* sub-topik (User & Mentor) |
| Face Proctoring | `@mediapipe/tasks-vision` | Deteksi wajah 100% *client-side* tanpa beban stream di server |
| Real-Time Chat | Native Browser `WebSocket` API | Koneksi DM *real-time* dengan *auto-reconnect* |
| Icon | `lucide-react` | Ringan, konsisten |
| PDF Hasil Evaluasi | Print-friendly React view (Browser PDF) | Beban RAM VPS nol; API data tetap terkunci bila `allow_pdf_export == false` |

## 2. Backend (API Server & Worker)
| Kategori | Teknologi | Peran & Alasan |
| :--- | :--- | :--- |
| Bahasa | Go 1.22+ | Konkurensi tinggi, hemat RAM di VPS murah, *single binary* |
| Web Framework | Go Fiber (v2/v3) | Performa tinggi, gaya routing familiar, dukungan WebSocket native |
| DB Driver & Query | `pgx/v5` + `sqlc` | SQL murni *type-safe*, aman SQLi, minim *overhead* ORM |
| Cache, Lock & Queue | Redis 7 (`go-redis/v9`) | Atomik `SETNX` + `DECR`/Lua *Daily Drop*, counter `Mini Packet` harian, cache `vip:active:*`, Pub/Sub DM, *rate limit*, antrean upload kisi-kisi |
| Migrasi Database | `golang-migrate` (atau `goose`) | Versioning skema database rapi & reproducible |
| Validasi Request | `go-playground/validator` | Validasi payload DTO di handler |
| Autentikasi | JWT (`HttpOnly`, `Secure`, `SameSite` Cookie) + Google OAuth2 | Aman dari XSS untuk sesi web Next.js |
| Ekspor CSV Mentor | Go standard `encoding/csv` | Streaming rekap nilai peserta cohort ringan |

## 3. Data, Vektor & Ekosistem AI
| Kategori | Teknologi | Peran & Alasan |
| :--- | :--- | :--- |
| Database Utama | PostgreSQL 16 | *Source of truth* ACID, *row lock* (`SELECT ... FOR UPDATE`), snapshot entitlement `user_vip_subscriptions`, analitik |
| Vector & Hybrid Search | **`pgvector`** + PostgreSQL `tsvector` (FTS) | *Embedding* korpus kisi-kisi/dokumen resmi & bank soal untuk *hybrid retrieval* dan deduplikasi semantik satu transaksi |
| LLM Provider | Gemini API (utama) + Groq (cadangan cepat) | Ekstraksi kisi-kisi, *draft* parafrasa/soal isomorfik TWK/TKP/TIU Verbal berformat JSON |
| Generator Numerik | Script deterministik (Go / Python) | Pembangkit soal & pembahasan TIU Numerik (termasuk perbandingan 2–3 data) 100% akurat matematis |
| Aset TIU Figural | Manual Figma / Parametric SVG Generator (ekspansi) | Penalaran matriks 3×3, serial, dan analogi gambar presisi tinggi (tanpa model gambar difusi) |
| Ekspansi Worker AI *(Opsional)* | Python FastAPI microservice (internal) | Parsing PDF kompleks / *embedding* lokal / generator numerik & SVG saat beban bertambah |
| Riset Lanjutan *(Phase 2)* | Fine-tuning QLoRA (Google Colab GPU T4) | Eksperimen generator varian isomorfik berbasis pasangan `parent_question_id` `VERIFIED` |

## 4. Infrastruktur & Layanan Pihak Ketiga
| Kategori | Teknologi | Peran |
| :--- | :--- | :--- |
| Containerization | Docker & Docker Compose | Lokal & deployment produksi yang seragam |
| Reverse Proxy / TLS | Caddy atau Nginx | HTTPS otomatis & proxy WebSocket (`/api/v1/chat/ws`) |
| Hosting MVP | 1 VPS Linux (Docker Compose: Go + PostgreSQL + Redis); Next.js di Vercel atau VPS yang sama | Biaya awal sangat hemat |
| Object Storage | Cloudflare R2 (S3-compatible) | Upload berkas PDF/DOCX kisi-kisi, gambar/SVG soal, avatar user |
| Payment Gateway | Midtrans (Snap / Core API) | **QRIS utama** untuk nominal mikro (`VIP Harian Rp7.500`, `Unlock Satuan Rp12.000`); **QRIS + VA** untuk nominal lebih besar (`VIP Mingguan Rp39.000` / *bundle*) via webhook idempotent |
| Anti-Bot | Cloudflare Turnstile | Melindungi registrasi, referral, *check-in*, dan *Daily Drop* dari *bot* |
| Email Transaksional | SMTP / Resend | Verifikasi email akun Tahap 1 & reset password |

## 5. Catatan Teknis Kunci
- **Snapshot Entitlement `VIP User`:** seluruh aturan tier (`is_unlimited_tryout`, `daily_tryout_cap`, `weekly_tryout_cap`, `unlimited_mini_packet`, `allow_review_unlock`, `allow_pdf_export`) disalin dari `user_vip_plans` ke `user_vip_subscriptions` saat pembayaran terkonfirmasi `PAID`, sehingga perubahan harga/fitur di masa depan tidak merusak hak pelanggan aktif.
- **Invalidasi Cache Cepat:** `vip:active:{uid}` disimpan di Redis (TTL 5–10 menit) dan wajib dihapus otomatis saat webhook `PAID` maupun aksi *revoke* admin.

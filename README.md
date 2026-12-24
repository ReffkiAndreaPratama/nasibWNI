# nasibWNI — Platform Latihan, Tryout CAT & Komunitas SKD CPNS

**nasibWNI** (oleh **Titik Nol Nara**) adalah platform berbasis web untuk latihan dan simulasi **SKD CPNS (TWK, TIU, TKP)** sesuai kisi-kisi terbaru **KepmenPANRB No. 674 Tahun 2026**. Platform ini memadukan simulasi ujian CAT berintegritas (*client-side face proctoring*), komunitas belajar harian ala **Threads** dengan kompetisi **Daily Drop**, *direct message* (DM) *real-time*, paket langganan **`VIP User` (Harian / Mingguan)**, kemitraan **`VIP Mentor / Bimbel`** (*seat-limited*), *progress tracking* terperinci, serta pipeline pembuatan bank soal otomatis dari berkas kisi-kisi ke dalam **paket kategori 5 soal acak**.

## Fitur Utama
- **Simulasi CAT & Latihan Paket 5 Soal:** mendukung *Mini Packet* (5 soal acak per sub-topik) dan *Full Tryout* (110 soal = 22 paket kategori: 6 TWK + 7 TIU + 9 TKP, durasi 100 menit / 130 menit disabilitas sensorik netra).
- **Face Proctoring (Client-Side):** pemantauan kamera langsung di browser via MediaPipe (`Mode Ranked` vs `Mode Casual`) tanpa mengirim *stream* video ke server.
- **Upload Kisi-kisi & Bank Soal RAG:** admin mengunggah PDF/DOCX/CSV/JSON kisi-kisi atau soal; *background worker* mengekstrak, memetakan ke kisi-kisi 2026, mengecek duplikasi semantik (`pgvector`), dan merakit **paket kategori tepat 5 soal** (`DRAFT_REVIEW` → `PUBLISHED`).
- **Komunitas ala Threads & *Daily Drop*:** *feed* diskusi sosial, *follow/following*, *spoiler-free* 1 soal gratis setiap hari pukul **20.00 WIB** dengan hadiah kredit untuk **10 pemenang tercepat**.
- **Akun 2 Tahap & DM Real-Time:** registrasi *soft-gate* (`STAGE_1_BASIC`) → lengkapi data diri (`STAGE_2_VERIFIED`) untuk menerbitkan kode referral & mencairkan bonus pengundang, edit bio, dan chatting 1-on-1 via WebSocket (*Message Request*).
- **Monetisasi Hibrida (`VIP User`, Kredit & Unlock Satuan):**
  - 3x tryout gratis awal + kredit dari *check-in*/referral/*Daily Drop* (khusus tryout, tidak bisa membuka paywall/VIP).
  - **Skor akhir, status *passing grade*, dan grafik sub-topik selalu gratis** di semua tier.
  - **`VIP User` Harian (`Rp7.500` / 24 jam):** hingga 3 *Full Tryout*/hari & bebas *Mini Packet* (pembahasan & PDF terpisah).
  - **`VIP User` Mingguan (`Rp39.000` / 7 hari):** hingga 7 *Full Tryout*/minggu (maks. 2/hari), bebas *Mini Packet*, dan **bundling baca pembahasan di web** (dengan *watermark* `@username`; ekspor PDF tetap terpisah).
  - **Unlock Satuan (`Rp12.000` / paket):** akses permanen baca pembahasan web + **unduh PDF** untuk 1 sesi (via Midtrans QRIS/VA).
- **Pelaporan, Moderasi Admin & Audit Log:** tombol lapor di *thread*/komentar, *auto-hide* pada 5 pelapor unik `STAGE_2_VERIFIED`, panel eksekusi sanksi admin, dan pencatatan audit wajib.
- **Kemitraan `VIP Mentor / Bimbel`:** paket B2B *seat-limited* dengan kode undangan, persetujuan *opt-in* riwayat publik, analitik kelas, 3 indikator *Early Warning*, *tracking* anak bimbingan, dan kirim catatan evaluasi (`mentor_feedbacks`).

## Struktur Monorepo
```text
nasibwni/
├── frontend/              # Next.js (App Router), React 19, TypeScript, Tailwind CSS v4
├── backend/               # Go 1.22+ (Fiber, pgx/v5, sqlc, Redis, WebSocket)
├── docs/                  # PRD.md, DESIGN.md, TECH_STACK.md, ARCHITECTURE.md, DATABASE.md, TASKS.md
├── docker-compose.yml     # PostgreSQL 16 (pgvector) + Redis 7
├── AGENTS.md              # Aturan wajib AI coding agent
└── README.md
```

## Prasyarat Lokal
- Node.js 20+ & npm/pnpm
- Go 1.22+
- Docker & Docker Compose
- `sqlc` dan `golang-migrate` (atau `goose`)

## Cara Menjalankan di Lokal
1. **Jalankan PostgreSQL 16 (`pgvector`) dan Redis 7:**
   ```bash
   docker compose up -d postgres redis
   ```
2. **Jalankan migrasi, seed & Backend Go Fiber:**
   ```bash
   cd backend
   cp .env.example .env
   migrate -path internal/database/migrations -database "$DATABASE_URL" up
   go run ./cmd/api/main.go
   ```
   Untuk mengaktifkan pemrosesan asinkron upload kisi-kisi PDF & RAG, jalankan worker di terminal terpisah:
   ```bash
   go run ./cmd/worker/main.go
   ```
   API aktif di `http://localhost:8080`.
3. **Jalankan Frontend Next.js:**
   ```bash
   cd frontend
   cp .env.example .env.local
   npm install
   npm run dev
   ```
   Web aktif di `http://localhost:3000`.

## Variabel Lingkungan Utama
- **Backend (`backend/.env`):**
  - `APP_ENV`, `APP_PORT`, `CORS_ORIGIN`
  - `DATABASE_URL`, `REDIS_URL`, `JWT_SECRET`
  - `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `SMTP_URL`
  - `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`
  - `GEMINI_API_KEY`, `GROQ_API_KEY`
  - `MIDTRANS_SERVER_KEY`, `MIDTRANS_IS_PRODUCTION`
  - `TURNSTILE_SECRET_KEY`
- **Frontend (`frontend/.env.local`):**
  - `NEXT_PUBLIC_API_URL`, `NEXT_PUBLIC_WS_URL`
  - `NEXT_PUBLIC_TURNSTILE_SITE_KEY`, `NEXT_PUBLIC_MIDTRANS_CLIENT_KEY`

## Lisensi & Legalitas Bank Soal
Seluruh bank soal komersial di **nasibWNI** dibangun secara orisinal mengacu pada kisi-kisi resmi publik (**KepmenPANRB No. 674 Tahun 2026**) dan dokumen regulasi negara bebas hak cipta (UUD 1945, UU terkait ASN/Bela Negara/Tipikor, EYD V). Dilarang menyalin atau mem-parsing soal berhak cipta milik platform tryout lain maupun repo berbatasan non-komersial ke dalam fitur berbayar.

## Status Proyek
Spesifikasi produk, harga hibrida `VIP User`, skema database, dan arsitektur teknis final siap masuk **Phase 0 (Setup Infrastruktur, Migrasi `001_init.sql` & Seed Data)**. Lihat `TASKS.md` untuk urutan pengerjaan MVP.

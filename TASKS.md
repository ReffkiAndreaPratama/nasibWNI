# TASKS — Roadmap & Daftar Pekerjaan: nasibWNI

| Field | Nilai |
| --- | --- |
| Versi dokumen | 1.1 (Planning — **Profil Ringan / Small-VPS**) |
| Status | Rancangan; **belum ada pekerjaan implementasi yang dimulai** |
| Estimasi | MVP 6–8 minggu (tim kecil 1–2 developer + 1 reviewer/kurator konten); V2 1–2 bulan; V3 2–3 bulan |
| Referensi terkait | `PRD.md`, `DESIGN.md`, `TECH_STACK.md`, `ARCHITECTURE.md`, `DATABASE.md`, `AGENTS.md` |

## 1. Roadmap Tingkat Tinggi

```mermaid
gantt
  title Roadmap nasibWNI (perkiraan, sebelum persetujuan)
  dateFormat YYYY-MM-DD
  axisFormat %W
  section Fondasi
  Gate persetujuan planning dan verifikasi regulasi :milestone, g0, 2026-12-28, 0d
  Setup repo, env, systemd/Docker, auth & RBAC :t1, 2026-12-29, 10d
  Skema DB, migrasi, seed & admin inti         :t2, after t1, 7d
  section MVP — Pilar Akademik
  Bank soal, filter, pencarian & latihan       :t3, after t2, 10d
  Tryout, scoring engine & pembahasan          :t4, after t3, 10d
  section MVP — Pilar Komunitas
  Post, media, like, komentar, follow          :t5, after t2, 12d
  Feed, hashtag, notifikasi & SSE              :t6, after t5, 8d
  section MVP — Penutup
  Dashboard, moderasi, hardening & launch      :t7, after t4, 10d
  Gate peluncuran MVP                          :milestone, g1, after t7, 0d
  section V2
  Repost, trending, grafik, dark mode, R2      :v2, after g1, 45d
  section V3
  Monetisasi & analitik lanjutan               :v3, after v2, 60d
```

> Tanggal di diagram adalah **ilustrasi relatif** setelah persetujuan; jadwal final ditetapkan pemilik proyek. Tugas akademik & komunitas dapat berjalan paralel bila tim ≥ 2 orang.

## 2. Prioritas & Definisi

| Prioritas | Arti |
| --- | --- |
| **P0** | Wajib ada di MVP; tanpa ini produk tidak bisa diluncurkan |
| **P1** | V2 — meningkatkan retensi & kedalaman pengalaman |
| **P2** | V3 — pertumbuhan & monetisasi, tidak mengganggu MVP |

**Definition of Done (DoD) per task:** backend Go di `backend/` (`go build ./...` & `go test ./...` lolos), frontend di `frontend/` (`npm run typecheck` & `npm run build` lolos), RBAC & validasi diterapkan, dokumentasi root diperbarui bila ada perubahan spesifikasi, tidak ada secret di git, dan sudah direview.

## 3. Pembagian Pekerjaan per Area

### 3.1 UI/UX & Design System
| ID | Pekerjaan | Prioritas | Dependensi | Estimasi |
| --- | --- | --- | --- | --- |
| UX-01 | Setup font woff2 subset self-host, CSS token `DESIGN.md`, Tailwind v4, komponen primitives, RSC-by-default & budget JS ≤ 130 KB gzip | P0 | Gate planning | 3 hr |
| UX-02 | Layout 3-kolom desktop + bottom nav mobile + header responsif | P0 | UX-01 | 2 hr |
| UX-03 | Halaman Landing, Auth (login/register/lupa/reset/verifikasi) | P0 | UX-02, BE-01 | 3 hr |
| UX-04 | Halaman Feed, Komposer, Detail Post, Jelajahi, Profil Komunitas | P0 | UX-02, BE-05 | 5 hr |
| UX-05 | Halaman Bank Soal, Sesi Latihan & Pembahasan | P0 | UX-02, BE-03 | 4 hr |
| UX-06 | Halaman Daftar Tryout, Ujian (timer + grid nomor), Hasil & Pembahasan | P0 | UX-02, BE-04 | 5 hr |
| UX-07 | Dashboard, Notifikasi, Pengaturan Akun | P0 | UX-02, BE-06 | 3 hr |
| UX-08 | Panel Admin & Moderasi | P0 | UX-02, BE-07 | 3 hr |
| UX-09 | Dark mode, empty state lanjutan, micro-interaction | P1 | UX-01..08 | 3 hr |
| UX-10 | Adaptasi APK: PWA manifest + service worker ringan, safe-area, status bar & back button Capacitor (`DESIGN.md` §7.2) | P0 | UX-01..08, INF-11 | 2 hr |

### 3.2 Backend & API
| ID | Pekerjaan | Prioritas | Dependensi | Estimasi |
| --- | --- | --- | --- | --- |
| BE-01 | Auth.js v5 Credentials + Argon2id (`m=19 MiB`) + session DB + verifikasi/reset email + middleware RBAC + CSRF Origin check | P0 | DB-01, INF-02 | 4 hr |
| BE-02 | Rate limiting Redis (`INCR+EXPIRE`) & validasi terpusat + error envelope + cache Redis | P0 | INF-01 | 2 hr |
| BE-03 | API bank soal (kategori, materi, filter, pencarian `pg_trgm`, sesi latihan, penanda, favorit, riwayat, lapor soal) | P0 | DB-02, BE-02 | 5 hr |
| BE-04 | API tryout: buat attempt, autosave, timer guard, submit idempoten, **scoring engine murni + tes unit**, hasil & pembahasan | P0 | DB-03, BE-02 | 6 hr |
| BE-05 | API komunitas: post + upload gambar, like, komentar/balasan, bookmark, follow/block/mute, hashtag, pencarian, laporan | P0 | DB-04, BE-02, INF-03 | 7 hr |
| BE-06 | Feed (Mengikuti + Untuk Kamu) + cache Redis, notifikasi + SSE via Redis Pub/Sub | P0 | BE-05, INF-01 | 4 hr |
| BE-07 | Admin CRUD (pengguna, kategori/materi, soal, pembahasan, tryout, profil penilaian), moderasi, pengumuman, audit log | P0 | BE-01..05 | 5 hr |
| BE-08 | Dashboard ringkasan & rekomendasi latihan dasar + rollup harian | P0 | DB-05, BE-03, BE-04 | 3 hr |
| BE-09 | Repost (+notifikasi `POST_REPOST`), trending topic 24 jam (`TRENDING_REFRESH`), upload foto profil | P0 | BE-05, BE-06, INF-03 | 3 hr |
| BE-12 | Feed rekomendasi berbasis minat lanjutan & thread panjang | P1 | BE-09 | 3 hr |
| BE-10 | OAuth Google, ekspor data pengguna, antrean pengumuman massal | P1 | BE-01, BE-07 | 3 hr |
| BE-11 | Payment gateway & langganan non-intrusif (jika disetujui) | P2 | BE-07, keputusan owner | 7 hr |

### 3.3 Database & Data
| ID | Pekerjaan | Prioritas | Dependensi | Estimasi |
| --- | --- | --- | --- | --- |
| DB-00 | **Verifikasi dokumen resmi KepmenPANRB/BKN** untuk komposisi soal, bobot & ambang batas; tandai hasil verifikasi di `scoring_profiles.notes` | P0 | Gate planning | 1 hr |
| DB-01 | `backend/migrations/*.up.sql` lengkap sesuai `DATABASE.md` + `run.sh` + ekstensi `citext`/`pg_trgm` | P0 | INF-02 | 3 hr |
| DB-02 | Seed kategori (TWK/TIU/TKP), ±21 materi kisi-kisi, profil penilaian baseline, akun `SUPER_ADMIN` dari env | P0 | DB-00, DB-01 | 2 hr |
| DB-03 | Kurasi & penulisan soal orisinal + pembahasan (target awal ≥ 300 soal untuk MVP, 1 paket tryout lengkap) | P0 | DB-02 | 15 hr |
| DB-04 | Index performance, query EXPLAIN ANALYZE untuk feed & pencarian, job rekonsiliasi counter | P0 | BE-05, BE-06 | 2 hr |
| DB-05 | Tabel/fungsi rollup `user_activity_daily` & optimasi dashboard | P0 | DB-01 | 1 hr |

### 3.4 Infrastruktur, Keamanan & QA
| ID | Pekerjaan | Prioritas | Dependensi | Estimasi |
| --- | --- | --- | --- | --- |
| INF-01 | Docker Compose root (Go API + worker + Next.js + PostgreSQL + Redis + Caddy) + `.env.prod.example` + tuning PG | P0 | Gate planning | 2 hr |
| INF-02 | Provisioning VPS kecil (setelah pembelian disetujui): Ubuntu hardening, SSH key, UFW, fail2ban, Caddy + SSL (`flush_interval -1`), secret | P0 | Keputusan owner | 2 hr |
| INF-03 | `StorageService` Go lokal (magic-byte check, UUID, kuota 5 MB / avatar 2 MB) | P0 | INF-01 | 2 hr |
| INF-04 | Go worker (`cmd/worker`) + antrean Redis (`LIST` + delayed `ZSET`): auto-submit tryout, trending, email, counter/rollup | P0 | INF-01, DB-01 | 3 hr |
| INF-05 | Backup `pg_dump \| zstd` harian + offsite + **restore drill**, rotasi log, Uptime Kuma eksternal + alert (Netdata opsional ≥ 2 GB) | P0 | INF-02 | 2 hr |
| INF-06 | Tes keamanan: RBAC matrix, CSRF, rate limit, XSS, upload malicious file, SQL injection | P0 | BE-01..07 | 2 hr |
| INF-07 | Tes otomatis: Vitest (scoring engine, auth, validasi, worker/jobs) + Playwright (registrasi, latihan, tryout submit, post & interaksi, moderasi) + load test ringan di target 1 GB/2 GB + cek initial JS | P0 | BE-01..08 | 4 hr |
| INF-08 | Kebijakan Privasi, Aturan Komunitas, halaman Tentang & info regulasi SKD | P0 | Gate planning | 1 hr |
| INF-09 | Migrasi upload ke S3/R2 + varian gambar tambahan (jika diperlukan) | P1 | INF-03, BE-06 | 3 hr |
| INF-10 | Opsional saat skala naik: tambah replika Go API/worker & read-replica PostgreSQL | P2 | INF-05, metrik beban | 3 hr |
| INF-11 | Capacitor 7: `capacitor.config.ts`, `npx cap add android`, network security config, GitHub Actions `apk.yml` untuk build APK | P0 | Gate planning | 2 hr |

> Estimasi dalam **hari kerja** (hr = hari), bukan jam. Bila dikerjakan 1 orang, urutkan berdasarkan dependensi; bila 2 orang, Pilar Akademik (BE-03/04 + UX-05/06) dan Pilar Komunitas (BE-05/06 + UX-04) dapat paralel setelah fondasi selesai.

## 4. Checklist Implementasi MVP (Urutan Eksekusi)

### Gate 0 — Sebelum Coding
- [ ] Pemilik proyek menyetujui seluruh dokumentasi root (9 file `.md`)
- [ ] Verifikasi resmi regulasi SKD terbaru (KepmenPANRB/BKN) selesai & dicatat
- [ ] Keputusan provider VPS, domain, dan penyedia SMTP ditetapkan
- [ ] Repositori `nasibWNI` dibuat; struktur `backend/`, `frontend/`, `deploy/`, `.github/workflows/` di-commit

### Fase 1 — Fondasi
- [ ] `INF-01` Setup systemd native / Docker Compose ringan & env example
- [ ] `DB-01` Skema & migrasi awal
- [ ] `BE-01` Auth, session, verifikasi/reset email, RBAC & CSRF
- [ ] `BE-02` Rate limit, Zod, error envelope
- [ ] `INF-03` StorageService lokal
- [ ] `INF-04` Worker & antrean dasar
- [ ] `UX-01`, `UX-02`, `UX-03` Design system, layout & halaman auth

### Fase 2 — Pilar Akademik
- [ ] `DB-00`, `DB-02`, `DB-03` Regulasi terverifikasi, seed & soal orisinal awal
- [ ] `BE-03` + `UX-05` Bank soal, latihan, pembahasan, penanda, favorit, lapor
- [ ] `BE-04` + `UX-06` Tryout, timer, autosave, scoring engine + tes unit, hasil & pembahasan

### Fase 3 — Pilar Komunitas
- [ ] `BE-05` + `UX-04` Post, gambar, like, komentar/balasan, follow/block/mute, hashtag, lapor
- [ ] `BE-06` Feed Mengikuti/Untuk Kamu, notifikasi & SSE + fallback polling
- [ ] `BE-09` Repost, trending topic & upload foto profil

### Fase 4 — Penutup MVP
- [ ] `BE-07` + `UX-08` Admin CRUD, moderasi, pengumuman, audit log
- [ ] `BE-08` + `DB-05` + `UX-07` Dashboard, target belajar, notifikasi UI, pengaturan akun
- [ ] `DB-04` Index & query tuning
- [ ] `INF-02`, `INF-05` VPS produksi, SSL, backup & restore drill
- [ ] `INF-06`, `INF-07`, `INF-08` Security test, E2E & load test, kebijakan privasi & aturan komunitas
- [ ] `INF-11`, `UX-10` PWA manifest & konfigurasi Capacitor/Android + uji build APK
- [ ] **Gate 1 — Peluncuran MVP** (smoke test produksi, monitoring aktif, tim moderasi siap, APK ter-build)

### Fase 5 — V2 (setelah MVP stabil ≥ 2 minggu)
- [ ] `BE-09` Repost, trending, rekomendasi lanjutan
- [ ] `UX-09` Dark mode & penyempurnaan UX dari feedback pengguna
- [ ] Grafik nilai lanjutan, kuis harian, ekspansi paket tryout
- [ ] `INF-09` R2/S3, `BE-10` OAuth & ekspor data

### Fase 6 — V3 (setelah retensi & konten matang)
- [ ] Keputusan model monetisasi & `BE-11`
- [ ] Analitik prediktif, pencapaian/badge, API publik (opsional)
- [ ] Evaluasi aplikasi mobile native bila permintaan pengguna signifikan

## 5. Dependensi Kritis (Urutan Wajib)

```mermaid
flowchart LR
  G0[Persetujuan planning] --> INF01[Setup ringan & env]
  G0 --> DB00[Verifikasi regulasi]
  INF01 --> DB01[Skema & migrasi]
  DB01 --> AUTH[Auth + RBAC + CSRF]
  AUTH --> BE3[Bank soal & latihan]
  AUTH --> BE5[Komunitas]
  DB00 --> BE4[Tryout & scoring engine]
  BE3 --> BE4
  BE5 --> BE6[Feed + notifikasi + SSE]
  BE3 --> DASH[Dashboard]
  BE4 --> DASH
  BE6 --> BE7[Admin & moderasi]
  BE4 --> INF05[Backup & restore drill]
  BE7 --> G1[Gate peluncuran MVP]
  DASH --> G1
  INF05 --> G1
```

## 6. Hal-Hal yang Masih Membutuhkan Keputusan Pemilik Proyek

| # | Keputusan | Rekomendasi dari Planning | Dampak bila belum diputuskan |
| --- | --- | --- | --- |
| 1 | Penyedia VPS & region | Minimum 1 vCPU / 1 GB + swap / 25 GB; **disarankan 1 vCPU / 2 GB / 30–40 GB NVMe**, latensi rendah ke Indonesia; mode deploy: systemd native (1 GB) vs Docker (≥ 2 GB) | `INF-02` & peluncuran tertunda |
| 2 | Domain & SMTP transaksional | Domain `.id`/`.com`, Resend/SES/SMTP dengan SPF-DKIM | Verifikasi email & reset password tidak bisa diuji produksi |
| 3 | Konfirmasi dokumen resmi SKD terbaru | Verifikasi KepmenPANRB/BKN sebelum seed `scoring_profiles` | Risiko salah ambang batas/komposisi soal |
| 4 | Siapa penulis & reviewer soal orisinal | Pemilik proyek + 1 kurator; ≥ 300 soal untuk MVP | Bank soal kosong → MVP tidak berguna |
| 5 | Model moderasi awal | 1 admin + 1–2 moderator, SLA tinjau laporan 1×/hari | Risiko konten tidak tertangani saat trafik naik |
| 6 | Target peluncuran & strategi akuisisi awal | Soft launch ke komunitas kecil CPNS terlebih dahulu | Tidak ada baseline feedback untuk V2 |
| 7 | Setuju tidak ada monetisasi di MVP | Ya (monetisasi V3) | Bila ingin berbayar sejak awal, PRD & Admin harus direvisi |
| 8 | Kebijakan penghapusan akun & retensi data | Soft delete 30 hari + ekspor data V2 | Kewajiban privasi perlu ditetapkan sebelum launch |
| 9 | Signing keystore Android & distribusi APK | Keystore release disimpan aman di GitHub Secrets / VPS; build debug via CI tanpa keystore | Rilis Play Store / sideload release tertunda sampai keystore disiapkan |

## 7. Aturan Perubahan

Setiap perubahan cakupan, arsitektur, atau skema data **wajib memperbarui dokumentasi root terlebih dahulu**, lalu dieksekusi di `backend/` atau `frontend/`. Lihat `AGENTS.md` untuk aturan lengkap AI coding agent.

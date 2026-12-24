# Roadmap & Task Checklist MVP — nasibWNI (Nara Grup)

## Phase 0 — Infrastruktur, Skema Database & Seed Data
- [ ] Setup monorepo `frontend/`, `backend/`, `docker-compose.yml` (PostgreSQL 16 `pgvector/pgvector:pg16` + Redis 7).
- [ ] Buat migrasi `001_init.sql` (seluruh tabel, `vector`, FTS `tsvector`, `user_vip_plans`, `user_vip_subscriptions`, `idx_exam_sessions_one_active`, partial unique index, dan CHECK constraint).
- [ ] Masukkan seed **`user_vip_plans`**: **`VIP_DAILY` (`Rp7.500`, 3/hari, review/PDF `false`)** dan **`VIP_WEEKLY` (`Rp39.000`, 7/minggu maks. 2/hari, review web `true`, PDF `false`)**.
- [ ] Konfigurasi `sqlc.yaml` dan generate query boilerplate pertama.
- [ ] Siapkan adapter Cloudflare R2, SMTP, Gemini API/Groq, Midtrans, dan Turnstile di `internal/pkg/`.
- [ ] Buat seeder awal: 1 akun `ADMIN`, korpus `knowledge_chunks` awal (KepmenPANRB 674/2026, UUD 1945, EYD V), dan **600–650 soal `VERIFIED` awal** (cukup untuk 5 paket Tryout × 110 soal + cadangan *Daily Drop* 1 bulan).

## Phase 1 — Autentikasi 2 Tahap, Profil Sosial & Kredit
- [ ] Implementasi register/login Email (verifikasi email) & Google OAuth (`JWT HttpOnly Cookie`).
- [ ] Middleware RBAC (`USER`, `MENTOR`, `ADMIN`), `RequireStage2Verified()`, `account_status`, dan `ratelimit`.
- [ ] Form & API **Verifikasi Tahap 2** (`/verify-profile`) dalam 1 transaksi DB (simpan data diri, terbitkan `referral_code`, cairkan `+5` pengundang dengan batas 20 klaim/bulan).
- [ ] Modul `credit`: `credit_transactions`, `POST /credits/checkin` (`+1`, bonus `+2` per kelipatan streak 7 hari).
- [ ] Halaman `/u/[username]`, modal `ProfileEditModal` (kunci `birth_date` & `gender`, batas edit nama 1x/30 hari), `VipBadge`, sistem `user_follows`, dan `user_blocks`.

## Phase 2 — Upload Kisi-kisi PDF, RAG & Paket Kategori 5 Soal
- [ ] Bangun API & UI `/admin/blueprints` (`upload` ke R2 + Redis Queue `queue:blueprints` + *progress stepper*).
- [ ] Bangun `cmd/worker`: parser PDF/DOCX/CSV/JSON, *hybrid retrieval* (`pgvector` + `tsvector`), generator draf TWK/TKP/TIU Verbal (`AI_DRAFT` + `source_citation` + `parent_question_id`), generator deterministik TIU Numerik, dan penanda `needs_manual_asset` untuk TIU Figural.
- [ ] Implementasi deduplikasi semantik `question_embeddings` (*cosine similarity* ~0,85 → `DUPLICATE_SUSPECT`).
- [ ] Bangun perakitan otomatis **`category_packets` tepat 5 soal** (`DRAFT_REVIEW`), perhitungan `question_set_hash`, dan UI `/admin/packets` (kurasi, ganti 1 soal, `Publish`).
- [ ] Bangun `/admin/questions` (CRUD bank soal + modal generate varian isomorfik AI).

## Phase 3 — Engine CAT, `VIP User`, Midtrans, Proctoring & Progress
- [ ] Bangun modul `vip_user`: katalog plan, cache Redis `vip:active:{uid}`, validasi `SELECT ... FOR UPDATE` cap harian/mingguan, dan prioritas konsumsi (`USER_VIP` → `FREE_QUOTA` → `CREDIT`).
- [ ] Bangun `POST /practice/pull` (tarik paket 5 soal acak tanpa mengulang `question_set_hash`) + counter harian Redis **`practice:daily:{uid}:{YYYYMMDD}`** (Gratis `2`/hari, VIP *soft-cap* teknis `20`/hari).
- [ ] Bangun `POST /exams/start` (rakit 22 paket = 110 soal tanpa bentrok `question_id`/`parent_question_id`, batas 1 sesi `IN_PROGRESS`, hitung `attempt_no`, dan simpan snapshot `exam_session_items` dengan `allow_option_shuffle`).
- [ ] Integrasi **Midtrans** dengan *channel routing* (**QRIS utama** untuk `VIP_DAILY` Rp7.500 & `UNLOCK_REVIEW` Rp12.000; **QRIS + VA** untuk `VIP_WEEKLY` Rp39.000 / *bundle*) serta webhook idempotent (`UNIQUE order_id` + *auto-stacking* masa aktif + snapshot entitlement + notifikasi `VIP_USER_ACTIVATED`).
- [ ] Bangun UI `/vip` (status aktif, sisa jatah harian/mingguan, *notice auto-stacking* beda tier), `MiniPacketQuotaPill`, serta label transparan sumber akses pada tombol mulai tryout.
- [ ] Integrasi `@mediapipe/tasks-vision` (*client-side*) → `POST /exams/:id/proctor-log` (3 peringatan, pelanggaran ke-4 `FLAGGED`, `Mode Ranked` vs `Casual`).
- [ ] Transaksi `submit` mengisi snapshot **`exam_session_topic_stats`** (`earned_score`, `max_score`).
- [ ] Bangun modul `progress` (*shared service*), halaman `/progress` (`recharts`), dan `/results/[id]` (skor + sub-topik **terbuka gratis**; pembahasan web terbuka untuk `VIP Mingguan` & Unlock Satuan dengan **`ReviewWatermark`** `@username`; **PDF tetap terkunci** bila `is_pdf_unlocked == false`).

## Phase 4 — *Daily Drop*, Komunitas Threads, DM & Moderasi
- [ ] Scheduler **20.00 WIB** (rotasi Sen–Sel TWK, Rab–Kam TIU, Jum–Sab TKP, Min campuran) + transaksi atomik Redis `SETNX` + `DECR`/Lua Script untuk **10 pemenang tercepat (`+3` kredit)**.
- [ ] API & UI `/community` (*cursor pagination*, tab `Mengikuti`, `DailyDropCard` ter-pin *spoiler-free*, *live counter*, reply 1 level, upvote).
- [ ] Modul `chat`: canonical pair `conversations`, sistem ***Message Request***, WebSocket Hub + Redis Pub/Sub, UI `/messages` + badge *unread*.
- [ ] Fitur laporan user (`ReportModal`, anti-laporan ganda), ***auto-hide* 5 pelapor unik `STAGE_2_VERIFIED`**, serta panel `/admin/moderation`, `/admin/users` (sanksi `MUTED` isolasi sosial saja), `/admin/audit-logs`, dan `user_notifications`.

## Phase 5 — Panel Admin VIP, `VIP Mentor` (B2B) & QA Akhir
- [ ] Bangun UI **`/admin/vip-plans`** (CRUD plan `VIP User`, tabel subscriber aktif, aksi *revoke* darurat + `admin_audit_logs` + invalidasi cache Redis).
- [ ] Bangun modul `vip_mentor`: CRUD `vip_cohorts`, `invite_code`, transaksi `SELECT ... FOR UPDATE` untuk *seat limit* permanen, endpoint reset kursi darurat admin (kurang dari 24 jam & 0 tryout).
- [ ] Form redeem `VIP Mentor` dengan checkbox *opt-in* **`share_public_history`** (*unchecked* default) + toggle ubah izin di profil.
- [ ] Dashboard `/mentor`, ekspor CSV, analitik kelas, **3 flag *Early Warning*** (`INACTIVE_7D`, `SCORE_DROP_15`, `FAILED_PG_2X`), halaman detail anak bimbingan, dan transaksi **`mentor_feedbacks`** + notifikasi `MENTOR_FEEDBACK`.
- [ ] **Testing Wajib (QA):**
  - Load test (k6) 200+ request serentak ke `Daily Drop` → tepat hanya 10 pemenang.
  - Uji konkurensi klaim kursi `VIP Mentor` (20 request ke sisa 5 kursi) → tepat hanya 5 masuk.
  - Uji konkurensi cap harian `VIP User` (5 request serentak pada sisa jatah `1`) → tepat hanya 1 masuk.
  - Uji prioritas akses `VIP User`: `free_tryout_quota` & `credit_balance` **tidak terpotong** saat `VIP User` aktif.
  - Uji pemisahan pembahasan & PDF: `VIP_DAILY` tetap terkunci keduanya; `VIP_WEEKLY` membuka `is_review_unlocked` (ber-watermark `@username`) tapi `is_pdf_unlocked == false`; `UNLOCK_REVIEW` membuka keduanya permanen.
  - Uji batas *Mini Packet*: Gratis berhenti di `2`/hari; VIP berhenti di *soft-cap* teknis `20`/hari.
  - Uji webhook Midtrans ganda (*retry*) & *auto-stacking* (`VIP_DAILY` → `VIP_WEEKLY`).
  - Uji anti-sharing (`idx_exam_sessions_one_active`) & ranking (`attempt_no > 1` tidak masuk leaderboard nasional).
  - Uji isolasi role Mentor A vs B, `VIP_USER_ONLY` vs `VIP_MENTOR_ONLY`, dan privasi `share_public_history = false` (HTTP `403`).
  - Uji *edge case* *Early Warning* (hari ke-1 belum tryout, 1 tryout saja, turun tepat 15 vs 16 poin).
  - Uji akurasi agregasi TKP (1–5) vs TWK/TIU (5/0), `allow_option_shuffle = false`, & keamanan tidak ada kebocoran `birth_date`/`gender`/`email`/`is_correct`/`explanation`.
- [ ] Deploy produksi (1 VPS Docker Compose + Caddy HTTPS + backup PostgreSQL harian otomatis + monitoring error).

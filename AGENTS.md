# AI Coding Agent Rules & Instructions — nasibWNI

Aturan wajib bagi setiap AI coding agent saat membaca, merancang, menulis, atau memodifikasi kode pada repository **nasibWNI (Nara Grup)**.

## 1. Prinsip Umum
- Baca `PRD.md`, `ARCHITECTURE.md`, dan `DATABASE.md` sebelum membuat modul, endpoint, atau migrasi baru.
- Patuhi arsitektur **Modular Monolith**: pisahkan HTTP handler (`handler.go`), aturan bisnis (`service.go`), dan query database (`sqlc`). Dilarang menaruh query SQL atau aturan kredit/VIP/proctoring di handler.
- Buat perubahan seminimal dan sefokus mungkin pada task yang diminta. Jangan menghapus migrasi atau kode eksisting tanpa perintah eksplisit.

## 2. Aturan Backend (Go Fiber + PostgreSQL 16 + pgvector + Redis)
- Wajib memakai **`pgx/v5` + `sqlc`**; dilarang merangkai string query SQL secara manual. Setelah mengubah `.sql`, selalu jalankan `sqlc generate`.
- Gunakan **Database Transaction** untuk setiap perubahan yang menyentuh lebih dari satu tabel atau saldo:
  - Verifikasi Tahap 2 + terbit `referral_code` + cairkan bonus pengundang (`credit_transactions` + `users.credit_balance`).
  - `check-in`, `TRYOUT_SPEND`, dan pemenang `Daily Drop`.
  - Mulai *Full Tryout* (`USER_VIP` cap/kuota, `FREE_QUOTA`, atau `CREDIT`).
  - Webhook Midtrans `PAID` (`UNLOCK_REVIEW` / `VIP_USER_SUB` + *auto-stacking* + `user_notifications`).
  - `submit exam` + agregasi `exam_session_topic_stats`.
  - Redeem `VIP Mentor` (`SELECT ... FOR UPDATE`) + `used_seats`.
  - Eksekusi moderasi admin + `admin_audit_logs` + `user_notifications`.
  - Kirim `mentor_feedbacks` + `user_notifications`.
- **Anti-Race Condition *Daily Drop*:** dilarang memakai `SELECT COUNT(*) < 10` di PostgreSQL. Wajib memakai Redis `SETNX` + `DECR`/Lua script.
- **Zero Heavy Parsing di HTTP Handler:** dilarang mem-parsing PDF/DOCX atau memanggil API LLM secara sinkron pada endpoint upload; wajib didorong ke Redis Queue (`queue:blueprints`) dan diproses oleh `cmd/worker`.
- **Format JSON & Error:** gunakan helper `internal/pkg/response` dan tangani setiap `error` Go secara eksplisit (dilarang diabaikan dengan `_`).

## 3. Aturan Frontend (Next.js + React 19 + TypeScript + Tailwind v4)
- Gunakan TypeScript *strict mode* tanpa `any`.
- Pisahkan `Navbar`, `Sidebar`, `Footer`, dan `Modal` dari halaman utama. Utamakan **Modal Pop-up** untuk aksi tambah/edit ringan.
- Gunakan **Light Mode** dan token warna di `DESIGN.md` (termasuk `vip-gold` `#D97706` untuk status VIP); gunakan `JetBrains Mono` (`tabular-nums`) untuk timer dan skor.
- Utamakan *mobile-first* untuk `/community`, `/vip`, `/u/[username]`, `/messages`, dan `/progress`; optimalkan layar desktop untuk `/exam/[sessionId]` dan `/admin/*`.
- **Watermark Review Web:** setiap halaman pembahasan soal yang terbuka (`is_review_unlocked == true`) wajib merender komponen **`ReviewWatermark`** tipis berisi `@username`.
- **Privasi *Face Proctoring*:** deteksi wajah dijalankan 100% *client-side* (`@mediapipe/tasks-vision`). Dilarang mengirim frame gambar atau stream video webcam ke backend.

## 4. Aturan Integritas Domain & Keamanan (WAJIB)
1. **Anti-Leak Kunci & Pembahasan:** endpoint soal aktif (`/practice/pull`, `/exams/:id`, `/dailydrop/today`) dilarang mengirim `is_correct`, `score_weight`, atau `explanation` sebelum sesi selesai / user menjawab *Daily Drop*.
2. **Paywall Dua Lapis (`Review Web` vs `PDF`) & Sub-topik Gratis:**
   - **Jangan** memblokir `exam_session_topic_stats` di balik paywall (grafik sub-topik wajib gratis).
   - **Pisahkan pemeriksaan server** antara `is_review_unlocked` (pembahasan web) dan `is_pdf_unlocked` (data ekspor PDF). Pada `VIP_WEEKLY`, `is_review_unlocked` bernilai `true` sedangkan `is_pdf_unlocked` **tetap `false`** kecuali ada order `UNLOCK_REVIEW` `PAID` atau hak `VIP Mentor`.
   - Kredit tidak boleh dipakai membeli `VIP User` maupun membuka pembahasan/PDF.
3. **Pemisahan Tegas `VIP User` vs `VIP Mentor`:** gunakan `user_vip_plans`/`user_vip_subscriptions` (`VIP_USER_ONLY`) dan `vip_cohorts`/`vip_cohort_members` (`VIP_MENTOR_ONLY`). Kepemilikan `VIP User` **dilarang** membuka paket `VIP_MENTOR_ONLY` maupun dashboard `/mentor`.
4. **Snapshot Entitlement, Prioritas Pemotongan & *Anti-Sharing*:**
   - Dilarang membaca ulang `user_vip_plans` untuk mengecek hak pelanggan aktif; wajib gunakan snapshot di `user_vip_subscriptions` dengan `SELECT ... FOR UPDATE`.
   - Urutan konsumsi wajib paket `PUBLIC`: `USER_VIP` → `FREE_QUOTA` → `CREDIT`.
   - Wajib menegakkan maks. 1 sesi `IN_PROGRESS` aktif per user (`idx_exam_sessions_one_active`) dan hanya `attempt_no = 1` + `mode = 'RANKED'` + `proctor_status = 'CLEAN'` yang masuk Papan Peringkat Nasional.
5. **Webhook Midtrans Idempotent, *Auto-Stacking* & *Channel Routing*:**
   - Wajib verifikasi *signature key*, kunci baris `orders` (`FOR UPDATE`), dan jaga idempotency lewat `UNIQUE order_id` di `user_vip_subscriptions`.
   - Hitung `starts_at` dari waktu kedaluwarsa aktif terjauh milik user (*auto-stacking*) dan invalidasi cache Redis `vip:active:{uid}`.
   - Arahkan QRIS sebagai metode utama untuk transaksi mikro (`VIP_DAILY` Rp7.500 & `UNLOCK_REVIEW` Rp12.000); izinkan QRIS + VA untuk `VIP_WEEKLY` Rp39.000 / *bundle*.
6. **Batas Harian *Mini Packet*:** enforce counter Redis `practice:daily:{uid}:{YYYYMMDD}` (`2`/hari untuk User Gratis; *soft-cap* teknis `20`/hari untuk `VIP User`).
7. **Verifikasi 2 Tahap & Batas Referral:** dilarang menerbitkan `referral_code`, mencairkan bonus, atau mengizinkan checkout VIP selama `account_stage != 'STAGE_2_VERIFIED'`. Wajib menegakkan batas 20 klaim referral/bulan per pengundang.
8. **Privasi Profil & Data Sensitif:** endpoint profil publik dan seluruh endpoint mentor dilarang mengembalikan `email`, `password_hash`, `birth_date`, `gender`, isi DM, maupun log mentah *proctoring*.
9. **Paket Kategori 5 Soal & Hash Unik:** setiap `category_packets` wajib tepat 5 `question_id` unik; dilarang menduplikasi teks baris `questions` hanya untuk mengubah urutan paket. Simpan urutan acak di `exam_session_items` saat sesi dibuat, hormati `allow_option_shuffle`, dan kecualikan `question_set_hash` yang pernah dikerjakan sebelum memutar ulang.
10. **Kurasi AI & Pipeline RAG:** hasil parser PDF atau AI wajib masuk sebagai `AI_DRAFT` / `DRAFT_REVIEW` (wajib ada `source_citation`, lolos cek kemiripan `pgvector` sebelum *approve*). Dilarang melakukan *blind auto-publish* ke `PUBLISHED`.
11. **Canonical Pair DM, Soft-Hide & Audit Moderasi:** urutkan ID (`user_low_id < user_high_id`), validasi JWT WebSocket, cek `user_blocks`/`MUTED`/*Message Request*/*rate limit*. Dilarang *hard `DELETE`* pada `threads`/`thread_replies`—selalu `is_hidden = true` + `admin_audit_logs`. *Auto-hide* dihitung hanya dari **5 pelapor unik `STAGE_2_VERIFIED`**. `MUTED` hanya mengisolasi akses sosial.
12. **VIP Mentor Seat Limit, Consent & Single Source of Truth `progress`:** wajib `SELECT ... FOR UPDATE` pada `vip_cohorts`; `used_seats` tidak otomatis berkurang saat `REVOKED` (reset admin hanya kurang dari 24 jam & 0 tryout). `share_public_history` wajib default **`false`**. Isolasi `/api/v1/mentor/*` dan validasi `session_id` pada `mentor_feedbacks`. Seluruh rumus grafik, *delta*, dan konstanta 3 flag *Early Warning* (`INACTIVE_7D`, `SCORE_DROP_15`, `FAILED_PG_2X`) terpusat di service `progress`. Dilarang meng-commit `.env` atau kredensial hardcode.

# System Architecture — nasibWNI

## 1. Pola Arsitektur
**nasibWNI** menggunakan pola **Modular Monolith** (pemisahan modul domain tegas dalam satu binary backend Go) dengan *background worker* asinkron untuk job berat (upload/analisis kisi-kisi PDF dan generasi *draft* soal RAG). Modul **`vip_user`** (langganan perorangan) dan **`vip_mentor`** (kemitraan B2B *seat-limited*) dipisahkan secara tegas untuk mencegah kebocoran otorisasi. Di sisi frontend, seluruh tombol dan elemen berulang mengikuti arsitektur **3 lapis komponen** yang terdokumentasi di **`docs/COMPONENTS.md`**.

## 2. Topologi Komponen
```text
Browser (Next.js + Tailwind v4 + Reusable UI + Recharts + MediaPipe + WebSocket)
        │  HTTPS / WSS (HttpOnly JWT Cookie)
        ▼
Caddy / Nginx Reverse Proxy
        │
        ▼
Go Fiber Backend (API + WebSocket Hub + Background Worker)
  ├── PostgreSQL 16 (+ pgvector & FTS tsvector)  ── Source of truth, entitlement snapshot, RAG
  ├── Redis 7                                    ── Atomic quota, mini-packet cap, VIP cache, Pub/Sub DM, Queue, Rate limit
  ├── Cloudflare R2                              ── PDF kisi-kisi, aset SVG/gambar soal, avatar
  ├── Gemini API / Groq                          ── Analisis kisi-kisi & AI_DRAFT soal
  ├── Midtrans (QRIS / VA + Webhook)             ── Unlock satuan, VIP Harian/Mingguan, bundle
  └── Cloudflare Turnstile                       ── Anti-bot endpoints sensitif
```

## 3. Struktur Folder Monorepo

### Backend (`backend/`)
```text
backend/
├── cmd/
│   ├── api/main.go                 # HTTP API + WebSocket Hub + graceful shutdown
│   └── worker/main.go              # Background worker queue (blueprint PDF, RAG, embedding)
├── internal/
│   ├── config/                     # Env config + konstanta Early Warning & Mini Packet cap
│   ├── database/
│   │   ├── postgres.go             # Connection pool pgxpool
│   │   ├── redis.go                # Client go-redis
│   │   ├── migrations/             # SQL up/down (001_init.sql, dst.)
│   │   └── sqlc/                   # Kode Go auto-generated oleh sqlc
│   ├── middleware/
│   │   ├── auth.go                 # JWT HttpOnly cookie parser
│   │   ├── role.go                 # RequireRole("USER" | "MENTOR" | "ADMIN")
│   │   ├── stage.go                # RequireStage2Verified() untuk fitur terkunci Tahap 1
│   │   ├── account_status.go       # Enforcement MUTED / SUSPENDED / BANNED
│   │   ├── ratelimit.go            # Redis rate limit per IP/User
│   │   └── cors.go                 # CORS allowlist frontend Next.js
│   ├── modules/
│   │   ├── auth/                   # Register, login, OAuth, verifikasi email
│   │   ├── profile/                # Verifikasi Tahap 2, bio, follow, block
│   │   ├── credit/                 # Check-in harian, streak, referral ledger
│   │   ├── blueprint/              # Upload berkas kisi-kisi, parser PDF/CSV, RAG worker
│   │   ├── question/               # Bank soal, pgvector dedup, isomorfik AI, generator numerik
│   │   ├── packet/                 # Perakitan paket kategori 5 soal, hash, approve, pull acak
│   │   ├── exam/                   # Full tryout (22 paket), proctor-log, submit, paywall review/PDF
│   │   ├── progress/               # Shared analytics service (user & mentor), early warning
│   │   ├── dailydrop/              # Jadwal 20.00 WIB, atomik 10 tercepat, spoiler gate
│   │   ├── threads/                # Feed cursor, reply, upvote, filter Following
│   │   ├── chat/                   # Conversations (Message Request), DM, WebSocket Hub
│   │   ├── moderation/             # User report, auto-hide 5 pelapor, eksekusi admin, audit log
│   │   ├── vip_user/               # Katalog plan harian/mingguan, ConsumeEntitlement, admin CRUD/revoke
│   │   ├── vip_mentor/             # Cohort B2B, redeem seat-locked, consent, mentor feedback
│   │   └── payment/                # Midtrans checkout (QRIS/VA routing) & webhook idempotent
│   └── pkg/
│       ├── response/               # Format JSON seragam
│       ├── jwt/                    # Helper sign/verify JWT
│       ├── storage/                # Adapter Cloudflare R2
│       ├── ai/                     # Adapter Gemini API / Groq / embedding
│       └── lock/                   # Helper Redis Lua scripts
├── sqlc.yaml
└── go.mod
```

### Frontend (`frontend/src/`)
```text
frontend/src/
├── app/
│   ├── (public)/                   # Landing, login, register, verify-email
│   ├── (app)/                      # Shell: Navbar + SlidingSidebar + BottomNav (mobile)
│   │   ├── verify-profile/         # Form Verifikasi Tahap 2
│   │   ├── dashboard/              # Kuota, kredit, check-in, redeem VIP Mentor
│   │   ├── vip/                    # Katalog VIP Harian/Mingguan, status aktif & perpanjang
│   │   ├── practice/               # Katalog latihan paket kategori 5 soal + quota pill
│   │   ├── tryout/                 # Daftar Full Tryout (110 soal)
│   │   ├── progress/               # Tren skor, sub-topik gratis, catatan mentor
│   │   ├── results/[id]/           # Skor + sub-topik gratis + ReviewWatermark / PaywallCard
│   │   ├── community/              # Feed Threads + Daily Drop ter-pin
│   │   ├── u/[username]/           # Profil publik, VipBadge, follow, edit bio, izin cohort
│   │   └── messages/               # DM split-pane (Utama & Permintaan)
│   ├── exam/[sessionId]/           # Ruang ujian bebas distraksi (tanpa SlidingSidebar/BottomNav)
│   ├── mentor/                     # Shell: Navbar + SlidingSidebar khusus Mentor
│   │   ├── page.tsx                # Dashboard cohort, analitik kelas, filter Perlu Perhatian
│   │   └── cohorts/[cohortId]/members/[userId]/page.tsx
│   └── admin/                      # Shell: Navbar + SlidingSidebar khusus Admin
│       ├── page.tsx                # Overview platform
│       ├── blueprints/             # Upload PDF/DOCX/CSV/JSON & status worker
│       ├── packets/                # Kurasi paket kategori 5 soal & Publish
│       ├── questions/              # Bank soal, AI draft, DUPLICATE_SUSPECT
│       ├── moderation/             # Antrean laporan & kelola thread/komentar
│       ├── users/                  # Manajemen role & sanksi akun
│       ├── vip-plans/              # CRUD VIP User (Harian/Mingguan), subscribers, revoke
│       ├── vip-mentors/            # Kontrak VIP Mentor B2B & reset kursi darurat
│       └── audit-logs/             # Log audit read-only
├── styles/
│   └── globals.css                 # Token @theme Tailwind CSS v4 (warna & font resmi nasibWNI)
├── components/
│   ├── ui/                         # Lapisan 1 — Primitif atomik (bebas logika bisnis)
│   │   ├── Button.tsx              # Varian: primary, secondary, outline, ghost, danger, vip, success
│   │   ├── IconButton.tsx          # Tombol ikon wajib aria-label (touch target >= 44px default)
│   │   ├── Badge.tsx               # Varian: neutral, primary, success, warning, danger, vip, info
│   │   ├── Card.tsx                # Card, CardHeader, CardTitle, CardDescription, CardContent, CardFooter
│   │   ├── Input.tsx               # Input + label, error, helperText, addon
│   │   ├── Textarea.tsx            # Textarea + penghitung karakter (bio maks. 200)
│   │   ├── Select.tsx
│   │   ├── Checkbox.tsx            # Termasuk opt-in share_public_history (default false)
│   │   ├── Switch.tsx
│   │   ├── Avatar.tsx              # Fallback inisial + slot badge
│   │   ├── Tabs.tsx                # Varian: underline, pill
│   │   ├── Modal.tsx               # Basis semua modal CRUD & aksi ringan
│   │   ├── Drawer.tsx              # Panel geser mobile (mis. grid nomor soal CAT)
│   │   ├── ConfirmDialog.tsx       # Dibangun di atas Modal (submit ujian, revoke, sanksi)
│   │   ├── Skeleton.tsx            # CardSkeleton, FeedSkeleton, TableSkeleton
│   │   ├── EmptyState.tsx
│   │   ├── Toast.tsx
│   │   ├── StatCard.tsx            # KPI mono tabular-nums
│   │   ├── ProgressBar.tsx
│   │   ├── DataTable.tsx
│   │   ├── PaginationCursor.tsx
│   │   ├── Tooltip.tsx
│   │   └── index.ts                # Barrel export: @/components/ui
│   ├── layout/                     # Lapisan 2 — Shell navigasi (tanpa duplikasi link)
│   │   ├── Navbar.tsx              # Burger (mobile), logo, CreditBadge, VipBadge, notif bell, avatar
│   │   ├── SlidingSidebar.tsx      # Satu sumber link menu (desktop tetap, mobile animated drawer)
│   │   ├── BottomNav.tsx           # Navigasi bawah mobile (maks. 5 menu inti di grup (app))
│   │   ├── PageHeader.tsx          # Judul, subjudul, breadcrumb & slot aksi kanan
│   │   ├── Footer.tsx
│   │   └── index.ts                # Barrel export: @/components/layout
│   ├── shared/                     # Lapisan 3 — Elemen lintas 2+ fitur
│   │   ├── OptionButton.tsx        # Pilihan A–E tunggal (CAT, Mini Packet 5 soal, Daily Drop)
│   │   ├── CountdownTimer.tsx      # Timer JetBrains Mono tabular-nums (ujian, Daily Drop, VIP)
│   │   ├── UserIdentity.tsx        # Avatar + nama + @username + VipBadge (tanpa data privat)
│   │   ├── StatusPill.tsx          # Mapper tunggal status backend ke Badge berwarna
│   │   ├── SearchBar.tsx           # Input cari + debounce 350 ms
│   │   ├── FileDropzone.tsx        # Drag & drop PDF/DOCX/CSV/JSON & aset gambar
│   │   ├── CreditBadge.tsx
│   │   ├── VipBadge.tsx
│   │   ├── MiniPacketQuotaPill.tsx
│   │   ├── FollowButton.tsx
│   │   ├── PaywallCard.tsx
│   │   ├── ReviewWatermark.tsx     # Overlay diagonal @username untuk review web terbuka
│   │   └── index.ts                # Barrel export: @/components/shared
│   ├── modals/                     # Modal bisnis spesifik (di atas ui/Modal & ui/ConfirmDialog)
│   │                               # CheckinModal, ProfileEditModal, ReportModal, MentorFeedbackModal, CRUD admin
│   ├── vip/                        # Khusus /vip: VipTierCard
│   ├── exam/                       # Khusus /exam/[sessionId]: QuestionCard, NumberGrid, ProctorStatusPill, ProctorWidget
│   ├── progress/                   # Khusus grafik: ScoreTrendChart, SubTopicMasteryCard, WeaknessInsightCard
│   ├── community/                  # Khusus /community: DailyDropCard, ThreadItem, ReplyItem
│   └── chat/                       # Khusus /messages: ConversationList, ChatBubble, ChatInput
└── lib/
    ├── cn.ts                       # Helper penggabung class Tailwind v4 (clsx + tailwind-merge)
    ├── api-client.ts               # Wrapper fetch + error handling + credentials include
    ├── ws-client.ts                # WebSocket DM client + auto-reconnect
    ├── mediapipe.ts                # Wrapper @mediapipe/tasks-vision (client-side)
    └── schemas/                    # Zod validation schemas
```

### Konvensi Batas Lapisan Komponen Frontend (`docs/COMPONENTS.md`)
- **`ui/` bebas logika bisnis & fetch API:** halaman di `app/` dilarang menulis tag `<button>`, `<input>`, badge status, modal, atau tabel mentah dengan class Tailwind duplikat — wajib impor dari barrel `@/components/ui`, `@/components/layout`, atau `@/components/shared`.
- **Arah dependensi satu arah:** `app/` → folder domain / `modals/` → `shared/` & `layout/` → `ui/` → `lib/cn.ts`. Komponen di `ui/` tidak boleh mengimpor modul domain.
- **Satu sumber navigasi:** daftar menu hanya hidup di `SlidingSidebar`; `Navbar` tidak menduplikasi tautan menu. `BottomNav` hanya aktif di route `(app)` dan disembunyikan pada `/exam/[sessionId]`, `/mentor/*`, dan `/admin/*`.
- **Satu tombol pilihan ganda:** `OptionButton` (`min-h-11` / `44px`) digunakan bersama di **Full Tryout CAT**, **Mini Packet 5 soal**, dan **`DailyDropCard`**.

## 4. Sebelas Alur Data Kritis

### Alur 1 — Upload Kisi-kisi PDF → Paket Kategori 5 Soal
1. Admin upload file ke `POST /api/v1/admin/blueprints/upload` → simpan ke Cloudflare R2 → buat `blueprint_uploads` (`UPLOADED`) → kirim ID job ke Redis **`queue:blueprints`**.
2. `worker` menarik job → `ANALYZING` (ekstrak teks, deteksi indikator kisi-kisi 2026 & tandai `needs_manual_asset` bila memuat diagram figural) → `GENERATING`.
3. Prioritaskan soal ekstrak + soal `VERIFIED` eksisting; tambal kekurangan menuju kelipatan 5 via **Hybrid Retrieval (`pgvector` + `tsvector`)** → `AI_DRAFT` (atau generator deterministik TIU Numerik).
4. Validasi keras (5 opsi A–E, permutasi TKP `1–5`, `source_citation` wajib) dan cek kemiripan *cosine similarity* `question_embeddings` (`DUPLICATE_SUSPECT` jika melewati ambang uji awal 0,85).
5. Rakit `category_packets` (tepat 5 `question_id`), hitung `question_set_hash` (SHA-256 ID terurut), simpan status `DRAFT_REVIEW`, lalu ubah upload ke `READY_FOR_REVIEW`.
6. Admin approve di `/admin/packets` → paket `PUBLISHED` & soal menjadi `VERIFIED` (vektor masuk indeks anti-duplikasi).

### Alur 2 — Tarik *Mini Packet* 5 Soal (`POST /api/v1/practice/pull`)
1. Validasi `STAGE_2_VERIFIED` dan tidak ada sesi `IN_PROGRESS` lain.
2. Cek status `VIP User` aktif (`vip:active:{uid}` / DB):
   - **User Gratis:** batasi maks. **`2` paket/hari** melalui Redis atomic `INCR practice:daily:{uid}:{YYYYMMDD}` (zona `Asia/Jakarta`, reset `00.00 WIB`, TTL 48 jam; kembalikan `429`/`402` jika melebihi batas). Set `payment_source = 'FREE_PRACTICE'`, `is_review_unlocked = false`, `is_pdf_unlocked = false`.
   - **`VIP User` aktif (`unlimited_mini_packet = true`):** terapkan *soft-cap* teknis **`20` paket/hari** (100 soal/hari) di Redis untuk mencegah *scraping*. Set `payment_source = 'USER_VIP'`, `user_vip_subscription_id = sub.id`, `is_review_unlocked = sub.allow_review_unlock`, `is_pdf_unlocked = sub.allow_pdf_export`.
3. Pilih 1 paket `PUBLISHED` sesuai filter/`auto_weakest` yang `question_set_hash`-nya belum pernah dikerjakan user (fallback paling lama).
4. Acak `display_order` (1–5) & `option_order` (bila `allow_option_shuffle = true`), simpan ke `exam_session_items` dalam 1 transaksi (tanpa mengirim kunci jawaban/pembahasan).

### Alur 3 — Mulai *Full Tryout* & Urutan Prioritas Akses (`POST /api/v1/exams/start`)
1. Validasi `STAGE_2_VERIFIED`, akun tidak `SUSPENDED`/`BANNED`, dan **maks. 1 sesi `IN_PROGRESS` aktif per user**.
2. Hitung `attempt_no` untuk kombinasi `(user_id, package_id)` (hanya `attempt_no = 1` yang dihitung di Papan Peringkat Nasional).
3. **Evaluasi Akses (Prioritas Ketat):**
   - **Jika `visibility == 'VIP_MENTOR_ONLY'`:** wajib anggota `ACTIVE` di `vip_cohort_members`, `vip_cohorts` berstatus `ACTIVE` dalam rentang `valid_from <= NOW() < valid_until`, dan paket terdaftar di `vip_cohort_packages` → `payment_source = 'VIP_COHORT'`, `is_review_unlocked = cohort.allow_review_unlock`, `is_pdf_unlocked = cohort.allow_pdf_export`.
   - **Jika `PUBLIC` atau `VIP_USER_ONLY`:** dalam **1 DB Transaction**, lock baris `user_vip_subscriptions` aktif (`status = 'ACTIVE' AND starts_at <= NOW() < ends_at`) dengan **`SELECT ... FOR UPDATE`**:
     - Jika `is_unlimited_tryout == true`: cek jumlah sesi `USER_VIP` hari ini vs `daily_tryout_cap` dan pekan/7 hari berjalan vs `weekly_tryout_cap` (zona **`Asia/Jakarta` / WIB** konsisten). Bila lolos → izinkan.
     - Jika `is_unlimited_tryout == false`: pastikan `remaining_tryout_quota > 0` lalu kurangi `1`.
     - Set `payment_source = 'USER_VIP'`, `user_vip_subscription_id = sub.id`, `is_review_unlocked = sub.allow_review_unlock`, `is_pdf_unlocked = sub.allow_pdf_export`. **Jangan** potong `free_tryout_quota` maupun `credit_balance`.
     - Jika `visibility == 'VIP_USER_ONLY'` dan tidak memenuhi syarat / cap habis → kembalikan HTTP **`402 Payment Required`**.
   - **Fallback hanya untuk `PUBLIC`** (jika tidak punya VIP aktif atau jatah cap VIP sedang habis):
     - Cek `free_tryout_quota > 0` → `FREE_QUOTA` (kurangi `1`), `is_review_unlocked = false`, `is_pdf_unlocked = false`.
     - Cek `credit_balance >= exam_packages.credit_cost` → `CREDIT` (tulis `credit_transactions` + kurangi saldo), `is_review_unlocked = false`, `is_pdf_unlocked = false`.
     - Selain itu → kembalikan HTTP **`402 Payment Required`** dengan opsi `VIP Harian / Mingguan` atau `Kredit`.
4. Rakit **22 paket (6 TWK + 7 TIU + 9 TKP = 110 soal)** tanpa bentrok `question_id` maupun `parent_question_id`, acak urutan & opsi, lalu simpan snapshot ke `exam_session_items`.

### Alur 4 — Pembayaran Midtrans (QRIS/VA), Webhook Idempotent & *Auto-Stacking*
1. `POST /api/v1/orders/checkout`:
   - Untuk `order_type = 'UNLOCK_REVIEW'` (`Rp12.000`) atau `'VIP_USER_SUB'` plan `VIP_DAILY` (`Rp7.500`), kirim parameter `enabled_payments` Midtrans dengan **QRIS utama** agar margin tidak tergerus biaya tetap VA.
   - Untuk `VIP_WEEKLY` (`Rp39.000`) atau `'BUNDLE'`, aktifkan **QRIS + Virtual Account**.
2. `POST /api/v1/webhooks/midtrans`: verifikasi *signature key* Midtrans → dalam **1 DB Transaction** `SELECT ... FOR UPDATE` baris `orders` → berhenti jika `order.status == 'PAID'` (idempotent):
   - Jika **`UNLOCK_REVIEW`:** set `exam_sessions.is_review_unlocked = true` dan **`exam_sessions.is_pdf_unlocked = true`** untuk `order.reference_id` (akses web + ekspor PDF permanen untuk sesi tersebut).
   - Jika **`VIP_USER_SUB`:** baca `user_vip_plans` → hitung `starts_at = MAX(NOW(), max_ends_at_aktif_user)` dan `ends_at = starts_at + duration_days` *(auto-stacking)* → `INSERT user_vip_subscriptions` dengan snapshot seluruh flag (`UNIQUE order_id` menjamin bebas duplikasi) → `INSERT user_notifications` (`VIP_USER_ACTIVATED`) → invalidasi cache Redis **`vip:active:{uid}`**.

### Alur 5 — *Face Proctoring* (Client-Side)
1. Di mode `RANKED`, MediaPipe menganalisis webcam lokal di browser; saat anomali (`NO_FACE` ≥ 3–5 detik, `MULTIPLE_FACES`, `TAB_SWITCHED`), kirim `POST /api/v1/exams/:id/proctor-log`.
2. Peringatan 1–3 masih `CLEAN`; pelanggaran ke-**4** mengubah `proctor_status = 'FLAGGED'`.

### Alur 6 — *Daily Drop* 20.00 WIB (Atomik 10 Pemenang Tercepat)
1. Scheduler merilis soal rotasi harian pada **20.00 WIB** → set Redis `dailydrop:{id}:quota = 10` + buat *thread* ter-pin.
2. User (`STAGE_2_VERIFIED`) mengirim jawaban + Turnstile → Redis `SETNX dailydrop:{id}:user:{uid} 1`.
3. Jika benar, jalankan Lua Script / `DECR dailydrop:{id}:quota`: hasil `0..9` = pemenang (`+3` kredit + `credit_transactions` + `users.credit_balance` dalam 1 DB transaksi); hasil `< 0` = kuota habis (`0` kredit). Pembahasan & kolom komentar terbuka otomatis.

### Alur 7 — Verifikasi Tahap 2 & Aktivasi Referral (1 Transaksi)
1. `POST /api/v1/profile/complete-verification` dalam **1 DB Transaction**: simpan data diri → `STAGE_2_VERIFIED` → terbitkan `referral_code` unik → bila ada `referrals` `PENDING` & pengundang belum mencapai **20 klaim bulan berjalan**, ubah `REWARDED`, tambah `+5` di `credit_transactions`, perbarui `users.credit_balance`.

### Alur 8 — Chatting DM 1-on-1 (*Message Request* & WebSocket)
1. `GET /api/v1/chat/ws` validasi JWT Cookie → cek `user_blocks`, `MUTED`, *rate limit*, canonical pair (`user_low_id < user_high_id`).
2. Percakapan baru non-mutual diset `REQUEST` (maks. 1 pesan pembuka). Pesan diteruskan via WebSocket / Redis `chat:pubsub`.

### Alur 9 — Laporan Konten, *Auto-Hide* & Eksekusi Admin
1. `POST /api/v1/reports` (tolak laporan `OPEN` ganda dari user sama pada target sama).
2. **5 pelapor unik `STAGE_2_VERIFIED`** → otomatis `is_hidden = true` + prioritas antrean moderasi.
3. `POST /api/v1/admin/reports/:id/execute` dalam **1 DB Transaction**: update report → *soft-hide* konten atau ubah status user → tulis `admin_audit_logs` → kirim `user_notifications`.

### Alur 10 — Redeem Kode `VIP Mentor` (*Strict Seat Limit* & *Opt-In*)
1. `POST /api/v1/vip-mentor/redeem` (terima `invite_code`, `share_public_history` default `false`).
2. **1 DB Transaction**: `SELECT ... FOR UPDATE` pada `vip_cohorts` → validasi `ACTIVE`, masa berlaku, `used_seats < max_seats` → insert `vip_cohort_members` → `used_seats + 1`. Toggle izin tersedia via `PATCH /api/v1/vip-mentor/my-cohorts/:cohortId/consent`.

### Alur 11 — Snapshot Sub-topik & *Tracking* Anak Bimbingan
1. Saat `POST /api/v1/exams/:id/submit`, dalam **1 DB Transaction**: hitung skor & status PG dinamis → simpan agregasi `(category, sub_topic)` ke **`exam_session_topic_stats`** (`earned_score`, `max_score`) → `SUBMITTED` → invalidasi cache cohort Redis.
2. Service `progress` menjadi satu sumber kebenaran kalkulasi tren, sub-topik gratis, dan 3 flag *Early Warning* (`INACTIVE_7D`, `SCORE_DROP_15`, `FAILED_PG_2X`). Endpoint mentor wajib memverifikasi kepemilikan cohort, status `ACTIVE`, `share_public_history`, dan `allow_review_unlock`. `mentor_feedbacks` memicu `user_notifications` (`MENTOR_FEEDBACK`) dalam 1 transaksi.

## 5. Daftar Ringkas Endpoint API Utama *(Prefix: `/api/v1`)*
| Domain | Endpoint Kunci |
| :--- | :--- |
| **Auth & Profil** | `POST /auth/register`, `POST /auth/login`, `POST /auth/google`, `POST /profile/complete-verification`, `PATCH /profile/me`, `GET /users/:username`, `POST/DELETE /users/:id/follow`, `POST /users/:id/block`, `GET /notifications`, `PATCH /notifications/:id/read` |
| **Kredit** | `GET /credits/ledger`, `POST /credits/checkin` |
| **VIP User & Order** | `GET /vip-user/plans`, `GET /vip-user/subscription`, `POST /orders/checkout`, `POST /webhooks/midtrans` |
| **Latihan & Tryout** | `GET /practice/categories`, `GET /practice/quota`, `POST /practice/pull`, `GET /exams/packages`, `POST /exams/start`, `GET /exams/:id`, `PUT /exams/:id/answers`, `POST /exams/:id/proctor-log`, `POST /exams/:id/submit`, `GET /exams/:id/result`, `GET /exams/:id/review` *(paywall/VIP Mingguan)*, `GET /exams/:id/export-data` *(PDF gate ketat)* |
| **Progress** | `GET /progress/overview`, `GET /progress/trends`, `GET /progress/topics` *(gratis)*, `GET /progress/feedbacks`, `PATCH /progress/feedbacks/:id/read` |
| **Daily Drop & Komunitas** | `GET /dailydrop/today`, `POST /dailydrop/today/answer`, `GET /threads`, `POST /threads`, `POST /threads/:id/replies`, `POST /likes`, `POST /reports` |
| **DM Real-Time** | `GET /chat/conversations`, `PATCH /chat/conversations/:id/request`, `GET /chat/conversations/:id/messages`, `GET /chat/ws` |
| **VIP Mentor** | `POST /vip-mentor/redeem`, `GET /vip-mentor/my-cohorts`, `PATCH /vip-mentor/my-cohorts/:cohortId/consent`, `GET /mentor/cohorts`, `GET /mentor/cohorts/:id/analytics`, `GET /mentor/cohorts/:id/members`, `GET /mentor/cohorts/:id/members/:userId/progress`, `GET /mentor/cohorts/:id/sessions/:sessionId/review`, `POST /mentor/cohorts/:id/members/:userId/feedbacks`, `GET /mentor/cohorts/:id/export-csv` |
| **Admin** | `GET /admin/overview`, `POST /admin/blueprints/upload`, `GET /admin/blueprints/:id/status`, `GET /admin/packets`, `PUT /admin/packets/:id/questions`, `PATCH /admin/packets/:id/approve`, `GET/POST/PATCH /admin/questions`, `GET /admin/threads`, `PATCH /admin/threads/:id`, `PATCH /admin/replies/:id`, `GET /admin/reports`, `POST /admin/reports/:id/execute`, `PATCH /admin/users/:id/status`, `GET/POST/PATCH /admin/vip-plans`, `GET /admin/vip-subscriptions`, `POST /admin/vip-subscriptions/:id/revoke`, `POST/PATCH /admin/vip-cohorts`, `POST /admin/vip-cohorts/:id/members/:userId/reset-seat`, `GET /admin/audit-logs` |

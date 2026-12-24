# Database Schema Design — nasibWNI (PostgreSQL 16 + pgvector + Redis)

## 1. Prinsip Desain
- Primary Key entitas publik menggunakan **`UUID`**.
- Saldo kredit wajib melalui **Ledger Pattern** (`credit_transactions` + pembaruan atomik `users.credit_balance`).
- Ekstensi wajib PostgreSQL: `pgcrypto` dan **`vector`** (`pgvector`).
- Bank soal bersifat tunggal (`questions`); paket kategori (`category_packets`) hanya menyimpan referensi `question_id` tanpa duplikasi teks.
- Hak **`VIP User`** disimpan sebagai *snapshot* pada `user_vip_subscriptions` dan terpisah tegas dari tabel B2B **`VIP Mentor`** (`vip_cohorts`).
- Hak **`allow_review_unlock` (baca web)** dan **`allow_pdf_export` (unduh PDF)** dipisah pada `exam_sessions` agar mendukung aturan anti-pembajakan `VIP Mingguan`.

## 2. Skema Tabel PostgreSQL 16

### A. Pengguna, Profil Sosial, Kredit & DM
- **`users`**:
  `id (UUID PK)`, `full_name (TEXT)`, `display_name (TEXT)`, `display_name_updated_at (TIMESTAMPTZ)`, `username (TEXT UNIQUE)`, `email (TEXT UNIQUE)`, `password_hash (TEXT NULL)`, `email_verified_at (TIMESTAMPTZ NULL)`, `role (TEXT CHECK IN ('USER','MENTOR','ADMIN'))`, `status (TEXT CHECK IN ('ACTIVE','MUTED','SUSPENDED','BANNED') DEFAULT 'ACTIVE')`, `suspended_until (TIMESTAMPTZ NULL)`, `sanction_reason (TEXT NULL)`, `account_stage (TEXT CHECK IN ('STAGE_1_BASIC','STAGE_2_VERIFIED') DEFAULT 'STAGE_1_BASIC')`, `profile_verified_at (TIMESTAMPTZ NULL)`, `gender (TEXT CHECK IN ('MALE','FEMALE','PREFER_NOT_TO_SAY') NULL)`, `birth_date (DATE NULL)`, `region (TEXT NULL)`, `target_agency (TEXT NULL)`, `education_status (TEXT CHECK IN ('SMA_SMK','D3','D4_S1','S2','OTHER') NULL)`, `show_education_public (BOOL DEFAULT true)`, `bio (TEXT DEFAULT '' CHECK length(bio) <= 200)`, `avatar_url (TEXT NULL)`, `referral_code (TEXT UNIQUE NULL)`, `referred_by (UUID FK users.id NULL)`, `free_tryout_quota (INT DEFAULT 3 CHECK >= 0)`, `credit_balance (INT DEFAULT 0 CHECK >= 0)`, `current_checkin_streak (INT DEFAULT 0)`, `best_checkin_streak (INT DEFAULT 0)`, `last_checkin_date (DATE NULL)`, `followers_count (INT DEFAULT 0)`, `following_count (INT DEFAULT 0)`, `created_at (TIMESTAMPTZ)`.
- **`daily_checkins`**:
  `id (UUID PK)`, `user_id (UUID FK users.id)`, `claim_date (DATE)`, `credit_awarded (INT)`, `streak_bonus (INT DEFAULT 0)`, `created_at` — **`UNIQUE (user_id, claim_date)`**.
- **`referrals`**:
  `id (UUID PK)`, `referrer_id (UUID FK users.id)`, `referee_id (UUID FK users.id UNIQUE)`, `status (TEXT CHECK IN ('PENDING','REWARDED','REJECTED','CAP_REACHED'))`, `credit_awarded (INT DEFAULT 0)`, `rewarded_at (TIMESTAMPTZ NULL)`, `created_at`. *(Index: `referrer_id, rewarded_at`).*
- **`credit_transactions`**:
  `id (UUID PK)`, `user_id (UUID FK users.id)`, `amount (INT)`, `type (TEXT CHECK IN ('CHECK_IN','STREAK_BONUS','REFERRAL','DAILY_DROP','TRYOUT_SPEND','ADMIN_ADJUST'))`, `reference_id (UUID NULL)`, `description (TEXT)`, `created_at`. *(Index: `user_id, created_at DESC`).*
- **`user_follows`**:
  `follower_id (UUID FK users.id)`, `following_id (UUID FK users.id)`, `created_at` — **`PK (follower_id, following_id)`**, `CHECK (follower_id <> following_id)`. *(Index: `following_id`).*
- **`user_blocks`**:
  `blocker_id (UUID FK users.id)`, `blocked_id (UUID FK users.id)`, `created_at` — **`PK (blocker_id, blocked_id)`**, `CHECK (blocker_id <> blocked_id)`.
- **`conversations`**:
  `id (UUID PK)`, `user_low_id (UUID FK users.id)`, `user_high_id (UUID FK users.id)`, `status (TEXT CHECK IN ('REQUEST','ACTIVE','REJECTED') DEFAULT 'ACTIVE')`, `initiated_by (UUID FK users.id)`, `last_message_at (TIMESTAMPTZ NULL)`, `created_at` — **`UNIQUE (user_low_id, user_high_id)`**, `CHECK (user_low_id < user_high_id)`.
- **`direct_messages`**:
  `id (UUID PK)`, `conversation_id (UUID FK conversations.id)`, `sender_id (UUID FK users.id)`, `content (TEXT NOT NULL)`, `is_read (BOOL DEFAULT false)`, `read_at (TIMESTAMPTZ NULL)`, `created_at`. *(Index: `conversation_id, created_at DESC, id DESC`).*

### B. Kisi-kisi Upload, Korpus RAG (`pgvector`), Bank Soal & Paket 5 Soal
- **`blueprint_uploads`**:
  `id (UUID PK)`, `uploaded_by (UUID FK users.id)`, `file_name (TEXT)`, `file_type (TEXT CHECK IN ('PDF','DOCX','CSV','JSON'))`, `storage_url (TEXT)`, `blueprint_version (TEXT DEFAULT 'KepmenPANRB-674-2026')`, `status (TEXT CHECK IN ('UPLOADED','ANALYZING','GENERATING','READY_FOR_REVIEW','FAILED'))`, `extracted_count (INT DEFAULT 0)`, `reused_count (INT DEFAULT 0)`, `generated_count (INT DEFAULT 0)`, `analysis_summary (JSONB)`, `error_message (TEXT NULL)`, `created_at`, `completed_at (TIMESTAMPTZ NULL)`.
- **`knowledge_chunks`**:
  `id (UUID PK)`, `source_upload_id (UUID FK blueprint_uploads.id NULL)`, `layer (TEXT CHECK IN ('BLUEPRINT','OFFICIAL_REF','GOLDEN_EXAMPLE'))`, `category (TEXT CHECK IN ('TWK','TIU','TKP'))`, `sub_topic (TEXT)`, `source_doc (TEXT)`, `section_ref (TEXT NULL)`, `content (TEXT NOT NULL)`, `tsv (TSVECTOR GENERATED)`, `embedding (vector(768))`, `created_at`. *(Index GIN pada `tsv`, HNSW cosine pada `embedding`).*
- **`questions`**:
  `id (UUID PK)`, `parent_question_id (UUID FK questions.id NULL)`, `blueprint_id (TEXT NULL)`, `source_upload_id (UUID FK blueprint_uploads.id NULL)`, `category (TEXT CHECK IN ('TWK','TIU','TKP'))`, `sub_topic (TEXT NOT NULL)`, `difficulty (TEXT CHECK IN ('EASY','MEDIUM','HARD') DEFAULT 'MEDIUM')`, `stem_text (TEXT NOT NULL)`, `image_url (TEXT NULL)`, `explanation (TEXT NOT NULL)`, `source_citation (TEXT NULL)`, `source (TEXT CHECK IN ('MANUAL','PDF_EXTRACT','AI_DRAFT','AI_REVISED','NUMERIC_GEN','SVG_GEN'))`, `status (TEXT CHECK IN ('AI_DRAFT','DUPLICATE_SUSPECT','DRAFT','VERIFIED','ARCHIVED'))`, `allow_option_shuffle (BOOL NOT NULL DEFAULT true)`, `needs_manual_asset (BOOL NOT NULL DEFAULT false)`, `ai_metadata (JSONB NULL)`, `verified_by (UUID FK users.id NULL)`, `verified_at (TIMESTAMPTZ NULL)`, `created_at`, `updated_at`. *(Index: `category, sub_topic, status` dan `parent_question_id`).*
- **`question_options`**:
  `id (UUID PK)`, `question_id (UUID FK questions.id ON DELETE CASCADE)`, `option_label (TEXT CHECK IN ('A','B','C','D','E'))`, `option_text (TEXT NOT NULL)`, `image_url (TEXT NULL)`, `is_correct (BOOL NOT NULL DEFAULT false)`, `score_weight (INT NOT NULL CHECK (score_weight BETWEEN 0 AND 5))` — **`UNIQUE (question_id, option_label)`**.
- **`question_embeddings`**:
  `question_id (UUID PK FK questions.id ON DELETE CASCADE)`, `embedding (vector(768))`, `model_name (TEXT)`, `updated_at`. *(Index HNSW cosine pada `embedding`).*
- **`category_packets`**:
  `id (UUID PK)`, `source_upload_id (UUID FK blueprint_uploads.id NULL)`, `packet_code (TEXT UNIQUE NOT NULL)`, `title (TEXT NOT NULL)`, `category (TEXT CHECK IN ('TWK','TIU','TKP'))`, `sub_topic (TEXT NOT NULL)`, `difficulty (TEXT CHECK IN ('EASY','MEDIUM','HARD') DEFAULT 'MEDIUM')`, `question_count (INT NOT NULL DEFAULT 5 CHECK (question_count = 5))`, `question_set_hash (TEXT NOT NULL)`, `status (TEXT CHECK IN ('DRAFT_REVIEW','PUBLISHED','ARCHIVED') DEFAULT 'DRAFT_REVIEW')`, `approved_by (UUID FK users.id NULL)`, `approved_at (TIMESTAMPTZ NULL)`, `created_at`. *(Index: `category, sub_topic, status` dan `question_set_hash`).*
- **`category_packet_questions`**:
  `packet_id (UUID FK category_packets.id ON DELETE CASCADE)`, `question_id (UUID FK questions.id)`, `default_order (INT CHECK (default_order BETWEEN 1 AND 5))` — **`PK (packet_id, question_id)`**, **`UNIQUE (packet_id, default_order)`**.

### C. Langganan `VIP User` (Perorangan) & Transaksi Pembayaran
- **`orders`**:
  `id (UUID PK)`, `user_id (UUID FK users.id)`, `order_type (TEXT CHECK IN ('UNLOCK_REVIEW','VIP_USER_SUB','BUNDLE'))`, `reference_id (UUID NULL)` *(merujuk `exam_sessions.id` untuk `UNLOCK_REVIEW` atau `user_vip_plans.id` untuk `VIP_USER_SUB`)*, `amount_idr (INT NOT NULL CHECK >= 0)`, `payment_channel (TEXT NULL)` *(mis. `qris`, `va_bca`, dll.)*, `status (TEXT CHECK IN ('PENDING','PAID','EXPIRED','FAILED'))`, `payment_gateway_ref (TEXT NULL)`, `paid_at (TIMESTAMPTZ NULL)`, `created_at`.
- **`user_vip_plans`**:
  `id (UUID PK)`, `code (TEXT UNIQUE NOT NULL)`, `name (TEXT NOT NULL)`, `description (TEXT)`, `billing_period (TEXT NOT NULL CHECK (billing_period IN ('DAILY','WEEKLY','MONTHLY','CUSTOM')))`, `duration_days (INT NOT NULL CHECK (duration_days > 0))`, `price_idr (INT NOT NULL CHECK (price_idr >= 0))`, `is_unlimited_tryout (BOOL NOT NULL DEFAULT false)`, `tryout_quota (INT NULL CHECK (tryout_quota IS NULL OR tryout_quota >= 0))`, `daily_tryout_cap (INT NULL CHECK (daily_tryout_cap IS NULL OR daily_tryout_cap > 0))`, `weekly_tryout_cap (INT NULL CHECK (weekly_tryout_cap IS NULL OR weekly_tryout_cap > 0))`, `unlimited_mini_packet (BOOL NOT NULL DEFAULT true)`, `allow_review_unlock (BOOL NOT NULL DEFAULT false)`, `allow_pdf_export (BOOL NOT NULL DEFAULT false)`, `is_active (BOOL NOT NULL DEFAULT true)`, `sort_order (INT NOT NULL DEFAULT 0)`, `created_at (TIMESTAMPTZ)`, `updated_at (TIMESTAMPTZ)`.
- **`user_vip_subscriptions`**:
  `id (UUID PK)`, `user_id (UUID NOT NULL REFERENCES users(id))`, `plan_id (UUID NOT NULL REFERENCES user_vip_plans(id))`, `order_id (UUID UNIQUE REFERENCES orders(id))`, `status (TEXT NOT NULL CHECK (status IN ('ACTIVE','EXPIRED','REVOKED')) DEFAULT 'ACTIVE')`, `starts_at (TIMESTAMPTZ NOT NULL)`, `ends_at (TIMESTAMPTZ NOT NULL CHECK (ends_at > starts_at))`, `is_unlimited_tryout (BOOL NOT NULL)`, `remaining_tryout_quota (INT NULL)`, `daily_tryout_cap (INT NULL)`, `weekly_tryout_cap (INT NULL)`, `unlimited_mini_packet (BOOL NOT NULL)`, `allow_review_unlock (BOOL NOT NULL)`, `allow_pdf_export (BOOL NOT NULL)`, `revoked_by (UUID REFERENCES users(id) NULL)`, `revoke_reason (TEXT NULL)`, `revoked_at (TIMESTAMPTZ NULL)`, `created_at (TIMESTAMPTZ DEFAULT now())`.
  *(Partial Index: `CREATE INDEX idx_user_vip_subs_active ON user_vip_subscriptions (user_id, starts_at, ends_at) WHERE status = 'ACTIVE'`.)*

#### Seed Data Awal Resmi `user_vip_plans`
```sql
INSERT INTO user_vip_plans (
  id, code, name, description, billing_period, duration_days, price_idr,
  is_unlimited_tryout, tryout_quota, daily_tryout_cap, weekly_tryout_cap,
  unlimited_mini_packet, allow_review_unlock, allow_pdf_export, is_active, sort_order
) VALUES
(
  gen_random_uuid(), 'VIP_DAILY', 'VIP Harian',
  'Akses intensif 24 jam: hingga 3 Full Tryout & bebas latihan Mini Packet 5 soal. Pembahasan & PDF Full Tryout terpisah.',
  'DAILY', 1, 7500, true, NULL, 3, NULL, true, false, false, true, 1
),
(
  gen_random_uuid(), 'VIP_WEEKLY', 'VIP Mingguan',
  'Paling hemat: hingga 7 Full Tryout (maks. 2/hari), bebas Mini Packet, dan gratis baca pembahasan di web. Ekspor PDF terpisah.',
  'WEEKLY', 7, 39000, true, NULL, 2, 7, true, true, false, true, 2
);
```

### D. Tryout, Snapshot Sesi, Proctoring & Analitik
- **`exam_packages`**:
  `id (UUID PK)`, `title (TEXT NOT NULL)`, `description (TEXT)`, `visibility (TEXT CHECK IN ('PUBLIC','VIP_USER_ONLY','VIP_MENTOR_ONLY') DEFAULT 'PUBLIC')`, `duration_minutes (INT DEFAULT 100)`, `passing_twk (INT DEFAULT 65)`, `passing_tiu (INT DEFAULT 80)`, `passing_tkp (INT DEFAULT 166)`, `credit_cost (INT DEFAULT 10)`, `price_unlock_idr (INT DEFAULT 12000)`, `is_active (BOOL DEFAULT true)`, `created_at`.
- **`exam_package_packets`**:
  `package_id (UUID FK exam_packages.id ON DELETE CASCADE)`, `packet_id (UUID FK category_packets.id)`, `section_order (INT NOT NULL)` — **`PK (package_id, packet_id)`**.
- **`exam_sessions`**:
  `id (UUID PK)`, `user_id (UUID FK users.id)`, `session_type (TEXT CHECK IN ('MINI_PACKET','FULL_TRYOUT'))`, `package_id (UUID FK exam_packages.id NULL)`, `packet_id (UUID FK category_packets.id NULL)`, `question_set_hash (TEXT NULL)`, `mode (TEXT CHECK IN ('CASUAL','RANKED') DEFAULT 'CASUAL')`, `status (TEXT CHECK IN ('IN_PROGRESS','SUBMITTED','EXPIRED') DEFAULT 'IN_PROGRESS')`, `payment_source (TEXT CHECK IN ('FREE_QUOTA','CREDIT','USER_VIP','VIP_COHORT','FREE_PRACTICE'))`, `user_vip_subscription_id (UUID FK user_vip_subscriptions.id NULL)`, `attempt_no (INT NOT NULL DEFAULT 1)`, `started_at (TIMESTAMPTZ)`, `expires_at (TIMESTAMPTZ)`, `submitted_at (TIMESTAMPTZ NULL)`, `score_twk (INT DEFAULT 0)`, `score_tiu (INT DEFAULT 0)`, `score_tkp (INT DEFAULT 0)`, `total_score (INT DEFAULT 0)`, `is_passed (BOOL DEFAULT false)`, `proctor_status (TEXT CHECK IN ('CLEAN','FLAGGED') DEFAULT 'CLEAN')`, `violation_count (INT DEFAULT 0)`, `is_review_unlocked (BOOL DEFAULT false)`, `is_pdf_unlocked (BOOL DEFAULT false)`.
  *(Partial Index: `idx_exam_sessions_user_submitted` ON `(user_id, submitted_at DESC) WHERE status = 'SUBMITTED'`; `idx_exam_sessions_vip_usage` ON `(user_id, started_at DESC) WHERE payment_source = 'USER_VIP'`; Unique partial anti-sharing: `CREATE UNIQUE INDEX idx_exam_sessions_one_active ON exam_sessions (user_id) WHERE status = 'IN_PROGRESS'`; index tambahan `(user_id, question_set_hash)`.)*
- **`exam_session_items`**:
  `session_id (UUID FK exam_sessions.id ON DELETE CASCADE)`, `packet_id (UUID FK category_packets.id)`, `question_id (UUID FK questions.id)`, `display_order (INT NOT NULL)`, `option_order (UUID[] NOT NULL)` — **`PK (session_id, question_id)`**, **`UNIQUE (session_id, display_order)`**.
- **`exam_answers`**:
  `id (UUID PK)`, `session_id (UUID FK exam_sessions.id ON DELETE CASCADE)`, `question_id (UUID FK questions.id)`, `selected_option_id (UUID FK question_options.id NULL)`, `is_doubtful (BOOL DEFAULT false)`, `answered_at (TIMESTAMPTZ)` — **`UNIQUE (session_id, question_id)`**.
- **`exam_session_topic_stats`**:
  `id (UUID PK)`, `session_id (UUID FK exam_sessions.id ON DELETE CASCADE)`, `user_id (UUID FK users.id)`, `category (TEXT)`, `sub_topic (TEXT)`, `total_questions (INT)`, `answered_count (INT)`, `optimal_count (INT)`, `earned_score (INT)`, `max_score (INT)`, `score_pct (NUMERIC(5,2))`, `created_at` — **`UNIQUE (session_id, category, sub_topic)`**. *(Index: `user_id, category, sub_topic`).*
- **`proctor_logs`**:
  `id (UUID PK)`, `session_id (UUID FK exam_sessions.id ON DELETE CASCADE)`, `violation_type (TEXT CHECK IN ('NO_FACE','MULTIPLE_FACES','TAB_SWITCHED','CAMERA_DENIED'))`, `metadata (JSONB)`, `detected_at (TIMESTAMPTZ)`.

### E. *Daily Drop*, Threads, Moderasi, Audit & `VIP Mentor` (B2B)
- **`daily_drops`**:
  `id (UUID PK)`, `question_id (UUID FK questions.id)`, `drop_date (DATE UNIQUE)`, `publish_at (TIMESTAMPTZ)`, `max_winners (INT DEFAULT 10)`, `reward_credits (INT DEFAULT 3)`, `status (TEXT CHECK IN ('SCHEDULED','ACTIVE','CLOSED'))`.
- **`daily_drop_submissions`**:
  `id (UUID PK)`, `daily_drop_id (UUID FK daily_drops.id)`, `user_id (UUID FK users.id)`, `selected_option_id (UUID FK question_options.id)`, `is_correct (BOOL)`, `rank_position (INT NULL)`, `is_winner (BOOL DEFAULT false)`, `credit_awarded (INT DEFAULT 0)`, `submitted_at (TIMESTAMPTZ)` — **`UNIQUE (daily_drop_id, user_id)`**.
- **`threads`**:
  `id (UUID PK)`, `user_id (UUID FK users.id NULL)`, `daily_drop_id (UUID FK daily_drops.id UNIQUE NULL)`, `topic (TEXT CHECK IN ('DAILY_DROP','TWK','TIU','TKP','TIPS','KENALAN','CURHAT'))`, `content (TEXT NOT NULL)`, `is_pinned (BOOL DEFAULT false)`, `is_hidden (BOOL DEFAULT false)`, `hidden_reason (TEXT NULL)`, `hidden_by (UUID FK users.id NULL)`, `hidden_at (TIMESTAMPTZ NULL)`, `reports_count (INT DEFAULT 0)`, `likes_count (INT DEFAULT 0)`, `replies_count (INT DEFAULT 0)`, `created_at`. *(Index cursor: `is_pinned DESC, created_at DESC, id DESC`).*
- **`thread_replies`**:
  `id (UUID PK)`, `thread_id (UUID FK threads.id)`, `user_id (UUID FK users.id)`, `parent_reply_id (UUID FK thread_replies.id NULL)`, `content (TEXT NOT NULL)`, `is_hidden (BOOL DEFAULT false)`, `hidden_reason (TEXT NULL)`, `hidden_by (UUID FK users.id NULL)`, `hidden_at (TIMESTAMPTZ NULL)`, `reports_count (INT DEFAULT 0)`, `likes_count (INT DEFAULT 0)`, `created_at`.
- **`thread_likes`**:
  `user_id (UUID FK users.id)`, `target_type (TEXT CHECK IN ('THREAD','REPLY'))`, `target_id (UUID)`, `created_at` — **`PK (user_id, target_type, target_id)`**.
- **`thread_reports`**:
  `id (UUID PK)`, `reporter_id (UUID FK users.id)`, `target_type (TEXT CHECK IN ('THREAD','REPLY'))`, `target_id (UUID)`, `category (TEXT CHECK IN ('SPAM','SARA','SCAM_JUDOL','CHEATING_LEAK','INAPPROPRIATE','OTHER'))`, `details (TEXT NULL)`, `status (TEXT CHECK IN ('OPEN','RESOLVED','DISMISSED') DEFAULT 'OPEN')`, `resolved_by (UUID FK users.id NULL)`, `resolution_action (TEXT NULL)`, `resolution_note (TEXT NULL)`, `resolved_at (TIMESTAMPTZ NULL)`, `created_at`. *(Partial Unique Index: `(reporter_id, target_type, target_id) WHERE status = 'OPEN'`).*
- **`admin_audit_logs`**:
  `id (UUID PK)`, `admin_id (UUID FK users.id)`, `action (TEXT NOT NULL)`, `target_type (TEXT NOT NULL)`, `target_id (UUID NOT NULL)`, `reason (TEXT)`, `metadata (JSONB)`, `created_at`.
- **`user_notifications`**:
  `id (UUID PK)`, `user_id (UUID FK users.id)`, `type (TEXT CHECK IN ('WARNING','SANCTION','REPORT_UPDATE','VIP_ENROLLED','VIP_USER_ACTIVATED','MENTOR_FEEDBACK','SYSTEM'))`, `title (TEXT)`, `message (TEXT)`, `is_read (BOOL DEFAULT false)`, `created_at`.
- **`vip_cohorts`**:
  `id (UUID PK)`, `mentor_user_id (UUID FK users.id)`, `org_name (TEXT NOT NULL)`, `package_name (TEXT NOT NULL)`, `invite_code (TEXT UNIQUE NOT NULL)`, `max_seats (INT NOT NULL CHECK (max_seats > 0))`, `used_seats (INT NOT NULL DEFAULT 0 CHECK (used_seats <= max_seats))`, `allow_review_unlock (BOOL DEFAULT true)`, `allow_pdf_export (BOOL DEFAULT true)`, `valid_from (TIMESTAMPTZ NOT NULL)`, `valid_until (TIMESTAMPTZ NOT NULL)`, `status (TEXT CHECK IN ('ACTIVE','SUSPENDED','EXPIRED') DEFAULT 'ACTIVE')`, `created_by_admin_id (UUID FK users.id)`, `created_at`.
- **`vip_cohort_members`**:
  `id (UUID PK)`, `cohort_id (UUID FK vip_cohorts.id)`, `user_id (UUID FK users.id)`, `status (TEXT CHECK IN ('ACTIVE','REVOKED') DEFAULT 'ACTIVE')`, `share_public_history (BOOL NOT NULL DEFAULT false)`, `public_history_consent_at (TIMESTAMPTZ NULL)`, `joined_at (TIMESTAMPTZ DEFAULT now())`, `revoked_at (TIMESTAMPTZ NULL)` — **`UNIQUE (cohort_id, user_id)`**.
- **`vip_cohort_packages`**:
  `cohort_id (UUID FK vip_cohorts.id)`, `package_id (UUID FK exam_packages.id)` — **`PK (cohort_id, package_id)`**.
- **`mentor_feedbacks`**:
  `id (UUID PK)`, `cohort_id (UUID FK vip_cohorts.id)`, `mentor_user_id (UUID FK users.id)`, `student_user_id (UUID FK users.id)`, `session_id (UUID FK exam_sessions.id NULL)`, `note (TEXT NOT NULL)`, `focus_sub_topics (TEXT[] DEFAULT '{}')`, `is_read_by_student (BOOL NOT NULL DEFAULT false)`, `read_at (TIMESTAMPTZ NULL)`, `created_at`. *(Index: `student_user_id, created_at DESC` dan `cohort_id, student_user_id`).*

## 3. Desain Key Redis 7
| Pattern Key | Tipe | TTL | Fungsi |
| :--- | :--- | :--- | :--- |
| `vip:active:{uid}` | String (JSON) | 5–10 menit | Cache ringkasan langganan `VIP User` aktif (di-invalidasi saat `PAID`/revoke) |
| `practice:daily:{uid}:{YYYYMMDD}` | Counter | 48 jam | Batas harian *Mini Packet* (Gratis: `2`/hari; VIP: *soft-cap* teknis `20`/hari) |
| `dailydrop:{id}:quota` | String (Counter) | 48 jam | Sisa kuota 10 pemenang (`DECR` atomik / Lua) |
| `dailydrop:{id}:user:{uid}` | String (`1`) | 48 jam | Cegah submit ganda (`SETNX`) |
| `queue:blueprints` | List / Stream | Persisten | Antrean job asinkron analisis PDF & paket 5 soal |
| `ratelimit:{scope}:{id}` | Counter | 1 menit | Batas request auth, check-in, referral, DM, report |
| `leaderboard:pkg:{pkgId}` | Sorted Set | 15 menit | Cache Papan Peringkat Nasional (`CLEAN` & `attempt_no = 1`) |
| `cohort:summary:{cohortId}` | String (JSON) | 10 menit | Cache rata-rata & sub-topik kelas mentor |
| `chat:pubsub` | Pub/Sub Channel | — | Distribusi pesan WebSocket lintas instance |

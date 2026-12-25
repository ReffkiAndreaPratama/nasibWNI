# DATABASE — Rancangan Database: nasibWNI

| Field | Nilai |
| --- | --- |
| DBMS | PostgreSQL 16 + Go `pgx/v5` + `sqlc` (`backend/sqlc.yaml`) |
| Versi dokumen | 1.0 (Planning) |
| Status | Rancangan; **belum ada migrasi atau database yang dibuat** |
| Referensi terkait | `PRD.md`, `ARCHITECTURE.md`, `TECH_STACK.md`, `AGENTS.md` |

## 1. Konvensi Umum

- **Primary key:** `UUID` (`@default(uuid())` / `gen_random_uuid()`), kecuali tabel junction yang memakai composite PK.
- **Waktu:** `TIMESTAMPTZ` (UTC) untuk semua kolom waktu; tampilan ke WIB di lapisan UI.
- **Teks unik case-insensitive:** `CITEXT` (ekstensi `citext`) untuk `email` & `username`.
- **Enum:** PostgreSQL enum, nilai uppercase snake_case.
- **Audit:** `created_at`, `updated_at` pada entity utama; `deleted_at` untuk soft delete (`users`, `posts`, `comments`, `questions`).
- **Foreign key:** semua relasi memakai `ON DELETE RESTRICT` untuk data bersejarah (soal, attempt, post), `ON DELETE CASCADE` hanya untuk turunan yang tidak punya makna sendiri (`post_hashtags`, `tryout_questions`, `post_media`).
- **Tidak ada hardcode regulasi:** bobot & ambang batas disimpan di `scoring_profiles`, dan hasil tryout menyimpan snapshot `scoring_profile_id`.
- **Redis 7** dipakai untuk cache feed/kategori/trending, rate limit, Pub/Sub SSE, dan antrean job + delayed job (lihat `ARCHITECTURE.md`). Tabel `background_jobs` tetap ada untuk kompatibilitas/audit, bukan antrean aktif.

## 2. Daftar Tabel & Spesifikasi

### 2.1 Akun & Autentikasi

#### `users`
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `email` | CITEXT | NOT NULL, UNIQUE | |
| `username` | CITEXT | NOT NULL, UNIQUE | 3–20 char `[a-z0-9_]` |
| `display_name` | VARCHAR(50) | NOT NULL | |
| `password_hash` | TEXT | NOT NULL | Argon2id; tidak pernah dikembalikan API |
| `bio` | VARCHAR(160) | NULL | |
| `avatar_key` | TEXT | NULL | Key di StorageService, bukan URL bebas |
| `role` | `UserRole` | NOT NULL, DEFAULT `USER` | `GUEST`, `USER`, `MODERATOR`, `ADMIN`, `SUPER_ADMIN` |
| `is_verified` | BOOLEAN | NOT NULL, DEFAULT false | Verifikasi email |
| `is_suspended` | BOOLEAN | NOT NULL, DEFAULT false | |
| `suspended_until` | TIMESTAMPTZ | NULL | |
| `locale` | VARCHAR(10) | NOT NULL, DEFAULT `id` | |
| `created_at`, `updated_at`, `deleted_at` | TIMESTAMPTZ | | Soft delete |

Index: `UNIQUE(email)`, `UNIQUE(username)`, `(created_at DESC)`, `(role)`.

#### `user_sessions`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `token_hash` | CHAR(64) | NOT NULL, UNIQUE (SHA-256 dari session token) |
| `expires_at` | TIMESTAMPTZ | NOT NULL |
| `ip_address` | INET | NULL |
| `user_agent` | TEXT | NULL |
| `created_at` | TIMESTAMPTZ | NOT NULL |

Index: `(user_id)`, `(expires_at)`.

#### `auth_tokens`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `type` | `AuthTokenType` | `VERIFY_EMAIL`, `RESET_PASSWORD` |
| `token_hash` | CHAR(64) | NOT NULL, UNIQUE |
| `expires_at` | TIMESTAMPTZ | NOT NULL |
| `used_at` | TIMESTAMPTZ | NULL |
| `created_at` | TIMESTAMPTZ | NOT NULL |

Index: `(user_id, type)`, `(expires_at)`.

#### `user_goals`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE, UNIQUE |
| `daily_question_target` | SMALLINT | NOT NULL, DEFAULT 20 (1–200) |
| `target_total_score` | SMALLINT | NULL (0–550) |
| `preferred_subtest` | `SubtestCode` | NULL |
| `updated_at` | TIMESTAMPTZ | NOT NULL |

### 2.2 Bank Soal & Latihan

#### `question_categories`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `code` | `SubtestCode` | NOT NULL, UNIQUE (`TWK`, `TIU`, `TKP`) |
| `name` | VARCHAR(100) | NOT NULL |
| `description` | TEXT | NULL |
| `position` | SMALLINT | NOT NULL |

#### `question_topics`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `category_id` | UUID | FK → `question_categories.id` ON DELETE RESTRICT |
| `parent_id` | UUID | FK → `question_topics.id` ON DELETE SET NULL (opsional, kedalaman ≤ 2) |
| `name` | VARCHAR(120) | NOT NULL |
| `slug` | VARCHAR(140) | NOT NULL, UNIQUE |
| `position` | SMALLINT | NOT NULL |

#### `questions`
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `category_id` | UUID | FK → `question_categories.id` RESTRICT | |
| `topic_id` | UUID | FK → `question_topics.id` RESTRICT | |
| `difficulty` | `Difficulty` | `MUDAH`, `SEDANG`, `SULIT` | |
| `stem` | TEXT | NOT NULL | Pertanyaan/stimulus |
| `options` | JSONB | NOT NULL | `[{ "key": "A", "text": "..." }, ... A–E]` |
| `correct_key` | CHAR(1) | NOT NULL, CHECK IN ('A','B','C','D','E') | |
| `explanation` | TEXT | NOT NULL | Pembahasan |
| `reference_note` | TEXT | NULL | Sumber kisi-kisi/regulasi |
| `status` | `QuestionStatus` | `DRAFT`, `REVIEW`, `PUBLISHED`, `ARCHIVED` | |
| `version` | INT | NOT NULL, DEFAULT 1 | Dinaikkan bila soal direvisi |
| `created_by`, `reviewed_by` | UUID | FK → `users.id` RESTRICT | |
| `created_at`, `updated_at`, `deleted_at` | TIMESTAMPTZ | | |

Index: `(status, category_id, topic_id, difficulty)`, `(status, created_at DESC)`, GIN trgm pada `stem` untuk pencarian.
**Aturan:** revisi soal yang sudah dipakai tryout membuat baris/versi baru, tidak menimpa kunci lama; riwayat jawaban tetap merujuk `question_id` + versi yang dicatat di `tryout_answers.question_version`.

#### `question_flags` (lapor kesalahan soal)
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `question_id` | UUID | FK → `questions.id` RESTRICT |
| `user_id` | UUID | FK → `users.id` RESTRICT |
| `reason` | `QuestionFlagReason` | `KUNCI_SALAH`, `PEMBAHASAN_SALAH`, `SOAL_AMBIGU`, `TIDAK_SESUAI_KISI`, `LAINNYA` |
| `detail` | VARCHAR(500) | NULL |
| `status` | `ReportStatus` | `OPEN`, `REVIEWED`, `ACTIONED`, `DISMISSED` |
| `handled_by` | UUID | FK → `users.id` SET NULL |
| `handled_at` | TIMESTAMPTZ | NULL |
| `created_at` | TIMESTAMPTZ | NOT NULL |

Index: `(status, created_at DESC)`, `(question_id)`.

#### `question_bookmarks`
`user_id` UUID FK → `users.id` CASCADE, `question_id` UUID FK → `questions.id` CASCADE, `created_at` TIMESTAMPTZ — **PK `(user_id, question_id)`**.

#### `user_question_states` (penanda soal + riwayat ringkas)
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `user_id` | UUID | PK bagian 1, FK → `users.id` CASCADE |
| `question_id` | UUID | PK bagian 2, FK → `questions.id` CASCADE |
| `marked_for_review` | BOOLEAN | DEFAULT false (penanda "ditandai") |
| `attempt_count` | INT | DEFAULT 0 |
| `correct_count` | INT | DEFAULT 0 |
| `last_answer_key` | CHAR(1) | NULL |
| `last_is_correct` | BOOLEAN | NULL |
| `last_attempt_at` | TIMESTAMPTZ | NULL |

#### `practice_sessions`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `user_id` | UUID | FK → `users.id` CASCADE |
| `mode` | `PracticeMode` | `LANGSUNG`, `KUIS` |
| `category_id` | UUID | FK → `question_categories.id` RESTRICT, NULL (campuran) |
| `topic_id` | UUID | FK → `question_topics.id` RESTRICT, NULL |
| `difficulty` | `Difficulty` | NULL |
| `total_questions` | SMALLINT | NOT NULL (5/10/20) |
| `correct_count` | SMALLINT | NOT NULL, DEFAULT 0 |
| `started_at`, `completed_at` | TIMESTAMPTZ | |

Index: `(user_id, started_at DESC)`.

#### `practice_answers`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `session_id` | UUID | FK → `practice_sessions.id` CASCADE |
| `question_id` | UUID | FK → `questions.id` RESTRICT |
| `question_version` | INT | NOT NULL |
| `chosen_key` | CHAR(1) | NULL (boleh kosong) |
| `is_correct` | BOOLEAN | NOT NULL |
| `time_spent_ms` | INT | NULL |
| `answered_at` | TIMESTAMPTZ | NOT NULL |

Index: `(session_id)`, `(question_id)`.

### 2.3 Tryout & Profil Penilaian

#### `scoring_profiles`
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `name` | VARCHAR(120) | NOT NULL, UNIQUE | Mis. `SKD CPNS 2026 — Formasi Umum` |
| `regulation_ref` | VARCHAR(180) | NOT NULL | Mis. `KepmenPANRB No. 674 Tahun 2026` |
| `duration_minutes` | SMALLINT | NOT NULL | Mis. 100 |
| `twk_count`, `tiu_count`, `tkp_count` | SMALLINT | NOT NULL | Jumlah soal per subtes (mis. total 110) |
| `twk_points_per_correct` | SMALLINT | NOT NULL, DEFAULT 5 | |
| `tiu_points_per_correct` | SMALLINT | NOT NULL, DEFAULT 5 | |
| `tkp_weights` | JSONB | NOT NULL | `{"A":1,"B":2,"C":3,"D":4,"E":5}` |
| `min_twk`, `min_tiu`, `min_tkp`, `min_total` | SMALLINT | NOT NULL | Ambang batas |
| `effective_from` | DATE | NOT NULL | |
| `is_active` | BOOLEAN | NOT NULL, DEFAULT false | Hanya 1 aktif pada satu waktu |
| `notes` | TEXT | NULL | Catatan verifikasi dokumen resmi |
| `created_at`, `updated_at` | TIMESTAMPTZ | | |

**Constraint tambahan:** partial unique index `UNIQUE (is_active) WHERE is_active = true`.
**Baseline riset (wajib diverifikasi resmi sebelum seed produksi):** 110 soal A–E, 100 menit, `min_twk=65`, `min_tiu=80`, `min_tkp=166`, `min_total` mengikuti ketentuan berlaku; bobot poin/TKP adalah asumsi konfigurabel (lihat `PRD.md` §11).

#### `tryouts`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `title` | VARCHAR(140) | NOT NULL |
| `description` | TEXT | NULL |
| `scoring_profile_id` | UUID | FK → `scoring_profiles.id` RESTRICT |
| `status` | `TryoutStatus` | `DRAFT`, `PUBLISHED`, `ARCHIVED` |
| `published_at` | TIMESTAMPTZ | NULL |
| `created_by` | UUID | FK → `users.id` RESTRICT |
| `created_at`, `updated_at` | TIMESTAMPTZ | |

#### `tryout_questions`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `tryout_id` | UUID | PK bagian 1, FK → `tryouts.id` CASCADE |
| `question_id` | UUID | PK bagian 2, FK → `questions.id` RESTRICT |
| `section` | `SubtestCode` | NOT NULL |
| `position` | SMALLINT | NOT NULL, UNIQUE `(tryout_id, position)` |

#### `tryout_attempts`
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `user_id` | UUID | FK → `users.id` CASCADE | |
| `tryout_id` | UUID | FK → `tryouts.id` RESTRICT | |
| `scoring_profile_id` | UUID | FK → `scoring_profiles.id` RESTRICT | **Snapshot profil saat mulai** |
| `status` | `AttemptStatus` | `IN_PROGRESS`, `SUBMITTED`, `EXPIRED` | |
| `idempotency_key` | VARCHAR(64) | UNIQUE, NULL | Untuk submit yang idempoten |
| `started_at`, `expires_at`, `submitted_at` | TIMESTAMPTZ | `expires_at` NOT NULL | |
| `twk_score`, `tiu_score`, `tkp_score`, `total_score` | SMALLINT | NULL sampai submit | |
| `passed` | BOOLEAN | NULL | |
| `correct_count`, `wrong_count`, `empty_count`, `flagged_count` | SMALLINT | DEFAULT 0 | |

Index: `(user_id, started_at DESC)`, `(status, expires_at)` (untuk worker auto-submit).

#### `tryout_answers`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `attempt_id` | UUID | PK bagian 1, FK → `tryout_attempts.id` CASCADE |
| `question_id` | UUID | PK bagian 2, FK → `questions.id` RESTRICT |
| `question_version` | INT | NOT NULL |
| `chosen_key` | CHAR(1) | NULL |
| `is_flagged` | BOOLEAN | NOT NULL, DEFAULT false (ragu-ragu) |
| `score_awarded` | SMALLINT | NOT NULL, DEFAULT 0 |
| `answered_at` | TIMESTAMPTZ | NULL |

### 2.4 Komunitas

#### `posts`
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `user_id` | UUID | FK → `users.id` RESTRICT | |
| `body` | VARCHAR(500) | NOT NULL | |
| `repost_of_id` | UUID | FK → `posts.id` SET NULL, NULL | Repost (atribusi ke post asli) |
| `like_count`, `comment_count`, `repost_count` | INT | DEFAULT 0 | Dijaga transaksi/worker |
| `status` | `ContentStatus` | `VISIBLE`, `HIDDEN`, `REMOVED` | Moderasi |
| `created_at`, `updated_at`, `deleted_at` | TIMESTAMPTZ | | |

Index: `(status, created_at DESC, id DESC)` (feed cursor), `(user_id, status, created_at DESC)`, `(repost_of_id)`.

#### `post_media`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `post_id` | UUID | FK → `posts.id` CASCADE |
| `storage_key` | TEXT | NOT NULL, UNIQUE |
| `mime_type` | VARCHAR(50) | NOT NULL (`image/webp`) |
| `width`, `height` | SMALLINT | NOT NULL |
| `size_bytes` | INT | NOT NULL |
| `position` | SMALLINT | NOT NULL, UNIQUE `(post_id, position)` (0–3) |

#### `comments`
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `post_id` | UUID | FK → `posts.id` CASCADE | |
| `user_id` | UUID | FK → `users.id` RESTRICT | |
| `parent_comment_id` | UUID | FK → `comments.id` CASCADE, NULL | Kedalaman maks 3 (dicek aplikasi) |
| `body` | VARCHAR(500) | NOT NULL | |
| `status` | `ContentStatus` | `VISIBLE`, `HIDDEN`, `REMOVED` | |
| `created_at`, `updated_at`, `deleted_at` | TIMESTAMPTZ | | |

Index: `(post_id, status, created_at ASC)`, `(parent_comment_id)`.

#### `post_likes`, `post_bookmarks`
Masing-masing: `(post_id, user_id)` composite PK + FK ke `posts.id` CASCADE & `users.id` CASCADE + `created_at`. `comment_likes` disiapkan untuk V2 (tidak dipakai MVP).

#### `follows`, `mutes`, `blocks`
| Tabel | Kolom | Constraint |
| --- | --- | --- |
| `follows` | `follower_id`, `following_id`, `created_at` | PK `(follower_id, following_id)`; FK → `users.id` CASCADE; CHECK `follower_id <> following_id` |
| `mutes` | `muter_id`, `muted_id`, `created_at` | PK `(muter_id, muted_id)`; CHECK `muter_id <> muted_id` |
| `blocks` | `blocker_id`, `blocked_id`, `created_at` | PK `(blocker_id, blocked_id)`; CHECK `blocker_id <> blocked_id`; saat blokir → hapus baris `follows` dua arah |

Index tambahan pada `follows(following_id)` untuk menghitung follower & `blocks(blocked_id)`.

#### `hashtags`, `post_hashtags`, `trending_topics`
| Tabel | Kolom utama | Keterangan |
| --- | --- | --- |
| `hashtags` | `id` UUID PK, `name` VARCHAR(50) UNIQUE (tanpa `#`, case-insensitive), `slug` VARCHAR(60) UNIQUE, `created_at` | |
| `post_hashtags` | `post_id`, `hashtag_id` composite PK, FK CASCADE | Maks 5 hashtag/post (dicek aplikasi) |
| `trending_topics` | `id` UUID PK, `hashtag_id` FK, `score` INT, `window_start`, `window_end` | Trending 24 jam, diperbarui job `TRENDING_REFRESH` |

Index: `post_hashtags(hashtag_id, post_id)`, `trending_topics(window_end DESC, score DESC)`.

### 2.5 Notifikasi, Moderasi & Statistik

#### `notifications`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `user_id` | UUID | FK → `users.id` CASCADE (penerima) |
| `actor_id` | UUID | FK → `users.id` SET NULL, NULL (aktor; NULL untuk `ANNOUNCEMENT`) |
| `type` | `NotificationType` | `POST_LIKE`, `POST_COMMENT`, `COMMENT_REPLY`, `USER_FOLLOW`, `POST_REPOST` (V2), `ANNOUNCEMENT` |
| `subject_type` | `NotificationSubject` | `POST`, `COMMENT`, `USER`, `ANNOUNCEMENT` |
| `subject_id` | UUID | NULL untuk announcement global |
| `read_at` | TIMESTAMPTZ | NULL |
| `created_at` | TIMESTAMPTZ | NOT NULL |

Index: `(user_id, read_at, created_at DESC)`, `(user_id, created_at DESC)`.
**Deduksi:** untuk like/follow, worker mengecek baris existing dengan kombinasi `(user_id, actor_id, type, subject_id)` agar pembatalan + pengulangan tidak menumpuk notifikasi.

#### `reports`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `reporter_id` | UUID | FK → `users.id` RESTRICT |
| `target_type` | `ReportTarget` | `POST`, `COMMENT`, `USER`, `QUESTION` |
| `target_id` | UUID | NOT NULL (polimorfik; integritas dicek aplikasi) |
| `reason` | VARCHAR(80) | NOT NULL |
| `detail` | VARCHAR(500) | NULL |
| `status` | `ReportStatus` | `OPEN`, `REVIEWED`, `ACTIONED`, `DISMISSED` |
| `handled_by` | UUID | FK → `users.id` SET NULL |
| `handled_at` | TIMESTAMPTZ | NULL |
| `created_at` | TIMESTAMPTZ | NOT NULL |

Index: `(status, created_at DESC)`, `(target_type, target_id)`, `(reporter_id, created_at DESC)` (anti-spam laporan).

#### `moderation_actions` & `audit_logs`
| Tabel | Kolom utama | Keterangan |
| --- | --- | --- |
| `moderation_actions` | `id`, `target_type`, `target_id`, `actor_id` FK `users`, `action` (HIDE/RESTORE/REMOVE/SUSPEND/WARN), `reason`, `created_at` | Riwayat tindakan moderasi |
| `audit_logs` | `id`, `actor_id` FK `users` SET NULL, `action`, `target_type`, `target_id`, `metadata` JSONB, `ip_address` INET, `created_at` | Seluruh aksi admin & perubahan role; append-only |

#### `announcements`
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `id` | UUID | PK |
| `title` | VARCHAR(140) | NOT NULL |
| `body` | TEXT | NOT NULL |
| `published_by` | UUID | FK → `users.id` RESTRICT |
| `starts_at`, `ends_at` | TIMESTAMPTZ | NULL = berlaku terus sampai dinonaktifkan |
| `is_active` | BOOLEAN | DEFAULT true |
| `created_at` | TIMESTAMPTZ | NOT NULL |

#### `oauth_accounts` (tautan akun Google / Discord / Facebook)
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `provider` | VARCHAR(20) | PK bagian 1 (`google`, `discord`, `facebook`) |
| `provider_user_id` | VARCHAR(255) | PK bagian 2 |
| `user_id` | UUID | FK → `users.id` ON DELETE CASCADE |
| `created_at` | TIMESTAMPTZ | DEFAULT now() |

Index: `(user_id)`. Migrasi: `backend/migrations/000003_oauth.up.sql`.

#### `background_jobs` (tabel kompatibilitas; antrean aktif memakai Redis)
| Kolom | Tipe | Constraint | Keterangan |
| --- | --- | --- | --- |
| `id` | UUID | PK | |
| `type` | `JobType` | NOT NULL | `AUTO_SUBMIT_TRYOUT`, `NOTIFICATION_FANOUT`, `ANNOUNCEMENT_BATCH`, `COUNTER_RECONCILE`, `DAILY_ROLLUP`, `TRENDING_REFRESH` (V2), `SEND_EMAIL` |
| `payload` | JSONB | NOT NULL | Hanya ID & data minimal, bukan isi sensitif |
| `status` | `JobStatus` | NOT NULL, DEFAULT `PENDING` | `PENDING`, `RUNNING`, `DONE`, `FAILED` |
| `run_at` | TIMESTAMPTZ | NOT NULL | Eksekusi terjadwal / backoff |
| `attempts` | SMALLINT | NOT NULL, DEFAULT 0 | Maks 5 |
| `last_error` | TEXT | NULL | Ringkasan error, tanpa secret |
| `locked_at`, `locked_by` | TIMESTAMPTZ, VARCHAR(64) | NULL | `FOR UPDATE SKIP LOCKED`, instance ID |
| `created_at`, `completed_at` | TIMESTAMPTZ | | |

Index: `(status, run_at)` untuk klaim batch worker; `(type, created_at DESC)` untuk inspeksi admin; job `DONE`/`FAILED` dibersihkan setelah 14 hari oleh `COUNTER_RECONCILE`.
**Kontrak worker:** satu proses aplikasi mengambil maks **100 job/iterasi** tiap 5 detik; handler wajib idempoten (mengandalkan unique constraint `notifications` & status attempt).

#### `user_activity_daily` (rollup dashboard)
| Kolom | Tipe | Constraint |
| --- | --- | --- |
| `user_id` | UUID | PK bagian 1, FK → `users.id` CASCADE |
| `date` | DATE | PK bagian 2 (UTC/WIB disepakati saat implementasi: **WIB**) |
| `questions_answered` | INT | DEFAULT 0 |
| `correct_answers` | INT | DEFAULT 0 |
| `posts_created` | INT | DEFAULT 0 |
| `tryouts_submitted` | INT | DEFAULT 0 |
| `study_seconds` | INT | DEFAULT 0 |

Index: `(user_id, date DESC)`. Diisi worker harian + update inkremental saat sesi selesai.

## 3. ERD (Mermaid)

```mermaid
erDiagram
  users ||--o{ user_sessions : has
  users ||--o{ auth_tokens : has
  users ||--o| user_goals : configures
  users ||--o{ user_activity_daily : has
  users ||--o{ follows : "follows / followed by"
  users ||--o{ mutes : mutes
  users ||--o{ blocks : blocks

  question_categories ||--o{ question_topics : contains
  question_categories ||--o{ questions : groups
  question_topics ||--o{ questions : categorizes
  users ||--o{ questions : "authors / reviews"
  questions ||--o{ question_flags : reported_in
  questions ||--o{ question_bookmarks : bookmarked_in
  users ||--o{ user_question_states : marks
  practice_sessions ||--o{ practice_answers : contains
  questions ||--o{ practice_answers : answered_in
  users ||--o{ practice_sessions : runs

  scoring_profiles ||--o{ tryouts : configures
  tryouts ||--o{ tryout_questions : contains
  questions ||--o{ tryout_questions : included_in
  tryouts ||--o{ tryout_attempts : attempted_in
  scoring_profiles ||--o{ tryout_attempts : "snapshotted by"
  users ||--o{ tryout_attempts : takes
  tryout_attempts ||--o{ tryout_answers : records
  questions ||--o{ tryout_answers : graded_from

  users ||--o{ posts : writes
  posts ||--o{ post_media : attaches
  posts ||--o{ comments : receives
  comments ||--o{ comments : "parent / replies"
  users ||--o{ comments : writes
  posts ||--o{ post_likes : liked_by
  posts ||--o{ post_bookmarks : saved_by
  posts ||--o{ post_hashtags : tagged_with
  hashtags ||--o{ post_hashtags : used_in
  hashtags ||--o{ trending_topics : ranks

  users ||--o{ notifications : receives
  users ||--o{ reports : submits
  users ||--o{ moderation_actions : performs
  users ||--o{ audit_logs : performs
  users ||--o{ announcements : publishes
  users ||--o{ oauth_accounts : links

  background_jobs {
    uuid id PK
    JobType type
    jsonb payload
    JobStatus status
    timestamptz run_at
  }
```

> `background_jobs` berdiri sendiri (tanpa FK ke entity pengguna) agar antrean tetap bisa diproses meski akun dihapus; payload hanya berisi ID & metadata minimal.

## 4. Strategi Index & Query Utama

| Query | Index yang melayani |
| --- | --- |
| Feed `Mengikuti` (cursor) | `posts(status, created_at DESC, id DESC)` + `follows(follower_id)` |
| Feed profil pengguna | `posts(user_id, status, created_at DESC)` |
| Daftar komentar post | `comments(post_id, status, created_at ASC)` |
| Cari soal per kategori/materi/kesulitan | `questions(status, category_id, topic_id, difficulty)` |
| Cari soal/post berdasar kata kunci | GIN `pg_trgm` pada `questions.stem`, `posts.body` |
| Notifikasi belum dibaca | `notifications(user_id, read_at, created_at DESC)` |
| Auto-submit attempt kedaluwarsa | `tryout_attempts(status, expires_at)` |
| Dashboard harian | `user_activity_daily(user_id, date DESC)` |
| Antrian laporan & moderasi | `reports(status, created_at DESC)`, `question_flags(status, created_at DESC)` |
| Klaim job latar belakang | `background_jobs(status, run_at)` + `FOR UPDATE SKIP LOCKED LIMIT 100` |

**Pagination:** gunakan cursor `(created_at, id)` untuk feed & notifikasi; hindari `OFFSET` besar.

## 5. Migrasi, Seed & Integritas Data

- **Migrasi:** SQL versi di `backend/migrations/*.up.sql`, dijalankan idempoten lewat `backend/migrations/run.sh` (mencatat versi di `schema_migrations`). **Dilarang** `DROP`/`TRUNCATE` di produksi tanpa persetujuan pemilik proyek (lihat `AGENTS.md`).
- **Seed awal (`backend/cmd/seed/main.go`):** 3 `question_categories`, 27 `question_topics`, 1 `scoring_profiles` baseline 2026 (**ditandai perlu verifikasi resmi**), 1 akun `SUPER_ADMIN` dari env, 12 soal contoh orisinal & 1 tryout contoh.
- **Konsistensi counter:** like/comment/bookmark diperbarui dalam transaksi DB yang sama; job rekonsiliasi harian membandingkan counter dengan `COUNT(*)` dan memperbaikinya bila selisih.
- **Retensi & privasi:** akun yang dihapus di-soft-delete 30 hari sebelum pembersihan PII; `audit_logs` & `tryout_answers` tetap dipertahankan dalam bentuk anonim untuk integritas statistik; ekspor data pengguna (V2) mencakup profil, riwayat latihan/tryout, dan postingan.

## 6. Asumsi yang Perlu Dikonfirmasi

1. Nilai `min_total`, bobot TKP, dan komposisi soal dari dokumen resmi KepmenPANRB/BKN terbaru sebelum seed produksi.
2. Zona waktu rollup `user_activity_daily`: **WIB** (usulan), bukan UTC.
3. Apakah `comment_likes` & `trending_topics` dipertahankan sebagai kolom/tabel kosong di MVP atau baru dibuat di V2 (rancangan: disiapkan sejak awal agar migrasi V2 ringan).

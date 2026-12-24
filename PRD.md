# Product Requirements Document (PRD) — nasibWNI

- **Nama Produk:** nasibWNI
- **Perusahaan / Induk:** Titik Nol Nara
- **Acuan Kisi-kisi Resmi:** KepmenPANRB Nomor 674 Tahun 2026 (ditetapkan 20 November 2026)
- **Versi Dokumen:** 2.0 (Final MVP Specification — termasuk Hybrid Tiering `VIP User`)

## 1. Latar Belakang & Tujuan
Pasar tryout SKD CPNS telah matang dan kompetitif, tetapi mayoritas platform masih mengalami tiga kelemahan mendasar:
1. **Integritas nilai rendah:** peserta bebas membuka tab lain atau meminta bantuan orang lain sehingga peringkat nasional kurang kredibel.
2. **Retensi rendah:** platform hanya dibuka menjelang jadwal seleksi lalu ditinggalkan.
3. **Bank soal usang:** banyak platform masih mengandalkan kisi-kisi 2021–2024 sebelum revisi **KepmenPANRB 674/2026**.

**Tujuan Produk:** Membangun platform SKD CPNS orisinal standar kisi-kisi 2026 yang jujur (*face proctoring*), membangun kebiasaan belajar harian (*Threads* + *Daily Drop* + *DM*), terukur (*progress tracking* + paket kategori 5 soal), menguntungkan lewat strategi monetisasi hibrida (**`VIP User`**, **Unlock Satuan**, dan **`VIP Mentor / Bimbel`**), serta terlindungi dari pembajakan konten.

## 2. Target Pengguna & Role Sistem
- **`USER` (Pejuang ASN):** lulusan SMA/SMK, D3, D4/S1, atau S2 yang mempersiapkan seleksi CPNS/PPPK/Sekolah Kedinasan (tier *Gratis* maupun pelanggan *`VIP User`*).
- **`MENTOR` (Mitra Mentor / Bimbel):** pengajar atau lembaga bimbingan belajar yang mengambil paket kemitraan B2B *seat-limited* (`VIP Mentor`) untuk memantau *track* dan evaluasi belajar peserta bimbingannya.
- **`ADMIN` (Tim Internal Nara Grup):** kurator bank soal/paket, pengunggah berkas kisi-kisi, moderator komunitas, pengelola paket `VIP User`, dan pengelola kontrak `VIP Mentor`.

## 3. Standar Ujian SKD (KepmenPANRB No. 674 Tahun 2026)
- **Jumlah Soal:** 110 soal (`TWK 30` / 6 paket × 5 soal, `TIU 35` / 7 paket × 5 soal, `TKP 45` / 9 paket × 5 soal).
- **Durasi:** 100 menit (130 menit untuk disabilitas sensorik netra).
- **Sistem Skor:** TWK & TIU benar `5` / salah atau kosong `0`; TKP bobot `1–5` / kosong `0`.
- **Ambang Batas (*Passing Grade*) Kebutuhan Umum:** `TWK 65 | TIU 80 | TKP 166` (disimpan dinamis per paket agar mendukung kebutuhan khusus seperti cum laude/diaspora/disabilitas/Papua atau pembaruan aturan).
- **Cakupan Sub-topik 2026:**
  - **TWK:** Nasionalisme, Integritas, Bela Negara, Empat Konsensus Kebangsaan, Bahasa Indonesia (kebahasaan & kemampuan berbahasa mengacu EYD V).
  - **TIU Verbal:** Penalaran Induktif *(pengganti Analogi Kata)*, Silogisme, Analitis.
  - **TIU Numerik:** Berhitung, Deret Angka, Perbandingan Kuantitatif *(dua atau tiga data)*, Soal Cerita.
  - **TIU Figural:** Penalaran Matriks 3×3 *(pengganti Ketidaksamaan Gambar)*, Serial Gambar, Analogi Gambar.
  - **TKP:** Pelayanan Publik, Jejaring Kerja, Sosial Budaya, **Adaptasi terhadap Perkembangan TIK**, Profesionalisme, Anti-Radikalisme.

## 4. Ruang Lingkup Fitur MVP

### A. Autentikasi, Verifikasi 2 Tahap & Privasi Profil
- **Metode Login:** Email + Password (dengan verifikasi email) dan Google OAuth *(OTP WhatsApp ditunda ke Phase 2)*.
- **Verifikasi 2 Tahap:**
  - **`STAGE_1_BASIC` (*Soft-gate*):** user dapat melihat landing page, membaca *feed* komunitas, dan melihat profil publik. **Dikunci** dari tryout, *mini packet*, *Daily Drop*, *check-in*, posting/reply, *follow*, DM, referral, dan checkout VIP.
  - **`STAGE_2_VERIFIED`:** wajib melengkapi **nama lengkap, gender, tanggal lahir, daerah (provinsi/kota), dan status pendidikan (`SMA_SMK | D3 | D4_S1 | S2 | OTHER`)**.
- **Aturan Referral Dua Arah:** saat Verifikasi Tahap 2 selesai (dalam 1 transaksi DB), sistem otomatis menerbitkan **`referral_code`** unik milik user baru **sekaligus** mencairkan bonus kredit pengundang (`+5`, maks. **20 klaim/bulan** per pengundang).
- **Visibilitas & Penguncian Data:**
  - *Publik:* nama tampilan, `@username`, bio (maks. 200 karakter), daerah, instansi impian, status pendidikan (opsional tampil/sembunyi).
  - *Privat:* email, tanggal lahir, gender (tidak pernah dikirim API publik maupun API mentor).
  - *Dikunci pasca-Tahap 2:* tanggal lahir & gender (koreksi hanya via admin); nama tampilan maks. diubah 1x/30 hari; bio/daerah/pendidikan/instansi bebas diedit.

### B. Sistem Bank Soal, Upload Kisi-kisi & Paket Kategori 5 Soal
- **Upload Berkas Admin (`PDF`, `DOCX`, `CSV`, `JSON`):** diproses asinkron oleh *background worker* untuk menganalisis indikator kisi-kisi 2026, mengekstrak soal jika tersedia di berkas, dan memetakan `sub_topic`.
- **Pipeline Pembuatan Soal Hibrida (3 Lapis Korpus RAG):**
  - Korpus `pgvector` + FTS berisi: (1) kisi-kisi & rubrik KepmenPANRB 674/2026, (2) referensi faktual resmi (UUD 1945, UU ASN/Bela Negara/Tipikor, EYD V, prinsip layanan publik), (3) *golden examples* & bank soal `VERIFIED`.
  - **TWK, TKP, TIU Verbal:** AI + RAG menghasilkan `AI_DRAFT` beserta `source_citation` dan dukungan soal isomorfik (`parent_question_id`: sama tema, beda narasi).
  - **TIU Numerik:** *script generator* deterministik agar kunci 100% akurat matematis.
  - **TIU Figural:** ditandai `needs_manual_asset` pada parsing PDF; aset dibuat manual/SVG parametrik agar geometri presisi.
  - **Anti-Duplikasi Semantik:** *cosine similarity* (ambang uji awal 0,85) menandai kandidat mirip sebagai `DUPLICATE_SUSPECT`.
- **Perakitan Paket Kategori (Tepat 5 Soal):**
  - Sistem memprioritaskan soal ekstrak/soal `VERIFIED` yang cocok, lalu menambal kekurangannya hingga tepat **5 referensi `question_id`** (tanpa duplikasi teks soal).
  - Setiap paket memiliki **`question_set_hash`** (SHA-256 dari 5 ID terurut) untuk mendeteksi paket dengan kombinasi soal identik.
  - Status awal wajib **`DRAFT_REVIEW`**; admin meninjau, mengganti soal bila perlu, lalu menekan *Publish* (`PUBLISHED` + soal menjadi `VERIFIED`).
- **Tarik Paket & Pengacakan Otomatis:**
  - User dapat mengerjakan **Mini Packet (5 soal)** per kategori/sub-topik (atau rekomendasi sub-topik terlemah) maupun **Full Tryout (110 soal = 22 paket)**.
  - Sistem otomatis memilih paket yang `question_set_hash`-nya belum pernah dikerjakan user, lalu **mengacak urutan soal & opsi A–E** (menghormati `allow_option_shuffle`) sekali saat sesi dibuat.

### C. Ujian CAT & *Face Proctoring*
- UI fokus 100 menit, navigasi nomor 1–110 (atau 1–5), tombol *Ragu-ragu*, *auto-save*, dan timer sinkron server.
- **Mode `RANKED`:** kamera aktif wajib (`@mediapipe/tasks-vision` *client-side*). Deteksi `NO_FACE` (hilang minimal 3–5 detik dihitung 1x), `MULTIPLE_FACES`, dan `TAB_SWITCHED`. **3x peringatan**, pelanggaran ke-4 otomatis **`FLAGGED`** (tidak masuk Papan Peringkat Nasional).
- **Mode `CASUAL`:** dapat dikerjakan tanpa kamera, tidak masuk Papan Peringkat Nasional.
- **Anti-Sharing & Fair-Play:** maksimal **1 sesi `IN_PROGRESS` aktif per user** dalam satu waktu. Papan Peringkat Nasional hanya menghitung **percobaan pertama (`attempt_no = 1`)** per paket dengan `mode = 'RANKED'` dan `proctor_status = 'CLEAN'`.

### D. Ekonomi Kredit, `VIP User` (Harian / Mingguan) & Strategi Monetisasi Hibrida
- **Kuota Awal Gratis:** setiap akun baru mendapat **3x akses *Full Tryout* gratis**.
- **Aturan Kredit Poin (Ledger Pattern):**
  - *Check-in* harian: **`+1`** (bonus **`+2`** tiap kelipatan *streak* 7 hari).
  - Referral terverifikasi Tahap 2: **`+5`** (maks. **20 klaim/bulan**).
  - Menang *Daily Drop* (10 tercepat benar): **`+3`** (urutan ke-11+ benar = `0` kredit, tetap dapat pembahasan & catat *streak*).
  - Biaya 1x *Full Tryout*: **`-10`**.
  - **Batas Fungsi Kredit:** kredit **hanya** untuk *Full Tryout* reguler (`PUBLIC`)—**tidak** dapat digunakan untuk membeli `VIP User`, membuka pembahasan web, maupun mengunduh PDF.
- **Matriks Hak Akses & Harga Resmi (Strategi *Hybrid Tiering*):**

| Parameter | User Gratis (Tahap 2) | **`VIP Harian` (`VIP_DAILY`)** | **`VIP Mingguan` (`VIP_WEEKLY`)** | **Unlock Satuan** *(Non-VIP)* | **`VIP Mentor`** *(B2B)* |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Harga** | Rp0 | **`Rp7.500`** | **`Rp39.000`** | **`Rp12.000` / paket** | Kontrak B2B |
| **Durasi** | — | `1` hari (24 jam) | `7` hari | Permanen (1 sesi) | `valid_from`–`valid_until` |
| **Akses *Full Tryout*** | 3x awal, lalu `-10` kredit | Bebas (*fair-use*) | Bebas (*fair-use*) | — | Paket di `vip_cohort_packages` |
| **`daily_tryout_cap`** | — | **`3` sesi / hari** | **`2` sesi / hari** | — | Sesuai kontrak |
| **`weekly_tryout_cap`** | — | — | **`7` sesi / minggu** | — | Sesuai kontrak |
| ***Mini Packet* (5 soal)** | **`2` paket / hari** | Bebas (*soft-cap* 20/hari) | Bebas (*soft-cap* 20/hari) | — | Sesuai kontrak |
| **Paket Eksklusif** | `PUBLIC` | `PUBLIC` + `VIP_USER_ONLY` | `PUBLIC` + `VIP_USER_ONLY` | — | `PUBLIC` + `VIP_MENTOR_ONLY` |
| **Skor & Grafik Sub-topik** | **Gratis** | **Gratis** | **Gratis** | **Gratis** | **Gratis** |
| **Review Pembahasan Web** | Terkunci (`false`) | **Dipisah (`false`)** | **Bundling (`true`)** + watermark | **Terbuka (`true`)** | Sesuai kontrak cohort |
| **Unduh PDF Evaluasi** | Terkunci (`false`) | **Dipisah (`false`)** | **Dipisah (`false`)** *(anti-piracy)* | **Terbuka (`true`)** | Sesuai kontrak cohort |

- **Aturan Teknis `VIP User`:**
  - **Prioritas Pemotongan Akses:** jika user memiliki `VIP User` aktif, jatah VIP selalu dipakai lebih dulu dan **tidak memotong** `free_tryout_quota` maupun `credit_balance`.
  - **Review `Mini Packet`:** mengikuti flag `allow_review_unlock` dari entitlement aktif agar logika backend tetap tunggal dan konsisten; skor & grafik sub-topik tetap gratis untuk semua user.
  - **Proteksi Anti-Pembajakan:** *review* web yang terbuka di `VIP Mingguan` diberi ***watermark* tipis `@username`**; **`Unduh PDF`** tetap dipisahkan ke Unlock Satuan (`Rp12.000/paket`) untuk mencegah penyebaran file ke grup Telegram/WhatsApp.
  - **Auto-Stacking:** pembelian paket baru saat masih memiliki langganan aktif otomatis memperpanjang masa aktif secara berurutan mulai dari `ends_at` terjauh (disertai pemberitahuan jelas di UI bila tier berbeda, mis. `VIP Harian` → `VIP Mingguan`).
  - **Routing Pembayaran Midtrans:** arahkan **QRIS** sebagai metode utama untuk transaksi mikro (**`VIP Harian Rp7.500`** & **`Unlock Satuan Rp12.000`**), dan tampilkan **QRIS + Virtual Account** pada nominal lebih besar (**`VIP Mingguan Rp39.000`** atau *bundle*).

### E. Komunitas ala Threads, *Daily Drop*, Following & DM
- **Feed Diskusi:** teks singkat, *reply* 1 level nested, *like/upvote*, tab filter (`Semua`, `Mengikuti`, `Daily Drop`, `TWK`, `TIU`, `TKP`, `TIPS`, `KENALAN`, `CURHAT`), *cursor pagination*.
- ***Daily Drop* (1 Soal Gratis/Hari):**
  - Rilis otomatis pukul **`20.00 WIB`**.
  - Rotasi terjadwal: **Sen–Sel TWK, Rab–Kam TIU, Jum–Sab TKP, Min campuran**.
  - *Spoiler-free*: jawaban dipilih lewat tombol A–E pada kartu ter-pin; kolom komentar baru terbuka setelah user mengirim jawaban.
  - **10 pemenang tercepat benar** memperoleh `+3` kredit secara atomik (Redis `SETNX` + `DECR`/Lua Script + 1 DB Transaction) lengkap dengan *live counter* sisa kuota.
- **Follow / Following:** daftar *Pengikut* / *Mengikuti* di profil dan tab *Feed Mengikuti*.
- **Direct Message (DM) Real-Time (1-on-1):** berbasis WebSocket dengan mekanisme ***Message Request*** (jika belum saling *follow*, 1 pesan pembuka masuk folder "Permintaan" → *Terima* / *Tolak* / *Blokir*), status baca, `user_blocks`, dan *rate limit*.

### F. Laporan Konten, Moderasi Admin & Audit Log
- **Sisi User:** tombol **Laporkan** di setiap *thread* dan *reply* dengan kategori (`SPAM`, `SARA`, `SCAM_JUDOL`, `CHEATING_LEAK`, `INAPPROPRIATE`, `OTHER`) + catatan opsional. 1 user maks. 1 laporan `OPEN` per target yang sama.
- ***Auto-Hide*:** jika **5 pelapor unik berstatus `STAGE_2_VERIFIED`** melaporkan konten yang sama, konten otomatis disembunyikan sementara dan naik ke prioritas atas `/admin/moderation`.
- **Sisi Admin:** dashboard overview, kelola seluruh *thread*/komentar (cari, filter, *pin*, *soft-hide*, *restore*), antrean laporan, eksekusi (`DISMISS`, `HIDE_CONTENT`, `WARN`, `MUTE`, `SUSPEND`, `BAN`).
- **Ruang Lingkup Sanksi `MUTED`:** isolasi sosial saja (tetap bisa login, tryout, *Daily Drop* baca pembahasan, dan `/progress`; diblokir dari posting, reply, dan DM selama durasi sanksi mis. 1/3/7 hari).
- **Kewajiban Audit:** semua konten dimoderasi dengan *soft-hide* (tanpa *hard delete*), setiap aksi admin tercatat di `admin_audit_logs`, dan user menerima `user_notifications`.

### G. Kemitraan `VIP Mentor / Bimbel` (*Seat-Limited* B2B)
- **Aktivasi MVP:** *B2B Assisted* (admin membuat `vip_cohorts`, menentukan masa kontrak `valid_from`–`valid_until`, batas `max_seats`, hak `allow_review_unlock` & `allow_pdf_export`, lalu mengirim `invite_code` unik ke mitra).
- **Kursi Permanen:** kuota `used_seats` tidak otomatis kembali saat mentor mencabut peserta bermasalah (`REVOKED`). Hanya **Admin** yang dapat me-reset kursi untuk kasus salah daftar (kurang dari 24 jam & belum pernah tryout), tercatat di `admin_audit_logs`.
- **Cakupan Bank Soal MVP:** memakai bank soal resmi **nasibWNI** (upload soal khusus bimbel masuk Phase 2).
- **Persetujuan *Opt-In* Riwayat Publik:** form redeem kode menampilkan checkbox `share_public_history` (**tidak dicentang secara default**). Jika dicentang, mentor boleh melihat riwayat tryout publik peserta di luar paket kelas. User dapat mengubah/mencabut izin kapan saja.
- **Dashboard & Tracking Mentor (`/mentor`):**
  - Kartu kursi terpakai, salin kode undangan, ekspor rekap nilai CSV, rata-rata skor kelas per paket, dan sub-topik terlemah kelas.
  - **3 Indikator Otomatis "Perlu Perhatian" (*Early Warning*):**
    1. `INACTIVE_7D` — tidak menyelesaikan tryout lebih dari 7 hari sejak sesi terakhir (atau sejak bergabung jika belum pernah tryout).
    2. `SCORE_DROP_15` — skor total sesi terakhir turun lebih dari 15 poin dibanding sesi sebelumnya.
    3. `FAILED_PG_2X` — gagal *passing grade* pada 2 tryout berturut-turut.
  - **Detail Anak Bimbingan & Evaluasi:** grafik tren, penguasaan sub-topik, statistik *Daily Drop*, review sesi (sesuai izin & kontrak), dan **kirim catatan evaluasi (`mentor_feedbacks`)** dengan tag sub-topik fokus yang memicu notifikasi ke peserta.

### H. *Progress Tracking* Pribadi (User)
- KPI ringkasan (total tryout, skor tertinggi/rata-rata, persentase lulus PG, *streak* harian), grafik tren skor vs garis *passing grade* dinamis, statistik *Daily Drop* & integritas *Mode Ranked*.
- **Grafik kekuatan/kelemahan per sub-topik dibuka gratis** (memakai `exam_session_topic_stats`) beserta daftar 3 sub-topik prioritas dan panel **Catatan dari Mentor** (jika tergabung di `VIP Mentor`).

## 5. Kebutuhan Non-Fungsional
- **Anti-Race Condition:** kuota 10 pemenang *Daily Drop* atomik via Redis; kursi `VIP Mentor` & kuota/cap `VIP User` terkunci via `SELECT ... FOR UPDATE`; batas harian *Mini Packet* dicek atomik via Redis.
- **Anti-Scraping Konten:** *fair-use cap* `Full Tryout`, *soft-cap* teknis 20 *Mini Packet*/hari pada `VIP User`, *watermark* `@username` pada *review* web, dan pemisahan fitur Unduh PDF.
- **Privasi Data:** video webcam tidak pernah dikirim ke server; `birth_date`, `gender`, dan `email` tidak terekspos publik maupun ke mentor.
- **Kinerja:** target waktu respons API reguler kurang dari 200 ms; proses parsing PDF/LLM tidak pernah berjalan sinkron di request HTTP.
- **Responsivitas:** *mobile-first* untuk Komunitas, Profil, DM, VIP, dan Progress; *desktop-first* (tetap adaptif mobile) untuk ruang ujian CAT dan panel Admin/Mentor.

## 6. Metrik Keberhasilan (KPI MVP)
- Retensi D7 pengguna aktif melalui *Daily Drop* & Threads.
- Persentase peserta memilih *Mode Ranked* (kamera aktif).
- Rasio konversi pengguna gratis ke **`VIP Harian`**, **`VIP Mingguan`**, dan **Unlock Satuan**.
- Tingkat pembelian ulang (*repeat purchase* / *auto-stacking*) `VIP User`.
- Pertumbuhan organik melalui *referral* yang lolos `STAGE_2_VERIFIED`.
- Jumlah paket `vip_cohorts` aktif dan tingkat penyelesaian tryout peserta `VIP Mentor`.

## 7. Di Luar Ruang Lingkup MVP (Phase 2)
- Aplikasi mobile native (Android/iOS) & Dark Mode.
- Verifikasi OTP WhatsApp.
- Paket **`VIP Bulanan`** (`Rp89.000–Rp99.000`) & *add-on* **PDF-only** (`Rp5.000/file`) untuk sesi `VIP Mingguan`.
- Upload soal mandiri oleh mitra bimbel (*multi-tenant question bank*).
- *Fine-tuning* QLoRA di Google Colab T4 untuk generator varian isomorfik otomatis dari data `VERIFIED`.
- Ujian non-SKD (SKB, UTBK/SNBT, PPPK penuh, BUMN) dan video *live class*.

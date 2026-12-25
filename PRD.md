# PRD — Product Requirements Document: nasibWNI

| Field | Nilai |
| --- | --- |
| Produk | nasibWNI |
| Versi dokumen | 1.0 (Planning) |
| Status | Menunggu persetujuan pemilik proyek |
| Referensi terkait | `README.md`, `DESIGN.md`, `TECH_STACK.md`, `ARCHITECTURE.md`, `DATABASE.md`, `TASKS.md` |

## 1. Visi Produk

Menjadi **rumah bersama peserta SKD**: tempat belajar soal, mengukur kesiapan lewat tryout, dan tetap merasa didampingi lewat komunitas yang aktif.

> *"Belajar bersama, berjuang bersama, dan menghadapi nasib seleksi bersama."*

nasibWNI bukan bimbel yang menjual kelas. nasibWNI adalah gabungan aplikasi latihan ujian dan media sosial komunitas dengan identitas sendiri.

## 2. Tujuan Produk

| ID | Tujuan | Indikator keberhasilan (rencana) |
| --- | --- | --- |
| G1 | Memudahkan latihan soal SKD | Pengguna baru bisa menyelesaikan 1 sesi latihan ≤ 3 menit setelah registrasi |
| G2 | Membangun kebiasaan belajar | ≥ 60% pengguna aktif kembali dalam 7 hari (retensi D7 target) |
| G3 | Membangun komunitas yang aktif | Pengguna kembali membuka feed meski tidak sedang latihan |
| G4 | Memotivasi lewat data | Dashboard menampilkan progres & skor yang mudah dipahami |
| G5 | Siap berkembang | Arsitektur & skema data mendukung penambahan konten/fitur tanpa rewrite |

## 3. Target Pengguna & Persona

| Persona | Karakteristik | Kebutuhan utama |
| --- | --- | --- |
| P1 — Peserta CPNS pertama kali | Mahasiswa tingkat akhir / fresh graduate, cari tahu mulai dari mana | Peta materi, latihan bertahap, pembahasan jelas, teman seperjuangan |
| P2 — Pekerja yang belajar sambilan | Bekerja siang, belajar malam, waktu terbatas | Latihan singkat per materi, tryout simulasi CAT, statistik efisiensi waktu |
| P3 — Peserta repeat / kloter lanjutan | Pernah ikut seleksi, ingin naikkan skor tertentu | Analisis kelemahan TWK/TIU/TKP, riwayat nilai, tryout berkala |
| P4 — Kontributor komunitas | Rajan berbagi tips, cerita, semangat | Feed, postingan, komentar, reputasi/profil, moderasi yang adil |
| P5 — Admin / Moderator | Kurator soal & penjaga komunitas | CRUD soal & pembahasan, profil penilaian, moderasi laporan, pengumuman |

**Bahasa antarmuka:** Bahasa Indonesia (formal-ramah, tidak kaku seperti portal pemerintah, tidak hard-sell seperti bimbel).

## 4. Masalah yang Ingin Diselesaikan

1. **Belajar SKD terasa menyendiri dan melelahkan** → komunitas berbasis feed memberi dukungan sosial & rasa "tidak sendiri".
2. **Bank soal tersebar dan kualitas tidak konsisten** → satu bank soal terkurasi dengan pembahasan, filter, penanda, dan pelaporan kesalahan.
3. **Takut belum siap menghadapi CAT BKN** → simulasi tryout berbatas waktu dengan penilaian yang dapat dikonfigurasi sesuai regulasi terbaru.
4. **Tidak tahu progres sendiri** → dashboard ringkasan jumlah soal, skor per subtes, riwayat, dan target.
5. **Platform bimbel terlalu berorientasi pada penjualan** → konten inti gratis, monetisasi ditunda dan tidak mengganggu pengalaman.

## 5. Analisis Kompetitor & Pembeda

| Kategori | Contoh referensi | Kekuatan | Kekurangan / Celah nasibWNI |
| --- | --- | --- | --- |
| Bank soal & tryout SKD | LulusSKD, BelajarBro, platform tryout CAT lainnya | Materi & tryout lengkap, simulasi CAT | Umumnya transaksional: selesai latihan lalu keluar; minim ikatan sosial |
| Platform bimbel konvensional | Bimbel CPNS offline/online | Kelas terstruktur, pendampingan intensif | Biaya tinggi, fokus penjualan kelas, kurang cocok untuk belajar mandiri |
| Media sosial umum | Threads, X | Interaksi sosial cepat, feed ringan | Tidak ada konteks SKD, soal, tryout, atau progres belajar |
| Simulasi resmi | Simulasi CAT BKN | Referensi resmi bentuk ujian | Bukan komunitas dan bukan bank soal latihan harian |

**Pembeda (differentiator):**
- **Dua pilar dalam satu produk:** latihan terukur + komunitas yang membuat pengguna kembali tiap hari.
- **Identitas emosional "nasib WNI":** solidaritas sesama peserta, bukan janji "pasti lulus".
- **Regulasi sebagai konfigurasi, bukan kode:** penilaian mengikuti KepmenPANRB/BKN terbaru lewat `scoring_profiles`.
- **Gratis & ringan di MVP:** tanpa paywall dan tanpa iklan agresif.
- **Konten orisinal terkurasi:** soal ditulis mengikuti kisi-kisi resmi, ada alur review & pelaporan kesalahan.

## 6. User Stories

### A. Akun & Profil
| ID | Sebagai | Saya ingin | Agar |
| --- | --- | --- | --- |
| US-AUTH-01 | Pengguna baru | mendaftar dengan email, username, dan password | memiliki akun nasibWNI |
| US-AUTH-02 | Pengguna | login/logout dengan aman dan tetap login di perangkat saya | mengakses progres & komunitas |
| US-AUTH-03 | Pengguna | mengatur profil (foto, bio, username) | dikenal komunitas dengan identitas saya |
| US-AUTH-04 | Pengguna | reset password via email & verifikasi email | akun saya aman dan valid |
| US-AUTH-05 | Pengguna | mengikuti/membatalkan follow pengguna lain | melihat feed orang yang saya pilih |

### B. Bank Soal
| ID | Sebagai | Saya ingin | Agar |
| --- | --- | --- | --- |
| US-Q-01 | Pelajar | memilih TWK/TIU/TKP, materi, dan tingkat kesulitan | latihan sesuai kebutuhan |
| US-Q-02 | Pelajar | mencari soal berdasarkan kata kunci | menemukan materi tertentu cepat |
| US-Q-03 | Pelajar | menjawab soal dan langsung melihat pembahasan | memahami kesalahan saya |
| US-Q-04 | Pelajar | menandai soal untuk ditinjau & menyimpan favorit | mengulang soal penting nanti |
| US-Q-05 | Pelajar | melihat riwayat pengerjaan | mengetahui perkembangan |
| US-Q-06 | Pelajar | melaporkan soal yang salah/ambigu | kualitas bank soal terjaga |

### C. Tryout
| ID | Sebagai | Saya ingin | Agar |
| --- | --- | --- | --- |
| US-TO-01 | Peserta | mengerjakan tryout SKD lengkap dengan timer & navigasi nomor | berlatih sesuai kondisi CAT |
| US-TO-02 | Peserta | menandai ragu-ragu & jawaban tersimpan otomatis | tidak kehilangan jawaban saat gangguan |
| US-TO-03 | Peserta | melihat nilai total & per subtes setelah submit | tahu posisi dan kelemahan saya |
| US-TO-04 | Peserta | membuka pembahasan setelah tryout selesai | belajar dari hasil tryout |
| US-TO-05 | Peserta | melihat riwayat tryout | membandingkan skor antarwaktu |

### D. Komunitas
| ID | Sebagai | Saya ingin | Agar |
| --- | --- | --- | --- |
| US-SO-01 | Anggota | membaca feed "Mengikuti" dan "Untuk Kamu" | mendapat diskusi yang relevan |
| US-SO-02 | Anggota | membuat postingan teks (+ gambar) dan hashtag | berbagi cerita/tips |
| US-SO-03 | Anggota | menyukai, mengomentari, membalas, dan bookmark | berinteraksi & menyimpan informasi |
| US-SO-04 | Anggota | mencari postingan & melihat profil komunitas | menemukan topik dan teman |
| US-SO-05 | Anggota | melaporkan konten, memblokir/mute pengguna | komunitas tetap nyaman |
| US-SO-06 | Anggota | menerima notifikasi interaksi | tidak ketinggalan balasan |
| US-SO-07 | Anggota | memposting ulang (repost) postingan komunitas | menyebarkan info/tips berguna |
| US-SO-08 | Anggota | melihat trending topic & rank rekomendasi akun | menemukan diskusi dan teman baru |
| US-SO-09 | Anggota | mengunggah foto profil | identitas akun lebih personal |

### E. Dashboard, Notifikasi & Admin
| ID | Sebagai | Saya ingin | Agar |
| --- | --- | --- | --- |
| US-D-01 | Pengguna | melihat ringkasan progres, skor terakhir, statistik TWK/TIU/TKP, target, rekomendasi | belajar lebih terarah |
| US-N-01 | Pengguna | melihat notifikasi like/komentar/balasan/follow/pengumuman | responsif terhadap komunitas |
| US-AD-01 | Admin | mengelola pengguna, kategori, soal, pembahasan, tryout, profil penilaian & pengumuman | konten selalu akurat |
| US-AD-02 | Moderator | meninjau postingan/komentar & menangani laporan | komunitas aman dan tertib |
| US-AD-03 | Super Admin | mengelola role & melihat statistik platform | tata kelola & pertumbuhan terjaga |

## 7. Functional Requirements

### F-AUTH — Akun
- **F-AUTH-01** Registrasi: email unik, username unik (3–20 karakter `[a-z0-9_]`), password ≥ 10 karakter, display name.
- **F-AUTH-02** Login dengan email/username + password; session JWT httpOnly `Secure`, `SameSite=Lax`; logout menghapus cookie.
- **F-AUTH-02b** Login OAuth **Google, Discord, Facebook** (opsional per provider, aktif bila Client ID/Secret diisi); akun baru otomatis terverifikasi & tertaut di `oauth_accounts`; akun yang sudah ada hanya ditautkan bila emailnya terverifikasi.
- **F-AUTH-03** Verifikasi email via token sekali pakai (berlaku 24 jam).
- **F-AUTH-04** Lupa password → token reset sekali pakai (berlaku 1 jam), invalidasi session lama setelah reset.
- **F-AUTH-05** Profil: foto profil (maks 2 MB, WebP), bio maks 160 karakter, username dapat diubah (batas 1×/30 hari).
- **F-AUTH-06** Follow/unfollow; tidak boleh follow diri sendiri; batas 500 following per akun di MVP untuk anti-spam.
- **F-AUTH-07** Pengaturan akun: ganti password, notifikasi on/off per kategori, unduh/hapus data (V2 untuk penghapusan penuh).

### F-Q — Bank Soal
- **F-Q-01** Kategori TWK, TIU, TKP; materi bertingkat per kategori according to kisi-kisi resmi.
- **F-Q-02** Filter: kategori, materi, kesulitan (Mudah/Sedang/Sulit), status sudah/belum dikerjakan, favorit.
- **F-Q-03** Pencarian teks soal & pembahasan (indeks `pg_trgm`/full-text).
- **F-Q-04** Soal pilihan ganda A–E, 1 kunci jawaban, pembahasan teks, referensi sumber/sumber kisi-kisi.
- **F-Q-05** Sesi latihan: pilih jumlah soal (5/10/20), mode latihan langsung (pembahasan per soal) atau mode kuiz (pembahasan di akhir).
- **F-Q-06** Penanda soal ("ditandai untuk ditinjau"), soal favorit, riwayat jawaban per soal.
- **F-Q-07** Pelaporan kesalahan soal dengan alasan terstruktur + catatan; masuk antrean admin.
- **F-Q-08** Hanya soal berstatus `PUBLISHED` yang tampil di pengguna; perubahan soal dibuat versi baru, tidak menimpa riwayat jawaban.
- **F-Q-09** Sumber & legalitas soal: **dilarang menyalin/scraping bank soal berhak cipta pihak lain**. Konten dibangun dari (a) soal orisinal berbasis kisi-kisi publik BKN/PANRB, (b) **generator pola TIU orisinal** (`POST /api/v1/admin/questions/generate`), dan (c) **importer** (`backend/cmd/import-questions`) untuk soal milik pemilik proyek atau berlisensi jelas, dengan `reference_note` wajib mencantumkan sumber/lisensi dan status awal `REVIEW`.

### F-TO — Tryout
- **F-TO-01** Paket tryout terdiri dari kumpulan soal TWK/TIU/TKP + `scoring_profile_id`.
- **F-TO-02** Timer server-side berdasarkan `expires_at`; auto-submit saat waktu habis via worker + pengecekan saat setiap request.
- **F-TO-03** Navigasi nomor soal, filter status (belum dijawab / dijawab / ragu-ragu), penanda ragu-ragu.
- **F-TO-04** Autosave jawaban per soal (`PUT /api/v1/tryout-attempts/:id/answers/:questionId`), idempoten.
- **F-TO-05** Submit final bersifat idempoten (idempotency key); setelah submit, jawaban tidak dapat diubah.
- **F-TO-06** Penilaian dihitung **di server** dari snapshot `scoring_profiles` yang tersimpan di `tryout_attempts`, menghasilkan `twk_score`, `tiu_score`, `tkp_score`, `total_score`, `passed`.
- **F-TO-07** Halaman hasil: total & per subtes, ambang batas, jumlah benar/salah/kosong, waktu pengerjaan, tombol pembahasan.
- **F-TO-08** Riwayat tryout tidak dapat diubah meski regulasi/kunci soal berubah di kemudian hari.

### F-SO — Komunitas
- **F-SO-01** Feed dua tab: **Mengikuti** (postingan dari akun yang diikuti) dan **Untuk Kamu** (rekomendasi berbasis aktivitas/kategori sederhana; personalisasi lanjutan di V2).
- **F-SO-02** Postingan teks maks 500 karakter, opsional hingga 4 gambar (maks 5 MB/file, di-encode WebP), maks 5 hashtag.
- **F-SO-03** Like, komentar (maks 500 karakter), balasan komentar (kedalaman maks 3 level), bookmark.
- **F-SO-04** Profil komunitas: postingan, komentar, jumlah pengikut/mengikuti, tombol follow/block/mute/report.
- **F-SO-05** Hashtag klikabel → halaman topik; pencarian postingan & pengguna.
- **F-SO-06** Notifikasi interaksi & pengumuman platform.
- **F-SO-07** Pelaporan postingan/komentar/pengguna + blokir & mute (mute: sembunyikan tanpa berhenti mengikuti).
- **F-SO-08** Repost: pengguna dapat memposting ulang postingan orang lain (dengan atribusi), ditampilkan di feed & profil; notifikasi `POST_REPOST` ke pemilik postingan asli.
- **F-SO-09** Trending topic: daftar hashtag paling aktif 24 jam terakhir (dihitung dari `post_hashtags`, diperbarui job harian/inkremental) di rail kanan & Jelajahi.
- **F-SO-10** Foto profil: unggah 1 gambar (maks 2 MB, WebP) mengikuti alur `StorageService`.
- **F-SO-11** V2: feed rekomendasi berbasis minat lanjutan, thread panjang, balasan komentar lebih dalam.

### F-DASH — Dashboard
- **F-DASH-01** Ringkasan: total soal dikerjakan, akurasi, nilai tryout terakhir, streak belajar, aktivitas komunitas.
- **F-DASH-02** Statistik TWK/TIU/TKP (akurasi & skor rata-rata).
- **F-DASH-03** Grafik perkembangan nilai & target belajar harian (V2; MVP menampilkan tabel/ringkasan + target sederhana).
- **F-DASH-04** Rekomendasi latihan berdasarkan subtes terlemah.

### F-NOTIF — Notifikasi
- **F-NOTIF-01** Tipe: `POST_LIKE`, `POST_COMMENT`, `COMMENT_REPLY`, `USER_FOLLOW`, `POST_REPOST`, `ANNOUNCEMENT`.
- **F-NOTIF-02** Daftar notifikasi, tandai dibaca, hitungan belum dibaca, pengiriman realtime via SSE + fallback polling 30 detik.
- **F-NOTIF-03** Preferensi notifikasi per tipe di pengaturan akun.

### F-ADMIN — Admin & Moderasi
- **F-ADMIN-01** RBAC: `GUEST`, `USER`, `MODERATOR`, `ADMIN`, `SUPER_ADMIN` (matriks hak akses di `ARCHITECTURE.md`).
- **F-ADMIN-02** CRUD pengguna (lihat, suspend, ubah role oleh Super Admin), kategori/materi, soal & pembahasan, tryout, profil penilaian.
- **F-ADMIN-03** Moderasi: daftar laporan, tindakan (sembunyikan/hapus konten, peringatan, suspend), jejak audit.
- **F-ADMIN-04** Pengumuman platform (banner/Notifikasi).
- **F-ADMIN-05** Statistik platform (Jumlah pengguna aktif, soal, post, tryout; lanjutan di V2).

## 8. Non-Functional Requirements

| ID | Kategori | Persyaratan |
| --- | --- | --- |
| NFR-P1 | Performa | API feed & latihan p95 < 300 ms pada VPS 1 vCPU/1 GB (≤ 100 CCU) atau < 200 ms di 2 GB (≤ 300 CCU); halaman pertama < 2 detik di 4G; initial JS beranda ≤ 130 KB gzip |
| NFR-P2 | Skalabilitas | Satu proses aplikasi + PostgreSQL; query berbasis cursor pagination; index pada kolom query utama; antrean & realtime berada balik interface agar bisa ditingkatkan ke Redis/multi-instance tanpa rewrite |
| NFR-A1 | Ketersediaan | Target 99,5% uptime bulanan; backup database harian + restore teruji |
| NFR-S1 | Keamanan | Argon2id, RBAC di server, validasi Zod, parameterized query, proteksi XSS/CSRF, rate limiting, audit log admin |
| NFR-S2 | Privasi | Data sensitif tidak tampil di log; pengguna dapat ekspor data; password tidak pernah dikembalikan API |
| NFR-U1 | UX / Mobile | Mobile-first, navigasi bawah di layar ≤ 768 px, target sentuh ≥ 44 px |
| NFR-U2 | Aksesibilitas | Kontras ≥ 4.5:1, label form, fokus keyboard terlihat, target WCAG 2.1 AA |
| NFR-M1 | Pemeliharaan | TypeScript strict, tes otomatis pada mesin penilaian & alur auth/submit tryout, log terstruktur JSON |
| NFR-L1 | Legal | Konten soal orisinal/berlisensi; kebijakan privasi & aturan komunitas tersedia sebelum peluncuran |
| NFR-P4 | Multi-platform | Satu codebase menghasilkan **versi Web** dan **Android APK** (Capacitor WebView ke `APP_URL` HTTPS); UI mobile-first dengan safe-area & navigasi back Android; tidak ada fitur yang hanya ada di satu platform di MVP |

## 9. Cakupan MVP & Prioritas Fitur

**Prinsip:** dua pilar utama MVP = **Bank Soal + Komunitas**. Fitur lain mengikuti fondasi yang stabil.

### MVP (P0 — wajib untuk peluncuran pertama)
1. Akun: registrasi, login/logout, profil, verifikasi & reset password, follow/unfollow.
2. Bank soal: TWK/TIU/TKP, filter & pencarian, latihan, pembahasan, penanda, favorit, riwayat, lapor soal.
3. Tryout: 1 profil penilaian aktif + minimal 1 paket tryout lengkap, timer, autosave, submit, hasil, pembahasan, riwayat.
4. Komunitas (Threads-style lengkap): feed (Mengikuti + Untuk Kamu), post teks+gambar, like, komentar/balasan, **repost**, bookmark, follow, hashtag, **trending topic**, pencarian, profil komunitas + **upload foto profil**, lapor, blokir/mute.
5. Dashboard ringkasan + rekomendasi latihan dasar.
6. Notifikasi in-app (SSE + fallback polling, termasuk `POST_REPOST`) & pengumuman.
7. Admin inti: soal/kategori/pembahasan/tryout/profil penilaian, moderasi laporan, pengumuman, suspend pengguna.
8. Infrastruktur: VPS 1 vCPU/2 GB (Docker Compose: Go API + Go worker + Next.js + PostgreSQL 16 + Redis 7 + Caddy+SSL), backup `pg_dump | zstd` otomatis, monitoring eksternal.
9. Paket Android APK (Capacitor) + PWA manifest: siap di-build lewat Gradle/Android SDK atau GitHub Actions, mengarah ke versi Web produksi yang sama.

### V2 (P1 — pengalaman belajar & komunitas diperdalam)
- Rekomendasi feed berbasis minat lanjutan & thread panjang.
- Grafik nilai & analitik per materi, target belajar harian/streak lanjutan, kuis harian.
- Ekspansi paket tryout, mode latihan berbasis kelemahan, dark mode.
- OAuth (Google), penyimpanan gambar ke S3/R2, WebSocket notifikasi, ekspor data pengguna.

### V3 (P2 — lanjutan & monetisasi)
- Monetisasi non-intrusif: dukungan komunitas/sukarela, tryout premium & paket latihan tambahan, tetap dengan bank soal dasar gratis.
- Analitik prediktif & rekomendasi adaptif, badge/pencapaian, API publik terbatas, aplikasi mobile native (jika terbukti dibutuhkan).

**Out of scope MVP:** chat pribadi/DM realtime, live stream, kelas berbayar, pembayaran, multi-bahasa, multi-tenant instansi, machine learning moderasi, Kubernetes.

## 10. Acceptance Criteria (Ringkas)

| Fitur | Given / When / Then |
| --- | --- |
| Registrasi | Given email belum terdaftar, When submit data valid, Then akun dibuat, email verifikasi terkirim, session aktif, password tersimpan sebagai Argon2id |
| Latihan | Given soal `PUBLISHED`, When pengguna menjawab & submit sesi, Then skor & pembahasan tampil, riwayat tercatat, soal dapat ditandai/favorit |
| Tryout | Given tryout aktif dengan profil penilaian, When pengguna submit sebelum `expires_at`, Then nilai dihitung server-side sesuai snapshot profil, jawaban terkunci, riwayat immutable |
| Tryout habis waktu | Given `expires_at` lewat, When request jawaban/submit masuk, Then sistem menolak perubahan & auto-submit jawaban terakhir |
| Postingan | Given teks ≤ 500 karakter & ≤ 4 gambar valid, When diposting, Then post tampil di feed pengguna & pengikut, hashtag terindeks, notifikasi follow tidak dikirim ke diri sendiri |
| Interaksi | Given post milik pengguna A, When B menyukai/mengomentari, Then A menerima notifikasi tepat satu kali per aksi (idempoten) |
| Moderasi | Given laporan masuk, When moderator menindak "sembunyikan", Then post tidak tampil di feed publik, pelapor & pemilik mendapat status, audit log tercatat |
| RBAC | Given role `USER`, When mengakses endpoint `/api/v1/admin/*`, Then server mengembalikan `403 FORBIDDEN` |

## 11. Batasan, Ketergantungan & Asumsi

| Item | Penjelasan |
| --- | --- |
| Regulasi SKD | Berubah tiap tahun (KepmenPANRB/BKN). Baseline riset 2026 (110 soal, 100 menit, TWK 65/TIU 80/TKP 166) **harus diverifikasi dari dokumen resmi** sebelum seed produksi; disimpan sebagai data konfigurasi |
| Penilaian TKP | Asumsi bobot pilihan A–E = 1–5 dan TWK/TIU = 5 poin/benar; dibuat konfigurabel per profil |
| Perankingan 3× formasi | Tidak dapat dihitung nasibWNI (butuh data peserta & formasi resmi); ditampilkan sebagai informasi/estimasi, bukan hasil resmi |
| Bank soal | Harus ditulis/dikurasi tim atau pemilik proyek; tidak menyalin soal berhak cipta |
| Email transaksional | Butuh SMTP (mis. Resend / SES / SMTP VPS) untuk verifikasi & reset password — belum dibeli/dikonfigurasi di planning |
| Moderasi | MVP mengandalkan laporan pengguna + tinjauan manual admin |
| Sumber daya | Direncanakan dikerjakan tim kecil/pemilik proyek; MVP target 6–8 minggu (lihat `TASKS.md`). Arsitektur satu proses & satu instance: cache/rate-limit/SSE lokal, worker kooperatif ber-chunk; tidak ada HA otomatis → mitigasi backup offsite + restore drill |
| Build APK | Membutuhkan JDK 17 + Android SDK 35 (atau GitHub Actions) & keystore signing untuk release; APK adalah pembungkus WebView ke `APP_URL` HTTPS, sehingga **wajib ada web produksi yang aktif** |
| Domain & VPS | Belum dibeli; rekomendasi spesifikasi ada di `TECH_STACK.md` |

## 12. Persetujuan

Dokumen ini menjadi acuan `DESIGN.md`, `TECH_STACK.md`, `ARCHITECTURE.md`, `DATABASE.md`, dan `TASKS.md`. Perubahan cakupan wajib memperbarui dokumen terkait terlebih dahulu.

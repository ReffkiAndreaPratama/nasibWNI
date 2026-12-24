# Design System & UI/UX Guidelines — nasibWNI

## 1. Identitas Visual & Prinsip Desain
- **Brand:** **nasibWNI** *(by Nara Grup)* — terasa tegas, tepercaya, relatable bagi pejuang ASN, dan jauh dari kesan kaku/birokratis.
- **Tema MVP:** **Light Mode saja** (optimasi kenyamanan membaca soal panjang 100 menit dan konsistensi kontras grafik). *Dark Mode masuk Phase 2.*
- **Dua Nuansa, Satu Sistem:**
  - **Ruang Ujian CAT & Latihan Paket 5 Soal:** tenang, minim distraksi, kontras tinggi.
  - **Komunitas (Threads), Profil, VIP, DM & Progress:** hidup, cepat discan, ramah *mobile-first*.
- **Arsitektur Komponen:** pisahkan `Navbar`, `Sidebar`, dan `Footer` dari konten halaman. Gunakan **Modal Pop-up** untuk aksi CRUD ringan (tulis *thread*, edit profil/bio, klaim *check-in*, lapor konten, redeem VIP Mentor, catatan mentor, tukar soal, dan form admin).

## 2. Palet Warna Resmi
| Token | Hex | Kegunaan |
| :--- | :--- | :--- |
| `primary` | `#1D4ED8` (Royal Blue) | Tombol aksi utama, tab aktif, grafik skor utama |
| `primary-hover` | `#1E40AF` | State hover/pressed tombol utama |
| `primary-soft` | `#EFF6FF` | Latar highlight kartu *Daily Drop*, badge info |
| `vip-gold` | `#D97706` (Amber Gold) | Badge **`VIP`**, sorotan kartu **`VIP Mingguan`**, ikon mahkota |
| `vip-soft` | `#FEF3C7` (Amber 100) | Latar badge status `VIP User` aktif |
| `bg-canvas` | `#F8FAFC` (Slate 50) | Latar utama aplikasi |
| `surface` | `#FFFFFF` | Kartu soal, postingan Threads, modal, panel grafik |
| `border` | `#E2E8F0` (Slate 200) | Pemisah tipis antar item & kartu |
| `text-main` | `#0F172A` (Slate 900) | Teks soal, judul, postingan utama |
| `text-muted` | `#64748B` (Slate 500) | Timestamp, chip metadata, label pendukung |
| `success` | `#059669` (Emerald 600) | Lulus *passing grade*, jawaban benar, badge `CLEAN` |
| `warning` | `#D97706` (Amber 600) | Tombol "Ragu-ragu", sisa kuota *Daily Drop* menipis, `Pasif 7+ hari` |
| `danger` | `#DC2626` (Red 600) | Pelanggaran *proctoring*, waktu kurang dari 5 menit, jawaban salah, `Turun 15+ poin` |

## 3. Tipografi
- **UI, Komunitas & Teks Soal:** `Plus Jakarta Sans` (fallback `Inter`, sans-serif).
- **Timer, Skor, Counter & Angka TIU:** `JetBrains Mono` dengan `tabular-nums` agar digit tidak bergoyang saat hitung mundur.
- **Skala Dasar:** `12px` (badge/chip), `14px` (feed kompak/tabel), `16px` (teks soal/body), `18–20px` (judul kartu), `24–32px` (KPI skor/header halaman).

## 4. Peta Layout Halaman Utama

### A. Publik & Onboarding
1. **Landing Page (`/`):** Hero jelas (*nasibWNI — Tryout SKD Kisi-kisi 2026 + Proctoring Jujur + Komunitas Harian*), preview *Daily Drop* & grafik progres, perbandingan ringkas tier (`Gratis` / `VIP Harian Rp7.500` / `VIP Mingguan Rp39.000` / `Unlock Satuan Rp12.000`), CTA daftar gratis (**3x Tryout Gratis**).
2. **Verifikasi Tahap 2 (`/verify-profile`):** *stepper* 2 langkah (`1. Akun dibuat` → `2. Lengkapi Data Diri`). Banner: *"Selesaikan data diri untuk mengaktifkan kode referralmu dan mencairkan bonus teman."* Form nama lengkap, gender, tanggal lahir, daerah (provinsi/kota), dan status pendidikan.

### B. Aplikasi User (`(app)`)
3. **Dashboard (`/dashboard`):** ringkasan kuota tryout gratis, saldo kredit + tombol *Check-in Harian* & *Salin Kode Referral*, banner tipis *"Ingin bebas tryout harian/mingguan? Lihat Paket VIP"* (tampil hanya untuk non-VIP), input **"Punya Kode VIP Mentor/Bimbel?"** (checkbox *opt-in* `share_public_history` default tidak dicentang + catatan email/tanggal lahir/DM tetap privat), serta pintasan *Daily Drop* hari ini.
4. **Paket VIP User (`/vip`):**
   - Kartu status aktif di atas (contoh: *"VIP Mingguan Aktif • Berakhir 31 Des 2026, 20.53 WIB • Jatah hari ini: 1/2 • Minggu ini: 3/7"*), tombol **Perpanjang**.
   - Perbandingan 3 kartu berdampingan (mobile: stack vertikal): **`Gratis`** | **`VIP Harian — Rp7.500`** | **`VIP Mingguan — Rp39.000` *(Badge "Paling Hemat" beraksen `vip-gold`)***.
   - Catatan jelas per kartu: perbedaan **Review Web** vs **Unduh PDF (`Rp12.000` satuan)**, batas *fair-use*, dan *notice* **auto-stacking** bila user membeli paket berbeda saat masih aktif (mis. fitur review web `VIP Mingguan` mulai berlaku setelah masa `VIP Harian` selesai).
   - Hint pembayaran: **QRIS** ditampilkan sebagai opsi default pada `VIP Harian` / `Unlock Satuan`; **QRIS + VA** pada `VIP Mingguan`.
5. **Latihan Paket 5 Soal (`/practice`):** badge sisa kuota harian (`MiniPacketQuotaPill`: `Sisa hari ini: 2/2 paket` untuk Gratis, atau `Akses Bebas VIP` untuk VIP), kartu kategori & sub-topik 2026 (*Penalaran Induktif*, *Perbandingan 2–3 Data*, *Penalaran Matriks 3×3*, *Adaptasi TIK*), filter sub-topik terlemah, dan tombol **`Mulai Paket Acak (5 Soal)`**.
6. **Daftar Tryout (`/tryout`):** label badge **`VIP User`** pada paket `VIP_USER_ONLY` dan **`VIP Mentor`** pada paket `VIP_MENTOR_ONLY`. Tombol `Mulai Tryout` selalu menampilkan sumber akses secara transparan: **`Pakai Akses VIP`**, **`Pakai Kuota Gratis (sisa X)`**, atau **`Pakai 10 Kredit`**.
7. **Ruang Ujian (`MINI_PACKET` & `FULL_TRYOUT` — `/exam/[sessionId]`):**
   - Header tipis: judul paket/sesi, timer mono, **`ProctorStatusPill`**, tombol Selesai.
   - Desktop 2 kolom (70% kiri soal & opsi A–E min. tinggi `44px` + *Sebelumnya / Ragu-ragu / Selanjutnya* | 30% kanan preview webcam mini *collapsible* + grid nomor `1–110` atau `1–5`). Adaptif drawer di mobile.
8. **Hasil & Paywall (`/results/[id]`):**
   - **Terbuka Gratis:** skor TWK/TIU/TKP, status lulus PG, badge *proctoring* (`CLEAN` / `FLAGGED`), **`SubTopicMasteryCard`**, dan **`WeaknessInsightCard`** utuh tanpa blur.
   - **Pembahasan Web:** bila `is_review_unlocked == true`, tampilkan pembahasan lengkap berlatar **`ReviewWatermark`** tipis diagonal `@username` (pointer-events none). Tombol **Unduh PDF** tetap terpisah bila `allow_pdf_export == false` (tampilkan CTA `Unlock PDF & Permanen — Rp12.000`).
   - **Terkunci Penuh:** bila belum terbuka, tampilkan **`PaywallCard`** *soft-blur* menutupi daftar pembahasan & PDF dengan 2 opsi CTA: **`Buka Paket Ini (Rp12.000 • QRIS)`** dan **`Lihat VIP Mingguan (Rp39.000)`**.
9. **Perkembangan Saya (`/progress`):** KPI (`StatCard`), **`ScoreTrendChart`** (`Total/TWK/TIU/TKP` + garis PG), **`SubTopicMasteryCard`** + **`WeaknessInsightCard`** + panel **Catatan dari Mentor** (badge `Baru` & chip sub-topik fokus), tabel riwayat tryout.
10. **Komunitas Threads (`/community`):** *single-column feed* `max-w-2xl` (*mobile-first*), **`DailyDropCard`** ter-pin, tab filter (`Semua`, `Mengikuti`, `Daily Drop`, `TWK`, `TIU`, `TKP`, `TIPS`, `KENALAN`, `CURHAT`), modal `Tulis Thread`. Konten *hidden* menampilkan *placeholder* moderasi rapi.
11. **Profil Pengguna (`/u/[username]`):** avatar, nama tampilan, **`VipBadge`** (jika `VIP User` aktif), `@username`, **`Ikuti`/`Mengikuti`**, **`Kirim Pesan`**, counter **`Pengikut | Mengikuti`**, chip `Daerah • Pendidikan (opsional) • Instansi Impian`, bio, tab `Thread | Balasan`. Pemilik melihat **`Edit Profil`**, **`Kode Referral`**, dan toggle izin `share_public_history` per cohort `VIP Mentor`.
12. **Direct Message (`/messages`):** desktop *split-pane* (tab `Utama` & `Permintaan`, menu `Blokir / Laporkan`); mobile navigasi list → ruang chat penuh.

### C. Panel Mentor (`/mentor`)
13. **Dashboard Cohort (`/mentor`):** kartu kuota kursi (`42/50 user`), salin `invite_code`, `Export CSV`, grafik rata-rata kelas, **Sub-topik Terlemah Kelas**, filter **`Perlu Perhatian`**, tabel peserta dengan **`AtRiskStudentPill`**.
14. **Detail Track Anak Bimbingan (`/mentor/cohorts/[cohortId]/members/[userId]`):** badge cakupan data (`Hanya Paket Kelas` / `Termasuk Tryout Publik`), `ScoreTrendChart`, `SubTopicMasteryCard`, statistik *Daily Drop*, riwayat sesi & review, serta **`MentorFeedbackModal`**.

### D. Panel Admin (`/admin`)
15. **`/admin`:** KPI platform (user Tahap 1 vs Tahap 2, subscriber `VIP User` aktif, pendapatan order, laporan `OPEN`, kursi `VIP Mentor`).
16. **`/admin/blueprints`:** *drag-and-drop* upload PDF/DOCX/CSV/JSON kisi-kisi, label versi, *progress stepper* worker, ringkasan ekstrak/reuse/generate.
17. **`/admin/packets`:** kartu paket kategori tepat 5 soal, badge sumber, peringatan `Set Soal Identik` & `Butuh Aset Gambar`, modal tukar 1 soal, **`Publish Paket`**.
18. **`/admin/questions`:** CRUD bank soal, modal varian isomorfik AI, antrean `AI_DRAFT` / `DUPLICATE_SUSPECT`.
19. **`/admin/moderation`:** tab `Laporan Masuk` & `Semua Thread/Komentar`, badge pelapor unik, modal eksekusi moderasi.
20. **`/admin/users`:** filter role/status, sanksi (`MUTED`/`SUSPENDED`/`BANNED`), koreksi data terkunci.
21. **`/admin/vip-plans` *(Khusus `VIP User`)*:** CRUD `user_vip_plans` (harga, durasi, cap harian/mingguan, toggle `allow_review_unlock` & `allow_pdf_export`, aktif/nonaktif), tabel subscriber aktif, dan tombol *revoke* darurat.
22. **`/admin/vip-mentors` *(Khusus `VIP Mentor` B2B)*:** CRUD `vip_cohorts`, *progress bar* kursi, reset kursi darurat (kurang dari 24 jam & 0 tryout), generate `invite_code`.
23. **`/admin/audit-logs`:** tabel riwayat aksi admin (*read-only*).

## 5. Komponen Kunci Reusable
- **`VipTierCard` & `VipBadge`:** kartu perbandingan tier di `/vip` dan badge emas kecil `VIP`.
- **`MiniPacketQuotaPill`:** indikator sisa kuota `Mini Packet` harian (`2/2` atau `Akses Bebas VIP`).
- **`ReviewWatermark`:** *overlay* tipis berulang `@username` di seluruh halaman pembahasan web yang terbuka (`user-select: none` ringan sebagai friksi *copy-paste*).
- **`PaywallCard`:** *soft-blur* daftar pembahasan/PDF dengan CTA **Unlock Satuan (Rp12.000)** & **VIP Mingguan (Rp39.000)**.
- **`DailyDropCard`, `ThreadItem`, `ReplyItem`, `ReportModal`, `FollowButton`, `ProfileEditModal`, `VerificationBanner`.**
- **`ProctorStatusPill`, `CreditBadge`, `CheckinModal`, `ConversationList`, `ChatBubble`, `ChatInput`.**
- **`ScoreTrendChart`, `SubTopicMasteryCard`, `WeaknessInsightCard`, `StreakCard`, `ProgressDeltaBadge`, `AtRiskStudentPill`, `MentorFeedbackModal`.**

## 6. Aksesibilitas & State
- *Skeleton loader* untuk *feed*, grafik, katalog VIP, dan daftar paket.
- Modal izin kamera ramah saat ditolak browser (tawarkan panduan atau pindah ke `Mode Casual`).
- Kontras teks minimal WCAG AA (`4.5:1`) dan area klik opsi jawaban minimal `44px`.

# DESIGN — UI/UX & Identitas Visual: nasibWNI

| Field | Nilai |
| --- | --- |
| Produk | nasibWNI |
| Versi dokumen | 1.0 (Planning) |
| Prinsip | Modern, minimalis, profesional, berkarakter komunitas, bukan tampilan bimbel lama |
| Referensi terkait | `PRD.md`, `TECH_STACK.md`, `ARCHITECTURE.md` |

## 1. Konsep UI/UX

nasibWNI memadukan **ketenangan alat belajar** dan **kehangatan komunitas**:
- Halaman akademik (bank soal, tryout) terasa fokus, bersih, minim distraksi, mirip ruang ujian yang tenang.
- Halaman komunitas terasa ringan, cepat, dan akrab seperti feed percakapan, tanpa iklan agresif ataupun tombol "Beli Kelas".
- Transisi antar dua dunia ini mulus lewat navigasi yang sama: pengguna bisa berhenti mengerjakan soal, membaca cerita teman, lalu kembali latihan tanpa kehilangan konteks.

**Kata kunci desain:** *tenang, hangat, berani, solidaritas, jelas*.

**Larangan visual:** meniru logo, palet khas, ikon, atau tata letak khas Threads/Instagram maupun platform bimbel tertentu; menggunakan foto wajah/orang sebagai simbol "pasti lulus"; menampilkan angka passing grade sebagai jaminan kelulusan.

## 2. Identitas Visual

### 2.1 Logo & Simbol
- **Wordmark:** `nasibWNI` — huruf kecil `nasib`, kapital `WNI`, menggunakan Plus Jakarta Sans ExtraBold; `WNI` diberi aksen warna `Merah Kebangsaan`.
- **Mark (ikon aplikasi):** dua tanda kurung melengkung yang saling mengapit sebuah titik/tanda centang kecil — melambangkan *"berjuang bersama menuju satu titik"*. Bentuk geometris sederhana, mudah dirender 24 px hingga 512 px, tidak menyerupai logo platform lain.
- **Tagline (di landing/about):** *"Belajar bersama, berjuang bersama."*

### 2.2 Palet Warna

| Token | Hex | Kegunaan |
| --- | --- | --- |
| `brand.primary` / Merah Kebangsaan | `#C6363C` | CTA utama, brand mark, indikator aktif |
| `brand.primaryHover` | `#A92B30` | State hover CTA |
| `brand.primarySoft` | `#FBECEC` | Background badge/label brand |
| `ink.900` / Tinta Malam | `#17171B` | Teks utama, judul |
| `ink.700` | `#3C3C44` | Teks sekunder |
| `ink.500` | `#6F6F79` | Teks pendukung, caption, placeholder |
| `surface.paper` / Kertas | `#FAF8F5` | Background halaman utama (hangat, tidak putih menyilaukan) |
| `surface.card` | `#FFFFFF` | Kartu, feed item, panel soal |
| `surface.subtle` / Abu Kabut | `#F1EDE8` | Background input, chip, hover ringan |
| `border.default` | `#E4DFD8` | Garis pemisah & border kartu |
| `feedback.success` / Hijau Lulus | `#2F8F5B` | Jawaban benar, status lolos |
| `feedback.successSoft` | `#E8F5EE` | Background badge benar |
| `feedback.danger` | `#C6363C` | Jawaban salah, laporan, status berhenti |
| `feedback.warning` / Kuning Semangat | `#D99A2B` | Ragu-ragu, peringatan, streak |
| `feedback.info` | `#3568B2` | Informasi, pengumuman |
| `accent.gold` | `#E0A42B` | Pencapaian/target belajar |

Kontras teks utama pada `surface.paper` ≈ 16:1; `brand.primary` pada putih ≈ 5,3:1 (memenuhi WCAG AA untuk teks normal).

**Dark mode (V2, token disiapkan sekarang):** `surface.paper` → `#121215`, `surface.card` → `#1C1C21`, `ink.900` → `#F5F3F0`, `brand.primary` → `#E2545A`. Semua warna hanya diakses lewat CSS variable, tidak hardcode di komponen.

### 2.3 Typography

| Peran | Font | Skala |
| --- | --- | --- |
| Display / Heading | **Plus Jakarta Sans** (700–800) | H1 32/40, H2 24/32, H3 18/26 (desktop); H1 26/34 (mobile) |
| Body / UI | **Plus Jakarta Sans** (400–600) | Body 15/24, Small 13/20, Caption 12/16 |
| Angka & Timer | **JetBrains Mono** (500–700) | Timer tryout 28/36, skor & statistik 20/28, `tabular-nums` |

Plus Jakarta Sans dipilih karena kualitas tipografi Indonesia yang baik dan karakter modern; fallback sistem `-apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`. Font di-self-host agar tidak bergantung CDN eksternal.

### 2.4 Spacing, Radius & Elevasi
- **Spacing scale (grid 4 px):** `2, 4, 8, 12, 16, 20, 24, 32, 40, 48, 64`.
- **Radius:** `sm 8 px` (input, chip), `md 12 px` (kartu soal, tombol), `lg 16 px` (panel, modal), `full 9999 px` (avatar, pill, CTA feed).
- **Elevasi:** `shadow-sm` (kartu feed), `shadow-md` (dropdown/popover), `shadow-lg` (modal). Gunakan border tipis alih-alih bayangan berat; tidak ada glassmorphism berlebih.
- **Ikon:** Lucide Icons (stroke 1.75 px, konsisten 20 px default, 24 px di navigasi utama). Ikon selalu disertai label/aria-label.

## 3. Design System (Komponen Inti)

| Komponen | Varian | Aturan |
| --- | --- | --- |
| `Button` | `primary`, `secondary`, `ghost`, `danger`; ukuran `sm/md/lg` | Tinggi min 40 px (mobile 44 px), radius 12 px, state hover/active/disabled/loading jelas |
| `Input` / `Textarea` | `default`, `error`, `withIcon` | Label selalu tampil, pesan error di bawah, focus ring `brand.primary` 2 px |
| `Card` | `flat`, `elevated`, `interactive` | Padding 16–24 px, radius 16 px, border `border.default` |
| `Badge` / `Chip` | `brand`, `success`, `warning`, `neutral` | Pill 12 px, used untuk kategori, kesulitan, status |
| `PostCard` | teks, +gambar, +repost | Avatar 40 px, nama + `@username` + waktu relatif, body ≤ 5 baris dengan "Baca selengkapnya", grid gambar 1–4, label "Memposting ulang @…" pada repost, aksi Like/Komentar/Repost/Bookmark/Share |
| `QuestionCard` | latihan, pembahasan, mode ujian | Nomor soal, kategori & materi, stem, opsi A–E (radio-like), tombol "Tandai ragu-ragu"/"Simpan", pembahasan muncul sesuai mode |
| `TimerPill` | normal, warning (< 10 menit), danger (< 3 menit) | `tabular-nums`, sticky di header tryout, tidak memicu layout shift |
| `ProgressBar` | progres sesi, target harian | Tinggi 6 px, warna `brand.primary` |
| `NavTab` | desktop sidebar, mobile bottom bar | Indikator aktif berupa pill/underline + warna brand |
| `Modal` / `Sheet` | konfirmasi submit, lapor, hapus | Focus trap, Escape untuk tutup, konfirmasi untuk aksi destruktif |
| `EmptyState` | feed kosong, soal tidak ditemukan | Ilustrasi sederhana + ajakan konkret (mis. "Ikuti 3 teman pertama") |
| `Toast` | success, error, info | Pojok kanan bawah (desktop), atas (mobile), auto-dismiss 4 detik |

## 4. Layout & Navigasi

### 4.1 Desktop (≥ 1024 px) — 3 Kolom
```text
┌──────────────┬─────────────────────────────┬──────────────────┐
│ Sidebar 240  │ Konten utama (maks 680 px)  │ Rail kanan 300   │
│ - Beranda    │ Feed / Latihan / Tryout /   │ - Progres saya   │
│ - Bank Soal  │   Dashboard / Profil        │ - Target harian  │
│ - Tryout     │                             │ - Trending       │
│ - Dashboard  │                             │ - Siap diikuti   │
│ - Notifikasi │                             │ - Info regulasi  │
│ - Profil     │                             │                  │
│ - [Admin]    │                             │                  │
└──────────────┴─────────────────────────────┴──────────────────┘
```
Halaman latihan & tryout memakai **layout fokus 1 kolom** (sidebar tetap, rail kanan disembunyikan) agar perhatian tidak terpecah.

### 4.2 Mobile (≤ 768 px) — Bottom Navigation 5 Tab
`Beranda` · `Latihan` · `Tryout` · `Notifikasi` · `Profil`
- Header sticky 56 px dengan wordmark + tombol pencarian & notifikasi (di halaman tertentu).
- Komposer postingan berupa tombol mengambang (`FAB`) di Beranda.
- Target sentuh minimum 44 × 44 px; area aman bottom nav memperhatikan `safe-area-inset-bottom`.

### 4.3 Peta Navigasi Halaman

```mermaid
flowchart LR
  L[Landing / About] --> AUTH[Login / Register / Lupa Password / Verifikasi]
  AUTH --> FEED[Beranda: Feed Mengikuti & Untuk Kamu]
  FEED --> POST[Detail Postingan & Balasan]
  FEED --> COMPOSE[Komposer Post]
  FEED --> EXPLORE[Jelajahi: Pencarian & Hashtag]
  FEED --> DASH[Dashboard Belajar]
  DASH --> BANK[Bank Soal: TWK / TIU / TKP]
  BANK --> FILTER[Filter Materi & Kesulitan]
  FILTER --> PRACTICE[Sesi Latihan / Pembahasan]
  DASH --> TO_LIST[Daftar Tryout]
  TO_LIST --> TO_INTRO[Intro & Profil Penilaian]
  TO_INTRO --> TO_EXAM[Ujian: Timer + Navigasi Nomor]
  TO_EXAM --> TO_RESULT[Hasil Nilai per Subtes]
  TO_RESULT --> TO_REVIEW[Pembahasan Tryout]
  FEED --> PROFIL[Profil Saya / Profil Pengguna]
  PROFIL --> SETTINGS[Pengaturan Akun]
  FEED --> NOTIF[Notifikasi]
  NOTIF --> POST
  SETTINGS --> ADMIN[Admin Dashboard: Role ≥ Moderator]
  ADMIN --> ADM_Q[Kelola Soal & Profil Penilaian]
  ADMIN --> ADM_MOD[Moderasi & Laporan]
  ADMIN --> ADM_USER[Kelola Pengguna & Pengumuman]
```

## 5. Rancangan Halaman per Layar

| Halaman | Tujuan | Elemen utama | Interaksi kunci |
| --- | --- | --- | --- |
| **Landing** | Memperkenalkan konsep & ajakan daftar | Hero + tagline, dua kartu pilar (Akademik & Komunitas), cuplikan feed & statistik generik, CTA "Mulai Berjuang" | Daftar / Login; use-case guest boleh lihat bank soal terbatas |
| **Auth** | Masuk & daftar | Form email/username/password, validasi inline, tautan lupa password, pesan verifikasi | Submit → session + redirect ke Beranda |
| **Beranda (Feed)** | Jantung komunitas | Tab `Mengikuti` / `Untuk Kamu`, komposer 1 baris, daftar `PostCard`, rail kanan (progres & saran follow) | Like, komentar, bookmark, buka detail, laporkan |
| **Detail Post** | Diskusi mendalam | Post utama + utas komentar/balasan + input balasan | Balas, like, bookmark, blokir/mute |
| **Jelajahi / Hashtag** | Temukan topik & teman | Kolom pencarian, daftar hashtag aktif, tab `Postingan` / `Pengguna` | Klik hashtag, follow pengguna |
| **Bank Soal** | Memilih latihan | Tab TWK/TIU/TKP, chip materi, filter kesulitan & status, pencarian, daftar ringkas soal/favorit | Mulai sesi latihan, tandai favorit |
| **Sesi Latihan** | Berlatih + belajar | Header nomor `3/10` + progress bar, `QuestionCard`, tombol Sebelumnya/Selanjutnya, panel pembahasan (mode latihan) atau hasil di akhir (mode kuiz) | Jawab, tandai, lihat pembahasan, selesai |
| **Daftar Tryout** | Pilih simulasi | Kartu paket: jumlah soal, durasi, profil penilaian/ambang batas, status sudah dikerjakan & skor terbaik | Mulai tryout |
| **Halaman Tryout (Ujian)** | Simulasi CAT | Sticky header: judul, `TimerPill`, tombol "Selesai & Kumpulkan"; area soal; panel navigasi nomor (grid 5×n) dengan legenda warna: belum dijawab / dijawab / ragu-ragu | Pilih jawaban (autosave), tandai ragu-ragu, pindah nomor, submit dengan konfirmasi |
| **Hasil Tryout** | Evaluasi | Skor total besar, kartu TWK/TIU/TKP + ambang batas, ringkasan benar/salah/kosong & waktu, tombol "Bahas Semua Soal" | Lihat pembahasan, ulangi |
| **Dashboard** | Motivasi & arah belajar | Kartu ringkasan (soal dikerjakan, akurasi, nilai terakhir, streak), statistik per subtes, grafik nilai (V2), target belajar, aktivitas komunitas, rekomendasi latihan | Klik rekomendasi → latihan; atur target |
| **Profil Komunitas** | Identitas & jejak | Avatar, nama, `@username`, bio, statistik follow/post, tab `Postingan` / `Komentar` / `Tersimpan` (bookmark, V2) | Follow/unfollow, block/mute/report, edit profil (own) |
| **Notifikasi** | Kesempatan balas | Tab `Semua` / `Belum dibaca`, item dengan avatar aktor + ringkasan aksi + waktu relatif, tombol "Tandai semua dibaca" | Klik item → post/komentar/profil |
| **Pengaturan Akun** | Kontrol akun & privasi | Ubah profil, ganti password, preferensi notifikasi, keamanan session, kebijakan privasi | Simpan / cabut session |
| **Admin Dashboard** | Kelola platform | Sidebar admin: Ringkasan, Pengguna, Kategori & Materi, Soal & Pembahasan, Tryout & Profil Penilaian, Laporan/Moderasi, Pengumuman, Audit Log | Filter, tinjau, tindakan dengan konfirmasi + alasan wajib |

### 5.1 Detail Penting: Status Soal di Tryout
- Belum dijawab: border `border.default`, angka abu.
- Dijawab: background `brand.primarySoft`, angka `brand.primary`.
- Ragu-ragu: background `feedback.warningSoft`, ikon bendera kecil; tetap dihitung jika ada jawaban.
- Soal aktif: ring 2 px `ink.900`.

### 5.2 Detail Penting: Komposer & Feed
- Hitung karakter real-time (`420/500`) dengan peringatan di ≥ 450.
- Pratinjau gambar dengan tombol hapus; unggah progres tampil sebelum post dipublikasikan.
- Feed memakai cursor pagination & skeleton loading (3 kartu) tanpa layout shift.
- Konten dari akun yang diblokir/mute tidak muncul; konten yang dihapus menampilkan placeholder *"Postingan tidak tersedia"*.

## 6. Responsivitas & Aksesibilitas

| Breakpoint | Perilaku |
| --- | --- |
| < 640 px | 1 kolom, bottom nav, header ringkas, grid gambar 2 kolom, panel nomor tryout berupa bottom sheet |
| 640–1023 px | 1 kolom konten + rail kanan disembunyikan, sidebar menjadi drawer |
| ≥ 1024 px | 3 kolom desktop; halaman ujian 2 kolom (soal + panel nomor) |
| ≥ 1440 px | Konten utama tetap dibatasi 680 px agar baris teks nyaman dibaca |

Aksesibilitas: semantik HTML (`nav`, `main`, `article`, `button` bukan `div` klikabel), `aria-live` untuk timer & notifikasi, fokus terlihat, navigasi keyboard penuh di halaman tryout, `prefers-reduced-motion` dihormati, alt text wajib untuk gambar postingan.

## 7. Dark Mode

Token dark mode didefinisikan di §2.2 dan diterapkan lewat `data-theme="dark"` pada `<html>`. MVP menggunakan tema terang; sakelar tema & persistensi preferensi diaktifkan di **V2**. Seluruh komponen wajib memakai token CSS agar tidak perlu refactor saat dark mode aktif.

## 7.1 Pengiriman Aset Ringan (Tanpa Pengurangan Desain)

Seluruh palet, tipografi, layout, komponen, responsivitas, dan dekorasi di dokumen ini **tetap diterapkan 100%**. Yang dioptimasi hanyalah *cara aset dikirim* agar VPS 1 vCPU/1 GB tetap responsif:

| Aspek | Optimasi | Dampak ke desain |
| --- | --- | --- |
| Font | Self-host **woff2 subset** (Latin + Latin-ext) untuk Plus Jakarta Sans (400/600/700/800) & JetBrains Mono (500/700), `font-display: swap` | Identitas tipografi identik, tanpa request CDN |
| Ikon | Lucide diimpor per ikon (tree-shaken), stroke 1.75 px | Ikon & ukuran identik |
| Animasi | CSS transition/transform saja; **tanpa library animasi**; hormati `prefers-reduced-motion` | Interaksi tetap halus & konsisten |
| Gambar postingan | `sharp` → **1 varian WebP** (maks 1080 px, q75, ≤ 5 MB asli, 4 gambar/post), ditampilkan responsif via CSS `object-fit` | Grid 1–4 gambar & kualitas visual tetap sesuai §5.2 |
| JavaScript | **Server Components sebagai default**; `'use client'` hanya pada komposer, aksi like/komentar, timer & grid tryout, SSE listener, dan modal | Tampilan & interaksi identik, initial JS ≤ 130 KB gzip |
| CSS | Tailwind v4 + token CSS variable, utility yang dipakai saja (auto-purge) | Design system utuh |

**Larangan:** mengurangi palet, menghapus komponen, menyederhanakan layout 3 kolom/bottom nav, menurunkan target aksesibilitas, atau mengganti font demi menghemat resource.

## 7.2 Adaptasi Android APK (Capacitor WebView)

Tampilan di APK **identik dengan versi Web mobile** (satu codebase), dengan penyesuaian native ringan:
- `viewport-fit=cover` + `padding-bottom: max(12px, env(safe-area-inset-bottom))` pada bottom nav agar tidak tertutup gestur Android.
- Status bar mengikuti `surface.paper` (`#FAF8F5`), ikon gelap; diaktifkan lewat `@capacitor/status-bar` saat runtime Android.
- Tombol **Back Android**: jika modal/tryout terbuka → tutup/konfirmasi; jika di tab selain Beranda → kembali ke Beranda; di Beranda → biarkan sistem keluar.
- Tidak ada halaman native terpisah; seluruh interaksi (termasuk SSE notifikasi & upload gambar) memakai endpoint `/api/v1/*` yang sama dengan Web.
- Target layar 360–412 px (umum Android), font & target sentuh ≥ 44 px tetap sesuai §6.

## 8. Aset & Referensi Desain

- Ikon: Lucide Icons (`lucide-react`).
- Font: Plus Jakarta Sans & JetBrains Mono (self-host via `next/font/local`).
- Ilustrasi/empty state: SVG buatan sendiri dengan palet di atas; tidak memakai aset pihak lain tanpa lisensi.
- Referensi konsep (bukan untuk disalin): kesederhanaan feed Threads, kejelasan navigasi nomor pada antarmuka CAT, dan keterbacaan kartu soal pada platform latihan modern.

# DEPLOY — Panduan Deploy nasibWNI (VPS + Web + APK)

Target: **1 vCPU / 2 GB RAM / 30–40 GB NVMe**, Ubuntu 24.04 LTS. Stack: Go API + Worker + Next.js + PostgreSQL + Redis + Caddy.

## 1. Checklist
- [ ] VPS + domain, DNS A/AAAA → IP VPS
- [ ] User sudo non-root + SSH key; password/root login dimatikan
- [ ] Repo `nasibWNI` di-push ke GitHub (branch `main`)
- [ ] Setup VPS sekali (`deploy/setup-vps.sh`)
- [ ] Isi `.env` di root `/opt/nasibwni` (secret asli, chmod 600)
- [ ] Deploy via SSH (`deploy/deploy-vps.ps1` / `.sh`)
- [ ] Cek `/api/v1/health`, login Super Admin, ganti password
- [ ] Verifikasi regulasi SKD resmi & ganti soal contoh dengan bank soal terkurasi
- [ ] Uji restore backup
- [ ] Isi GitHub Secrets & build APK

## 2. Setup VPS Sekali
```powershell
.\deploy\deploy-vps.ps1 -SetupOnly -VpsHost <IP_VPS> -VpsUser deploy
```
Skrip memasang Docker + Compose, UFW (22/80/443), fail2ban, `zstd`, `postgresql-client`, membuat `/opt/nasibwni` & `/var/backups/nasibwni`, serta timer backup harian 02:00 WIB.

## 3. Isi `.env` Produksi (di VPS)
```bash
cd /opt/nasibwni
cp deploy/.env.prod.example .env
chmod 600 .env
nano .env
```
Wajib diganti: `APP_DOMAIN`, `APP_URL=https://<APP_DOMAIN>`, `POSTGRES_PASSWORD` (`openssl rand -base64 24`), `AUTH_SECRET` (`openssl rand -base64 32` atau `JWT_SECRET`), `SEED_ADMIN_*`, `SMTP_*`. Opsional: `RCLONE_REMOTE` untuk backup offsite, dan **OAuth Google/Discord/Facebook** (`GOOGLE_CLIENT_ID/SECRET`, `DISCORD_CLIENT_ID/SECRET`, `FACEBOOK_CLIENT_ID/SECRET`).

**Redirect URI yang didaftarkan di console OAuth (Gmail Cloud Console, Discord Developer Portal, Meta for Developers):**
```text
https://<APP_DOMAIN>/api/v1/auth/oauth/google/callback
https://<APP_DOMAIN>/api/v1/auth/oauth/discord/callback
https://<APP_DOMAIN>/api/v1/auth/oauth/facebook/callback
```
Tombol OAuth otomatis muncul di halaman login/register hanya untuk provider yang Client ID + Secret-nya diisi (`GET /api/v1/auth/oauth/providers`).

> Root `.env` dibaca oleh `docker-compose.yml` (mengisi `POSTGRES_PASSWORD`, `APP_DOMAIN`, dan env `api`/`worker`/`web`).

## 4. Deploy via SSH
```powershell
git init -b main; git add .; git commit -m "chore: nasibWNI siap deploy"
git remote add origin https://github.com/<USER>/nasibWNI.git; git push -u origin main

.\deploy\deploy-vps.ps1 -VpsHost <IP_VPS> -VpsUser deploy `
  -RepoUrl https://github.com/<USER>/nasibWNI.git `
  -SshKey "$env:USERPROFILE\.ssh\id_ed25519"
```
Linux/macOS: `./deploy/deploy-vps.sh --host <IP> --user deploy --repo <URL> --key ~/.ssh/id_ed25519`

Skrip melakukan: clone/pull ke `/opt/nasibwni` → cek `.env` → `docker compose up -d --build` → tunggu PostgreSQL → `docker compose exec -T postgres sh /migrations/run.sh` → `docker compose exec -T api /usr/local/bin/seed` → smoke test `/api/v1/health` → `docker compose ps`.

### Seed & Mengisi Bank Soal (legal, tanpa scraping)
`api /usr/local/bin/seed` membuat: Super Admin dari `.env`, 3 kategori + 27 materi, 1 `scoring_profiles` baseline 2026 (**perlu verifikasi resmi**), 12 soal contoh orisinal ber-5 opsi nyata & 1 tryout contoh.

Tiga jalur menambah soal **tanpa menyalin bank soal berhak cipta orang lain**:
1. **Panel Admin → Soal**: form tambah/edit/hapus + tombol **"Generate 20 Soal TIU Orisinal"** (`POST /api/v1/admin/questions/generate`) yang membuat soal deret, diskon, laju, dan analogi dari pola matematika/logika dengan opsi unik.
2. **Importer berlisensi**: siapkan JSON array berisi soal yang Anda tulis sendiri / milik hak cipta Anda / berlisensi CC-BY, lalu:
   ```bash
   docker compose exec -T api /usr/local/bin/import-questions \
     -file /migrations/soal-saya.json \
     -source "Orisinal pemilik proyek / CC-BY 4.0" [-publish]
   ```
   Format tiap item: `{"categoryCode":"TWK","topicSlug":"twk-pancasila","difficulty":"SEDANG","stem":"...","options":[{"key":"A","text":"..."},...5],"correctKey":"B","explanation":"..."}`. Importer memvalidasi 5 opsi, menduplikasi berdasar `stem`, mencatat `reference_note`, dan menyimpan berstatus `REVIEW` (atau `PUBLISHED` bila `-publish`).
3. **Riset kisi-kisi publik**: gunakan kisi-kisi resmi BKN/PANRB sebagai acuan materi & fakta umum, lalu **tulis ulang dengan kalimat sendiri** beserta pembahasan orisinal.

> Dilarang mengambil/menyalin soal dari situs bimbel, PDF berbayar, atau bank soal pihak lain tanpa izin/lisensi.

### Integration/E2E smoke test
Setelah stack berjalan: `.\deploy\smoke-test.ps1 -Api 'http://127.0.0.1:8081'` (atau URL produksi) — menguji auth, CRUD postingan/komentar, generator & kategori, tryout + autosave + submit, preferensi notifikasi, pengumuman, dashboard & audit log.

## 5. Operasional & Restore
```bash
cd /opt/nasibwni
curl -fsS https://<APP_DOMAIN>/api/v1/health
docker compose ps
docker compose logs -f --tail=100 api web worker
docker compose restart web
# Rollback: git checkout <SHA> lalu docker compose up -d --build

# Restore drill (ke database uji, bukan produksi)
zstd -dc /var/backups/nasibwni/<FILE>.sql.zst | \
  docker compose exec -T postgres pg_restore -U nasibwni -d nasibwni_restore_test --clean --if-exists
```

## 6. Build APK via GitHub Actions
Isi **Settings → Secrets and variables → Actions**:

| Secret | Untuk | Catatan |
| --- | --- | --- |
| `APP_URL` | `apk.yml` | `https://<APP_DOMAIN>` (di-inline ke `capacitor.config.json`) |
| `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD` | release APK | `base64 -w0 keystore.jks` dari `keytool -genkey ...` |
| `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY`, `VPS_PORT` | `deploy-vps.yml` | Deploy ulang otomatis via SSH |

Jalankan **Actions → Build APK nasibWNI → Run workflow** (`debug`/`release`) atau push tag `v0.1.0` untuk draft Release. Lokal: `cd frontend && npm run android:apk:debug` (butuh JDK 17 + Android SDK 35).

APK memuat `APP_URL` HTTPS produksi → **Web harus aktif lebih dulu**; update UI cukup deploy Web tanpa rebuild APK.

## 7. Troubleshooting
| Gejala | Solusi |
| --- | --- |
| SSL Caddy gagal | Cek DNS & UFW 80/443, `docker compose logs caddy` |
| `/api/v1/health` 503 | `docker compose logs api postgres`, cek `POSTGRES_PASSWORD` & `DATABASE_URL` |
| Login gagal | `AUTH_SECRET` / `APP_URL` tidak cocok; butuh HTTPS untuk cookie `Secure` |
| Email tidak sampai | Isi `SMTP_*`, cek log worker `[SEND_EMAIL]`, SPF/DKIM |
| APK blank | `APP_URL` bukan HTTPS produksi; `npm run android:sync` ulang |
| OOM | Turunkan `NODE_OPTIONS=--max-old-space-size=256`, Redis `maxmemory=64mb` |

#!/usr/bin/env bash
# nasibWNI — Setup awal VPS Ubuntu 24.04 (dijalankan SEKALI di VPS oleh user sudo)
# Usage: bash setup-vps.sh
set -euo pipefail

APP_DIR="/opt/nasibwni"
BACKUP_DIR="/var/backups/nasibwni"

echo "==> [1/6] Update paket & install dependensi dasar"
sudo apt-get update -y
sudo apt-get install -y ca-certificates curl gnupg git jq zstd ufw fail2ban postgresql-client

echo "==> [2/6] Install Docker + Compose plugin"
if ! command -v docker >/dev/null 2>&1; then
  curl -fsSL https://get.docker.com | sudo sh
fi
sudo usermod -aG docker "$USER" || true
sudo systemctl enable --now docker

echo "==> [3/6] Hardening firewall & SSH"
sudo ufw allow OpenSSH || true
sudo ufw allow 80/tcp || true
sudo ufw allow 443/tcp || true
sudo ufw --force enable
sudo systemctl enable --now fail2ban

echo "==> [4/6] Siapkan direktori aplikasi & backup"
sudo mkdir -p "$APP_DIR" "$BACKUP_DIR"
sudo chown -R "$USER:$USER" "$APP_DIR"
sudo chown -R "$USER:$USER" "$BACKUP_DIR"

echo "==> [5/6] Pasang timer backup harian (pg_dump | zstd, retensi 30 hari)"
sudo tee /usr/local/bin/nasibwni-backup.sh >/dev/null <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
STAMP="$(date +%Y%m%d-%H%M%S)"
OUT="/var/backups/nasibwni/nasibwni-${STAMP}.sql.zst"
cd /opt/nasibwni
docker compose exec -T postgres pg_dump -U nasibwni -d nasibwni -Fc | zstd -q -19 > "$OUT"
chmod 600 "$OUT"
find /var/backups/nasibwni -name 'nasibwni-*.sql.zst' -mtime +30 -delete
# Opsional: jika RCLONE_REMOTE diset di .env, unggah ke offsite
set -a; source /opt/nasibwni/.env 2>/dev/null || true; set +a
if [ -n "${RCLONE_REMOTE:-}" ] && command -v rclone >/dev/null 2>&1; then
  rclone copyto "$OUT" "${RCLONE_REMOTE}/$(basename "$OUT")"
fi
echo "[backup] $OUT selesai"
EOF
sudo chmod +x /usr/local/bin/nasibwni-backup.sh

sudo tee /etc/systemd/system/nasibwni-backup.service >/dev/null <<'EOF'
[Unit]
Description=nasibWNI database backup (pg_dump + zstd)
[Service]
Type=oneshot
ExecStart=/usr/local/bin/nasibwni-backup.sh
EOF

sudo tee /etc/systemd/system/nasibwni-backup.timer >/dev/null <<'EOF'
[Unit]
Description=Backup harian nasibWNI pukul 02:00 WIB
[Timer]
OnCalendar=*-*-* 02:00:00
Persistent=true
[Install]
WantedBy=timers.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable --now nasibwni-backup.timer

echo "==> [6/6] Selesai"
echo "Langkah berikutnya:"
echo "  1. Pastikan DNS A/AAAA ${APP_DOMAIN:-domain-anda} mengarah ke IP VPS ini"
echo "  2. Salin .env produksi:  cp /opt/nasibwni/deploy/.env.prod.example /opt/nasibwni/.env"
echo "  3. Isi semua secret di /opt/nasibwni/.env (chmod 600)"
echo "  4. Jalankan deploy dari lokal:  ./deploy/deploy-vps.ps1 -VpsHost <IP> -VpsUser <user> -RepoUrl <git-url>"
echo "  Catatan: logout/login ulang agar grup 'docker' aktif untuk user saat ini."

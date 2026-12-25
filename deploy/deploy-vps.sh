#!/usr/bin/env bash
# nasibWNI — Deploy ke VPS via SSH (Linux/macOS)
set -euo pipefail

HOST="" USER="" REPO="" KEY="" PORT="22" BRANCH="main" SETUP_ONLY=0 SKIP_SEED=0 DRY_RUN=0
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

while [ $# -gt 0 ]; do
  case "$1" in
    --host) HOST="$2"; shift 2 ;;
    --user) USER="$2"; shift 2 ;;
    --repo) REPO="$2"; shift 2 ;;
    --key) KEY="$2"; shift 2 ;;
    --port) PORT="$2"; shift 2 ;;
    --branch) BRANCH="$2"; shift 2 ;;
    --setup-only) SETUP_ONLY=1; shift ;;
    --skip-seed) SKIP_SEED=1; shift ;;
    --dry-run) DRY_RUN=1; shift ;;
    *) echo "Argumen tidak dikenal: $1"; exit 1 ;;
  esac
done

[ -n "$HOST" ] && [ -n "$USER" ] || { echo "--host dan --user wajib diisi"; exit 1; }
KEY_ARGS=()
if [ -n "$KEY" ]; then KEY_ARGS=(-i "$KEY"); fi
TARGET="${USER}@${HOST}"

remote() {
  if [ "$DRY_RUN" -eq 1 ]; then echo "[DRY-RUN] ssh $TARGET '$1'"; return; fi
  echo "==> ssh $TARGET '$1'"
  ssh "${KEY_ARGS[@]}" -p "$PORT" -o StrictHostKeyChecking=accept-new "$TARGET" "$1"
}

if [ "$SETUP_ONLY" -eq 1 ]; then
  if [ "$DRY_RUN" -eq 0 ]; then
    scp "${KEY_ARGS[@]}" -P "$PORT" "$SCRIPT_DIR/setup-vps.sh" "${TARGET}:/tmp/nasibwni-setup.sh"
  fi
  remote 'sudo bash /tmp/nasibwni-setup.sh && rm -f /tmp/nasibwni-setup.sh'
  exit 0
fi

[ -n "$REPO" ] || { echo "--repo wajib diisi"; exit 1; }

remote "sudo mkdir -p /opt/nasibwni && sudo chown -R ${USER}:${USER} /opt/nasibwni"
remote "cd /opt/nasibwni && (test -d .git || git clone -b ${BRANCH} '${REPO}' .) && git fetch origin && git checkout ${BRANCH} && git pull --ff-only origin ${BRANCH}"

remote 'cd /opt/nasibwni
if [ ! -f .env ]; then
  cp deploy/.env.prod.example .env && chmod 600 .env
  echo "ERROR: .env baru dibuat dari template. Isi secret di VPS lalu deploy ulang."
  exit 42
fi
chmod 600 .env'

remote 'cd /opt/nasibwni && docker compose -f docker-compose.yml up -d --build'
remote 'cd /opt/nasibwni && for i in $(seq 1 30); do docker compose exec -T postgres pg_isready -U nasibwni -d nasibwni && break; sleep 2; done'
remote 'cd /opt/nasibwni && docker compose exec -T postgres sh /migrations/run.sh'
if [ "$SKIP_SEED" -eq 0 ]; then
  remote 'cd /opt/nasibwni && docker compose exec -T api /usr/local/bin/seed'
fi
remote 'cd /opt/nasibwni && docker compose exec -T api wget -qO- http://127.0.0.1:8080/api/v1/health'
remote 'cd /opt/nasibwni && docker compose ps'
echo 'Deploy selesai. Buka https://APP_DOMAIN/api/v1/health'

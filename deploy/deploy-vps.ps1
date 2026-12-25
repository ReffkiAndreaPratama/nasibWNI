<#
nasibWNI — Deploy ke VPS via SSH (Windows PowerShell)
Arsitektur: Go API + Worker + Next.js + PostgreSQL + Redis + Caddy (root docker-compose.yml)

Contoh:
  .\deploy\deploy-vps.ps1 -SetupOnly -VpsHost 203.0.113.10 -VpsUser deploy
  .\deploy\deploy-vps.ps1 -VpsHost 203.0.113.10 -VpsUser deploy -RepoUrl https://github.com/USER/nasibWNI.git
#>
param(
  [Parameter(Mandatory = $true)][string]$VpsHost,
  [Parameter(Mandatory = $true)][string]$VpsUser,
  [string]$RepoUrl = '',
  [string]$SshKey = '',
  [int]$Port = 22,
  [string]$Branch = 'main',
  [switch]$SetupOnly,
  [switch]$SkipSeed,
  [switch]$DryRun
)

$ErrorActionPreference = 'Stop'
$scriptDir = $PSScriptRoot
$keyArgs = @()
if ($SshKey) { $keyArgs = @('-i', $SshKey) }
$target = "$VpsUser@$VpsHost"

function Invoke-Remote([string]$Command) {
  if ($DryRun) { Write-Host "[DRY-RUN] ssh $target '$Command'"; return }
  Write-Host "==> ssh $target '$Command'"
  & ssh @keyArgs -p $Port -o 'StrictHostKeyChecking=accept-new' $target $Command
  if ($LASTEXITCODE -ne 0) { throw "Gagal menjalankan perintah jarak jauh (exit $LASTEXITCODE)." }
}

function Send-File([string]$Local, [string]$Remote) {
  if ($DryRun) { Write-Host "[DRY-RUN] scp $Local -> ${target}:$Remote"; return }
  Write-Host "==> scp $Local -> ${target}:$Remote"
  & scp @keyArgs -P $Port $Local "${target}:$Remote"
  if ($LASTEXITCODE -ne 0) { throw "Gagal mengunggah $Local (exit $LASTEXITCODE)." }
}

if ($SetupOnly) {
  Send-File (Join-Path $scriptDir 'setup-vps.sh') '/tmp/nasibwni-setup.sh'
  Invoke-Remote 'sudo bash /tmp/nasibwni-setup.sh && rm -f /tmp/nasibwni-setup.sh'
  Write-Host 'Setup VPS selesai.'
  exit 0
}

if (-not $RepoUrl) { throw '-RepoUrl wajib diisi (URL repo Git nasibWNI).' }

Invoke-Remote "sudo mkdir -p /opt/nasibwni && sudo chown -R $VpsUser`:$VpsUser /opt/nasibwni"
Invoke-Remote "cd /opt/nasibwni && (test -d .git || git clone -b $Branch '$RepoUrl' .) && git fetch origin && git checkout $Branch && git pull --ff-only origin $Branch"

$checkEnv = @'
cd /opt/nasibwni
if [ ! -f .env ]; then
  cp deploy/.env.prod.example .env
  chmod 600 .env
  echo "ERROR: .env baru dibuat dari template. Isi POSTGRES_PASSWORD, APP_URL, APP_DOMAIN, SMTP_*, SEED_ADMIN_* di VPS lalu deploy ulang."
  exit 42
fi
chmod 600 .env
'@
Invoke-Remote $checkEnv

Invoke-Remote 'cd /opt/nasibwni && docker compose -f docker-compose.yml up -d --build'
Invoke-Remote 'cd /opt/nasibwni && for i in $(seq 1 30); do docker compose exec -T postgres pg_isready -U nasibwni -d nasibwni && break; sleep 2; done'
Invoke-Remote 'cd /opt/nasibwni && docker compose exec -T postgres sh /migrations/run.sh'
if (-not $SkipSeed) {
  Invoke-Remote 'cd /opt/nasibwni && docker compose exec -T api /usr/local/bin/seed'
}
Invoke-Remote 'cd /opt/nasibwni && docker compose exec -T api wget -qO- http://127.0.0.1:8080/api/v1/health'
Invoke-Remote 'cd /opt/nasibwni && docker compose ps'

Write-Host 'Deploy selesai. Cek https://APP_DOMAIN/api/v1/health'

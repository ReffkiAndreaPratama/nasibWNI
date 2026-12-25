<#
nasibWNI — Jalankan stack lokal (Windows) tanpa Docker:
PostgreSQL portable + Redis portable + Go API + Go Worker + Next.js + Seed.

Contoh (setelah ekstrak PostgreSQL 16 & Redis ke folder temp):
  .\deploy\local-run.ps1 `
    -PgBin 'C:\Users\tama\AppData\Local\Temp\opencode\pg\pgsql\bin' `
    -RedisExe 'C:\Users\tama\AppData\Local\Temp\opencode\redis\redis-server.exe' `
    -PgData 'C:\Users\tama\AppData\Local\Temp\opencode\pgdata'
#>
param(
  [Parameter(Mandatory = $true)][string]$PgBin,
  [Parameter(Mandatory = $true)][string]$RedisExe,
  [string]$PgData = 'C:\Users\tama\AppData\Local\Temp\opencode\pgdata',
  [string]$PgPort = '5432',
  [string]$RedisPort = '6379',
  [string]$ApiPort = '8081',
  [string]$WebPort = '3000',
  [switch]$SkipSeed,
  [switch]$Stop
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$psql = Join-Path $PgBin 'psql.exe'
$initdb = Join-Path $PgBin 'initdb.exe'
$pgctl = Join-Path $PgBin 'pg_ctl.exe'
$go = (Get-Command go -ErrorAction SilentlyContinue).Source
if (-not $go) { $go = 'C:\Users\tama\AppData\Local\Temp\opencode\go\go\bin\go.exe' }

$env:DATABASE_URL = "postgres://nasibwni@127.0.0.1:$PgPort/nasibwni?sslmode=disable"
$env:REDIS_URL = "redis://127.0.0.1:$RedisPort/0"
# Secret dev lokal: ambil dari env bila diset, selain itu buat acak per sesi (tidak pernah di-commit).
if (-not $env:JWT_SECRET) {
  $bytes = New-Object byte[] 32; [Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
  $env:JWT_SECRET = [Convert]::ToBase64String($bytes)
}
$env:AUTH_SECRET = $env:JWT_SECRET
$env:APP_URL = "http://127.0.0.1:$ApiPort"
$env:PORT = $ApiPort
$env:CORS_ORIGINS = "http://localhost:$WebPort,http://127.0.0.1:$WebPort"
$env:SEED_ADMIN_EMAIL = 'admin@nasibwni.local'
$env:SEED_ADMIN_USERNAME = 'admin_nasibwni'
if (-not $env:SEED_ADMIN_PASSWORD) { $env:SEED_ADMIN_PASSWORD = 'NasibWNI!' + [Guid]::NewGuid().ToString('N').Substring(0, 12) }
$env:UPLOAD_DIR = Join-Path $root 'frontend\uploads'

if ($Stop) {
  & $pgctl -D $PgData stop -m fast
  & (Join-Path (Split-Path $RedisExe) 'redis-cli.exe') -p $RedisPort shutdown nosave
  return
}

# 1. PostgreSQL cluster lokal (trust auth agar mudah development)
if (-not (Test-Path (Join-Path $PgData 'PG_VERSION'))) {
  & $initdb -D $PgData -U nasibwni --auth=trust --encoding=UTF8
}
$pgReady = & (Join-Path $PgBin 'pg_isready.exe') -h 127.0.0.1 -p $PgPort 2>$null
if ($LASTEXITCODE -ne 0) {
  & $pgctl -D $PgData -o "-p $PgPort -h 127.0.0.1" -l (Join-Path $PgData 'postgres.log') start
} else { 'PostgreSQL: sudah berjalan' }
$dbRaw = (& $psql -h 127.0.0.1 -p $PgPort -U nasibwni -d postgres -tAc "SELECT 1 FROM pg_database WHERE datname='nasibwni'" 2>$null | Select-Object -First 1)
$dbExists = [string]$dbRaw
if ($dbExists -ne '1') {
  & $psql -h 127.0.0.1 -p $PgPort -U nasibwni -d postgres -c 'CREATE DATABASE nasibwni;'
}

# 2. Migrasi idempoten
& $psql -h 127.0.0.1 -p $PgPort -U nasibwni -d nasibwni -c 'CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz DEFAULT now());'
Get-ChildItem (Join-Path $root 'backend\migrations\*.up.sql') | Sort-Object Name | ForEach-Object {
  $ver = $_.BaseName
  $appliedRaw = (& $psql -h 127.0.0.1 -p $PgPort -U nasibwni -d nasibwni -tAc "SELECT 1 FROM schema_migrations WHERE version='$ver'" 2>$null | Select-Object -First 1)
  $applied = [string]$appliedRaw
  if ($applied -ne '1') {
    Write-Host "==> migrasi $ver"
    & $psql -h 127.0.0.1 -p $PgPort -U nasibwni -d nasibwni -v ON_ERROR_STOP=1 -f $_.FullName
    & $psql -h 127.0.0.1 -p $PgPort -U nasibwni -d nasibwni -c "INSERT INTO schema_migrations(version) VALUES ('$ver');"
  }
}

# 3. Redis
$redisCli = Join-Path (Split-Path $RedisExe) 'redis-cli.exe'
$ping = (& $redisCli -p $RedisPort ping 2>$null | Select-Object -First 1).Trim()
if ($ping -ne 'PONG') {
  Start-Process -FilePath $RedisExe -ArgumentList "--port $RedisPort --maxmemory 128mb --appendonly no" -WindowStyle Hidden
  Start-Sleep -Seconds 2
  "Redis: $(& $redisCli -p $RedisPort ping 2>$null)"
} else { 'Redis: PONG (sudah berjalan)' }

# 4. Seed
if (-not $SkipSeed) {
  Push-Location (Join-Path $root 'backend'); try { & $go run ./cmd/seed } finally { Pop-Location }
}

Write-Host "DB + Redis siap. Menjalankan Go API :$ApiPort, Go Worker, dan Next.js :$WebPort ..."
Push-Location (Join-Path $root 'backend')
Start-Process -FilePath $go -ArgumentList 'run ./cmd/api' -WindowStyle Hidden
Start-Process -FilePath $go -ArgumentList 'run ./cmd/worker' -WindowStyle Hidden
Pop-Location

Push-Location (Join-Path $root 'frontend')
$env:NEXT_PUBLIC_API_URL = "http://127.0.0.1:$ApiPort"
Start-Process -FilePath 'node' -ArgumentList "node_modules\next\dist\bin\next start -H 127.0.0.1 -p $WebPort" -WindowStyle Hidden
Pop-Location

Start-Sleep -Seconds 8
"API health: $(curl.exe -s http://127.0.0.1:$ApiPort/api/v1/health)"
"Web home:   $(curl.exe -s -o NUL -w '%{http_code}' http://127.0.0.1:$WebPort/)"
"Login:      http://127.0.0.1:$WebPort/login  (admin@nasibwni.local / $env:SEED_ADMIN_PASSWORD) — set SEED_ADMIN_PASSWORD via env untuk password tetap"

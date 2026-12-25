#!/bin/sh
# Runner migrasi idempoten tanpa binary tambahan (dijalankan di container postgres)
set -eu
psql -U nasibwni -d nasibwni -c "CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz DEFAULT now());"
for f in $(ls /migrations/*.up.sql | sort); do
  ver=$(basename "$f" .up.sql)
  if psql -U nasibwni -d nasibwni -tAc "SELECT 1 FROM schema_migrations WHERE version='$ver'" | grep -q 1; then
    echo "[migrate] skip $ver"
    continue
  fi
  echo "[migrate] apply $ver"
  psql -U nasibwni -d nasibwni -v ON_ERROR_STOP=1 -f "$f"
  psql -U nasibwni -d nasibwni -c "INSERT INTO schema_migrations(version) VALUES ('$ver');"
done

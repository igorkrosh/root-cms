#!/usr/bin/env bash
# Dumps the database through docker compose into infrastructure/db/backups/.
# The dump is custom-format; restore it with restore.sh.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../../.."

BACKUPS_DIR=infrastructure/db/backups
mkdir -p "$BACKUPS_DIR"

dump="$BACKUPS_DIR/$(date -u +%Y%m%dT%H%M%SZ).dump"
partial="${dump}.part"
trap 'rm -f "$partial"' EXIT

# POSTGRES_USER/POSTGRES_DB are set inside the db container by compose.
docker compose exec -T db sh -c 'pg_dump -Fc -U "$POSTGRES_USER" -d "$POSTGRES_DB"' >"$partial"
mv "$partial" "$dump"

echo "backup written: $dump"

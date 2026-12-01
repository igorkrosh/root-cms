#!/usr/bin/env bash
# Restores a dump through docker compose. Destructive: existing objects are
# dropped first. Usage: restore.sh <dump> [--yes]
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../../.."

dump="${1:-}"
if [ -z "$dump" ] || [ ! -f "$dump" ]; then
	echo "usage: $0 infrastructure/db/backups/<dump> [--yes]" >&2
	exit 1
fi

if [ "${2:-}" != "--yes" ]; then
	read -r -p "Restore $dump over the current database? [y/N] " answer
	case "$answer" in
	y | Y | yes) ;;
	*)
		echo "aborted" >&2
		exit 1
		;;
	esac
fi

docker compose exec -T db sh -c 'pg_restore --clean --if-exists --single-transaction --no-owner -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <"$dump"

echo "restored: $dump"

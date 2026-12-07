#!/usr/bin/env bash
# Checks the local CA intermediate and every leaf certificate against the host
# clock; `rotate` reissues them. The root is kept, so the host trust store does
# not change and trust-caddy-ca.sh does not have to run again.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../../.."

SERVICE=caddy
CA_DIR=/data/caddy/pki/authorities/local
CERTS_DIR=/data/caddy/certificates/local

usage() {
	echo "usage: $0 [check|rotate]" >&2
	exit 2
}

command -v openssl >/dev/null 2>&1 || {
	echo "openssl is required" >&2
	exit 1
}

if [ -z "$(docker compose ps --status running --format '{{.Name}}' "$SERVICE")" ]; then
	echo "Service $SERVICE is not running: docker compose up -d $SERVICE" >&2
	exit 1
fi

# "Dec  7 15:54:22 2026 GMT" → epoch seconds; GNU date, then BSD date.
to_epoch() {
	if date -d "$1" +%s >/dev/null 2>&1; then
		date -d "$1" +%s
	else
		date -j -f "%b %d %H:%M:%S %Y %Z" "$1" +%s
	fi
}

cert_date() { # <path in container> <startdate|enddate>
	docker compose exec -T "$SERVICE" cat "$1" </dev/null |
		openssl x509 -noout "-$2" |
		sed 's/^[^=]*=//'
}

check_cert() { # <path in container>
	local path=$1 start end now

	if ! start=$(cert_date "$path" startdate); then
		echo "missing or unreadable: $path" >&2
		return 1
	fi
	end=$(cert_date "$path" enddate)
	now=$(date +%s)

	if [ "$(to_epoch "$start")" -gt "$now" ]; then
		echo "not yet valid: $path (starts $start)" >&2
		return 1
	fi
	if [ "$(to_epoch "$end")" -lt "$now" ]; then
		echo "expired: $path (ended $end)" >&2
		return 1
	fi
	echo "ok: $path"
}

check_all() {
	local status=0 path

	check_cert "$CA_DIR/root.crt" || status=1
	check_cert "$CA_DIR/intermediate.crt" || status=1
	while IFS= read -r path; do
		[ -n "$path" ] || continue
		check_cert "$path" || status=1
	done < <(docker compose exec -T "$SERVICE" find "$CERTS_DIR" -type f -name '*.crt' 2>/dev/null </dev/null | sort)

	return "$status"
}

rotate() {
	if ! check_cert "$CA_DIR/root.crt" >/dev/null; then
		echo "The root certificate is invalid; recreate the caddy_data volume and" >&2
		echo "run infrastructure/caddy/scripts/trust-caddy-ca.sh again." >&2
		return 1
	fi

	echo "Reissuing the intermediate and every leaf certificate..."
	docker compose exec -T "$SERVICE" sh -c \
		"rm -f '$CA_DIR/intermediate.crt' '$CA_DIR/intermediate.key' &&
		 find '$CERTS_DIR' -mindepth 1 -maxdepth 1 -exec rm -rf {} +" </dev/null
	docker compose restart "$SERVICE" >/dev/null

	local i
	for i in $(seq 1 30); do
		if docker compose exec -T "$SERVICE" test -f "$CA_DIR/intermediate.crt" </dev/null 2>/dev/null; then
			break
		fi
		sleep 1
	done
	# The admin certificate is issued at startup; the on-demand ones follow on
	# the first request.
	for i in $(seq 1 30); do
		if check_all >/dev/null 2>&1; then
			break
		fi
		sleep 1
	done

	check_all
}

case "${1:-check}" in
check) check_all ;;
rotate) rotate ;;
*) usage ;;
esac

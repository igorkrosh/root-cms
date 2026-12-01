#!/usr/bin/env bash
# Adds Caddy's local CA to the system store (Linux/macOS/WSL) and to the NSS
# databases of Chrome/Firefox when certutil is available.
# The caddy container must be running.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../../.."

SERVICE=caddy
REMOTE_CERT=/data/caddy/pki/authorities/local/root.crt
NICKNAME="Root CMS Caddy Local CA"
TMP_CERT="$(mktemp "${TMPDIR:-/tmp}/root-cms-caddy-ca.XXXXXX.crt")"
trap 'rm -f "$TMP_CERT"' EXIT

if [ -z "$(docker compose ps --status running --format '{{.Name}}' "$SERVICE")" ]; then
	echo "Service $SERVICE is not running: docker compose up -d $SERVICE" >&2
	exit 1
fi

docker compose cp "${SERVICE}:${REMOTE_CERT}" "$TMP_CERT"

# Chrome and Firefox do not read the system store: the CA has to be in NSS too.
nss_dbs() {
	local base
	for base in \
		"$HOME/.pki/nssdb" \
		"$HOME/.mozilla/firefox" \
		"$HOME/snap/firefox/common/.mozilla/firefox" \
		"$HOME/Library/Application Support/Firefox/Profiles"; do
		[ -d "$base" ] || continue
		# maxdepth 2: Chrome keeps its database in the directory, Firefox in a profile.
		find "$base" -maxdepth 2 -type f -name cert9.db -exec dirname {} \;
	done
}

trust_nss() {
	if ! command -v certutil >/dev/null 2>&1; then
		echo "certutil not found: Chrome and Firefox will not see the CA." >&2
		case "$(uname -s)" in
		Darwin) echo "  macOS: brew install nss" >&2 ;;
		*)
			echo "  Debian/Ubuntu: sudo apt install libnss3-tools" >&2
			echo "  Fedora: sudo dnf install nss-tools" >&2
			;;
		esac
		return
	fi

	# Chrome creates its database on first start; create it ourselves if missing.
	if [ ! -f "$HOME/.pki/nssdb/cert9.db" ]; then
		mkdir -p "$HOME/.pki/nssdb"
		certutil -d "sql:$HOME/.pki/nssdb" -N --empty-password
	fi

	local db
	while IFS= read -r db; do
		certutil -d "sql:$db" -D -n "$NICKNAME" >/dev/null 2>&1 || true
		if certutil -d "sql:$db" -A -t "C,," -n "$NICKNAME" -i "$TMP_CERT"; then
			echo "CA added to NSS: $db"
		else
			echo "Failed to update $db — close the browser and retry." >&2
		fi
	done < <(nss_dbs)
}

case "$(uname -s)" in
Darwin)
	sudo security add-trusted-cert -d -r trustRoot \
		-k /Library/Keychains/System.keychain "$TMP_CERT"
	echo "CA added to the System keychain."
	trust_nss
	;;
Linux)
	sudo install -m 0644 "$TMP_CERT" /usr/local/share/ca-certificates/root-cms-caddy.crt
	sudo update-ca-certificates
	trust_nss
	;;
*)
	echo "Unsupported OS: $(uname -s). Windows: trust-caddy-ca.ps1" >&2
	exit 1
	;;
esac

#!/usr/bin/env bash
# Maps dev hosts to 127.0.0.1 in /etc/hosts (Linux/macOS/WSL). Idempotent.
# Default hosts: APP_DOMAIN and admin.APP_DOMAIN; extra hosts come as arguments:
#   infrastructure/scripts/map-local-domain.sh site-a.localhost
set -euo pipefail

APP_DOMAIN="${APP_DOMAIN:-root-cms.localhost}"
HOSTS_FILE="${HOSTS_FILE:-/etc/hosts}"

if [ ! -f "$HOSTS_FILE" ]; then
	echo "Hosts file not found: $HOSTS_FILE" >&2
	exit 1
fi

hosts=("$APP_DOMAIN" "admin.$APP_DOMAIN")
if [ "$#" -gt 0 ]; then
	hosts+=("$@")
fi

added=0
for host in "${hosts[@]}"; do
	# Any uncommented mention of the host counts as an existing entry.
	if grep -Ev '^[[:space:]]*#' "$HOSTS_FILE" | grep -Eq "(^|[[:space:]])${host//./\\.}([[:space:]]|$)"; then
		continue
	fi

	entry="127.0.0.1 ${host}"
	if [ -w "$HOSTS_FILE" ]; then
		printf '%s\n' "$entry" >>"$HOSTS_FILE"
	else
		printf '%s\n' "$entry" | sudo tee -a "$HOSTS_FILE" >/dev/null
	fi
	echo "added to ${HOSTS_FILE}: ${entry}"
	added=$((added + 1))
done

if [ "$added" -eq 0 ]; then
	echo "hosts already mapped: ${hosts[*]}"
fi

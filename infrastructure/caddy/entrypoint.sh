#!/bin/sh
set -eu

: "${BUILD_ENV:=dev}"
: "${APP_DOMAIN:=root-cms.localhost}"

case "$BUILD_ENV" in
dev)
	CADDY_LOCAL_CERTS=local_certs
	CADDY_LOG_LEVEL=DEBUG
	STUB_TEXT="Root CMS: upstream is not available yet."
	# ACME is not used in dev; the email only keeps the Caddyfile line non-empty.
	ACME_EMAIL="${ACME_EMAIL:-admin@$APP_DOMAIN}"
	;;
prod)
	: "${ACME_EMAIL:?ACME_EMAIL is required when BUILD_ENV=prod}"
	CADDY_LOCAL_CERTS=
	CADDY_LOG_LEVEL=INFO
	STUB_TEXT="Service is temporarily unavailable."
	;;
*)
	echo "entrypoint: unknown BUILD_ENV=$BUILD_ENV (expected dev or prod)" >&2
	exit 1
	;;
esac

export APP_DOMAIN ACME_EMAIL CADDY_LOCAL_CERTS CADDY_LOG_LEVEL STUB_TEXT

exec caddy run --config /etc/caddy/Caddyfile --adapter caddyfile

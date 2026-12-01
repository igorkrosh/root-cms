#!/bin/sh
set -eu

: "${BUILD_ENV:=dev}"
: "${FRONTEND_PORT:=3000}"

if [ "$BUILD_ENV" = "prod" ]; then
	PORT="$FRONTEND_PORT" exec node server.js
fi

exec npm run dev -- -H 0.0.0.0 -p "$FRONTEND_PORT"

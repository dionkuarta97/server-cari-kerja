#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ -f .env ]]; then
	set -a
	# shellcheck disable=SC1091
	source .env
	set +a
fi

if [[ -n "${DATABASE_URL:-}" ]]; then
	URL="$DATABASE_URL"
else
	: "${DB_USER:?Set DB_USER in .env atau export DATABASE_URL}"
	: "${DB_PASSWORD:?Set DB_PASSWORD in .env atau export DATABASE_URL}"
	: "${DB_HOST:?Set DB_HOST in .env atau export DATABASE_URL}"
	: "${DB_PORT:?Set DB_PORT in .env atau export DATABASE_URL}"
	: "${DB_NAME:?Set DB_NAME in .env atau export DATABASE_URL}"
	SSL="${DB_SSLMODE:-disable}"
	URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${SSL}"
fi

cmd="${1:-}"
case "$cmd" in
up) exec migrate -path migrations -database "$URL" up ;;
down)
	n="${2:-1}"
	exec migrate -path migrations -database "$URL" down "$n"
	;;
create)
	shift
	name="${1:?usage: $0 create <nama_migration>}"
	exec migrate create -ext sql -dir migrations -seq "$name"
	;;
*)
	echo "usage: $0 up | down [n] | create <nama>" >&2
	exit 1
	;;
esac

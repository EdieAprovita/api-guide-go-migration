#!/bin/sh
set -eu

command -v createdb >/dev/null 2>&1 || { echo "createdb is required" >&2; exit 127; }
command -v dropdb >/dev/null 2>&1 || { echo "dropdb is required" >&2; exit 127; }
command -v psql >/dev/null 2>&1 || { echo "psql is required" >&2; exit 127; }
if [ -n "${PGSERVICE:-}" ]; then echo "PGSERVICE is not allowed for a disposable local check" >&2; exit 2; fi
for host in "${PGHOST:-}" "${PGHOSTADDR:-}"; do
    case "$host" in ""|localhost|127.*|::1) ;; *) echo "refusing non-local PostgreSQL host: $host" >&2; exit 2 ;; esac
done

marker=$(mktemp "${TMPDIR:-/tmp}/api_guide_p0.XXXXXXXX")
db=$(basename "$marker" | tr '.' '_')
rm -f "$marker"

createdb --template=template0 "$db"
cleanup() { dropdb --if-exists "$db" >/dev/null; }
trap cleanup EXIT HUP INT TERM
psql -X --set ON_ERROR_STOP=1 --dbname="$db" --file=migrations/postgres/0001_initial.sql
psql -X --set ON_ERROR_STOP=1 --dbname="$db" --file=migrations/postgres/test_p0.sql

#!/bin/sh
set -eu

for command in createdb dropdb python3 go; do
	command -v "$command" >/dev/null 2>&1 || { echo "$command required" >&2; exit 127; }
done
if [ -n "${PGSERVICE:-}" ]; then
	echo "PGSERVICE not allowed in disposable local check" >&2
	exit 2
fi
if [ -z "${PGHOST:-}" ] || [ -z "${PGPORT:-}" ] || [ -z "${PGUSER:-}" ]; then
	echo "PGHOST, PGPORT and PGUSER must identify disposable local PostgreSQL" >&2
	exit 2
fi
for host in "${PGHOST:-}" "${PGHOSTADDR:-}"; do
	case "$host" in ""|localhost|127.*|::1) ;; *) echo "refusing non-local PostgreSQL host" >&2; exit 2 ;; esac
done

marker=$(mktemp "${TMPDIR:-/tmp}/api_guide_p3.XXXXXXXX")
db=$(basename "$marker" | tr '.' '_')
rm -f "$marker"
createdb --template=template0 "$db"
cleanup() { dropdb --if-exists "$db" >/dev/null; }
trap cleanup EXIT HUP INT TERM

export POSTGRES_TEST_URL
POSTGRES_TEST_URL=$(python3 - "$db" <<'PY'
import os
import sys
from urllib.parse import quote

host = os.getenv("PGHOST", "127.0.0.1")
if ":" in host and not host.startswith("["):
    host = f"[{host}]"
user = quote(os.getenv("PGUSER", "postgres"), safe="")
password = os.getenv("PGPASSWORD", "")
auth = user + (":" + quote(password, safe="") if password else "")
port = os.getenv("PGPORT", "5432")
database = quote(sys.argv[1], safe="")
print(f"postgres://{auth}@{host}:{port}/{database}?sslmode=disable")
PY
)

go test -race ./internal/user -run '^TestPostgresRepositoryIntegration$' -count=1
go test -race ./internal/business -run '^TestPostgresRepositoryIntegration$' -count=1
go test -race ./internal/review -run '^TestPostgres' -count=1
go test -race ./internal/post -run '^TestPostgresRepositoryIntegration$' -count=1
go test -race ./internal/restaurant -run '^TestPostgres' -count=1
go test -race ./internal/doctor -run '^TestPostgres' -count=1
go test -race ./internal/market -run '^TestPostgres' -count=1
go test -race ./internal/recipe -run '^TestPostgres' -count=1
go test -race ./internal/sanctuary -run '^TestPostgres' -count=1
go test -race ./internal/profession -run '^TestPostgres' -count=1
go test -race ./internal/saved -run '^TestPostgres' -count=1
go test -race ./internal/professionalprofile -run '^TestPostgres' -count=1
go test -race ./internal/moderation -run '^TestPostgres' -count=1

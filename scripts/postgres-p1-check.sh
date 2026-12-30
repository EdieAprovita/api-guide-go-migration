#!/bin/sh
set -eu

for command in createdb dropdb python3 go; do
	command -v "$command" >/dev/null 2>&1 || { echo "$command is required" >&2; exit 127; }
done
if [ -n "${PGSERVICE:-}" ]; then echo "PGSERVICE is not allowed for a disposable local check" >&2; exit 2; fi
for host in "${PGHOST:-}" "${PGHOSTADDR:-}"; do
	case "$host" in ""|localhost|127.*|::1) ;; *) echo "refusing non-local PostgreSQL host: $host" >&2; exit 2 ;; esac
done

marker=$(mktemp "${TMPDIR:-/tmp}/api_guide_p1.XXXXXXXX")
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

go test ./internal/postgres -run '^Test(PostgresMigrationIntegration|NewPoolRejectsInvalidURL)$' -count=1

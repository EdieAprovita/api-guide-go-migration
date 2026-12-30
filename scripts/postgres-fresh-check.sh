#!/bin/sh
set -eu

for command in createdb dropdb psql python3 go curl; do
  command -v "$command" >/dev/null 2>&1 || { echo "$command is required" >&2; exit 127; }
done
if [ -n "${PGSERVICE:-}" ]; then echo "PGSERVICE is not allowed" >&2; exit 2; fi
for host in "${PGHOST:-}" "${PGHOSTADDR:-}"; do
  case "$host" in ""|localhost|127.*|::1) ;; *) echo "refusing non-local PostgreSQL host" >&2; exit 2 ;; esac
done
marker=$(mktemp "${TMPDIR:-/tmp}/api_guide_fresh.XXXXXXXX")
database=$(basename "$marker" | tr '.' '_')
rm -f "$marker"
tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/api_guide_fresh_api.XXXXXXXX")
api_pid=''
cleanup() {
  if [ -n "$api_pid" ]; then kill "$api_pid" >/dev/null 2>&1 || true; wait "$api_pid" >/dev/null 2>&1 || true; fi
  dropdb --if-exists "$database" >/dev/null 2>&1 || true
  rm -rf "$tmpdir"
}
trap cleanup EXIT HUP INT TERM
createdb --template=template0 "$database"
export POSTGRES_URL
POSTGRES_URL=$(python3 - "$database" <<'PY'
import os, sys
from urllib.parse import quote
host = os.getenv("PGHOST", "127.0.0.1")
if ":" in host and not host.startswith("["): host = f"[{host}]"
user = quote(os.getenv("PGUSER", "postgres"), safe="")
password = os.getenv("PGPASSWORD", "")
auth = user + (":" + quote(password, safe="") if password else "")
port = os.getenv("PGPORT", "5432")
print(f"postgres://{auth}@{host}:{port}/{quote(sys.argv[1], safe='')}?sslmode=disable")
PY
)
export JWT_SECRET='fresh-postgres-smoke-access-secret'
GOCACHE=${GOCACHE:-${TMPDIR:-/tmp}/api-guide-go-gocache} GOFLAGS="${GOFLAGS:-} -buildvcs=false" go run ./cmd/migrate-postgres
GOCACHE=${GOCACHE:-${TMPDIR:-/tmp}/api-guide-go-gocache} GOFLAGS="${GOFLAGS:-} -buildvcs=false" go build -o "$tmpdir/api" ./cmd/api
port=$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1]); s.close()')
PORT="$port" "$tmpdir/api" >"$tmpdir/api.log" 2>&1 &
api_pid=$!
base_url="http://127.0.0.1:$port"
ready=0
i=0
while [ "$i" -lt 30 ]; do
  if curl --silent --fail "$base_url/health/ready" >/dev/null; then ready=1; break; fi
  i=$((i + 1)); sleep 1
done
if [ "$ready" -ne 1 ]; then cat "$tmpdir/api.log" >&2; echo "fresh API did not become ready" >&2; exit 1; fi
for path in /health /health/ready /health/deep; do
  status=$(curl --silent --output "$tmpdir/response.json" --write-out '%{http_code}' "$base_url$path")
  [ "$status" = 200 ] || { echo "$path returned $status" >&2; exit 1; }
done
python3 - "$tmpdir/response.json" <<'PY'
import json, sys
body = json.load(open(sys.argv[1], encoding="utf-8"))
if body.get("services", {}).get("postgres") is not True: raise SystemExit("deep health did not report PostgreSQL")
if not body.get("services", {}).get("postgres"): raise SystemExit("deep health did not report PostgreSQL connected")
PY
status=$(curl --silent --output "$tmpdir/register.json" --write-out '%{http_code}' --request POST "$base_url/api/v1/users/register" --header 'Content-Type: application/json' --data '{"username":"Fresh User","email":"fresh@example.test","password":"Strong1!"}')
[ "$status" = 201 ] || { cat "$tmpdir/register.json" >&2; echo "register returned $status" >&2; exit 1; }
users=$(psql "$POSTGRES_URL" -X --set ON_ERROR_STOP=1 --tuples-only --no-align -c 'SELECT count(*) FROM users')
[ "$users" = 1 ] || { echo "fresh database user count is $users, want 1" >&2; exit 1; }
echo "fresh PostgreSQL API smoke passed: health/readiness/deep and registration (1 user)"

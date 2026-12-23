#!/bin/sh
set -eu
export GOCACHE=${GOCACHE:-${TMPDIR:-/tmp}/api-guide-go-gocache}
export GOFLAGS="${GOFLAGS:-} -buildvcs=false"

if [ -n "$(gofmt -l .)" ]; then
  echo "Go files need gofmt:" >&2
  gofmt -l . >&2
  exit 1
fi

go vet ./...
go test ./...
go build ./...
node --test scripts/*.test.mjs
ruby scripts/validate-openapi.rb

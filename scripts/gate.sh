#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "gofmt needs to run on:" >&2
  echo "$unformatted" >&2
  exit 1
fi

go vet ./...
go test -count=1 -race -timeout 600s ./...

if [ -d frontend/node_modules ]; then
  (cd frontend && npm run check --silent)
fi

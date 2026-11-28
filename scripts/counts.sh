#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

for dir in $(find domain usecases drivers bridges config cmd internal -type d | sort); do
  code=$(ls "$dir"/*.go 2>/dev/null | grep -vc '_test.go' || true)
  tests=$(ls "$dir"/*_test.go 2>/dev/null | wc -l | tr -d ' ')
  if [ "$code" -eq 0 ] && [ "$tests" -eq 0 ]; then continue; fi
  funcs=$(cat "$dir"/*_test.go 2>/dev/null | grep -c '^func Test' || true)
  lines=$(cat "$dir"/*.go 2>/dev/null | wc -l | tr -d ' ')
  printf '%-28s files=%-3s testfiles=%-3s tests=%-3s lines=%s\n' "$dir" "$code" "$tests" "$funcs" "$lines"
done

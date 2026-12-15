#!/usr/bin/env bash
# Enforce ≥80% statement coverage on hexagonal core packages.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

THRESHOLD="${COVER_THRESHOLD:-80}"
PACKAGES=(
  ./internal/domain/auth
  ./internal/domain/boards
  ./internal/domain/pipelines
  ./internal/domain/projects
  ./internal/domain/repos
  ./internal/application
  ./internal/adapters/outbound/crypto
  ./internal/adapters/inbound/httpx
)

fail=0
echo "Coverage gate: threshold ${THRESHOLD}% per package"
for pkg in "${PACKAGES[@]}"; do
  out="$(go test "$pkg" -cover -covermode=atomic 2>&1)"
  echo "$out"
  pct="$(echo "$out" | sed -n 's/.*coverage: \([0-9.]*\)% of statements.*/\1/p' | tail -1)"
  if [[ -z "$pct" ]]; then
    echo "FAIL: $pkg — no coverage output"
    fail=1
    continue
  fi
  ok="$(awk -v p="$pct" -v t="$THRESHOLD" 'BEGIN{print (p+0 >= t+0) ? 1 : 0}')"
  if [[ "$ok" != "1" ]]; then
    echo "FAIL: $pkg coverage ${pct}% < ${THRESHOLD}%"
    fail=1
  else
    echo "OK:   $pkg ${pct}%"
  fi
done

# Also run remaining unit tests that are not gated (git path helpers, etc.)
go test ./internal/adapters/outbound/git/...

if [[ "$fail" -ne 0 ]]; then
  echo "Coverage gate failed"
  exit 1
fi
echo "Coverage gate passed"

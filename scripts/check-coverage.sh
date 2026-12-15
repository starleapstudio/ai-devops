#!/usr/bin/env bash
# Enforce ≥80% statement coverage on hexagonal core packages (per api service).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

THRESHOLD="${COVER_THRESHOLD:-80}"
PACKAGES=(
  ./internal/api/domain/auth
  ./internal/api/domain/boards
  ./internal/api/domain/pipelines
  ./internal/api/domain/projects
  ./internal/api/domain/repos
  ./internal/api/application
  ./internal/api/adapters/outbound/crypto
  ./pkg/httpx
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

go test ./internal/api/adapters/outbound/git/... ./internal/agent/...

if [[ "$fail" -ne 0 ]]; then
  echo "Coverage gate failed"
  exit 1
fi
echo "Coverage gate passed"

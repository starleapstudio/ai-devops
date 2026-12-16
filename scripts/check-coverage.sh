#!/usr/bin/env bash
# Enforce ≥80% statement coverage on hexagonal core packages (per api module).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

THRESHOLD="${COVER_THRESHOLD:-80}"
PACKAGES=(
  ./internal/api/auth/domain
  ./internal/api/boards/domain
  ./internal/api/pipelines/domain
  ./internal/api/projects/domain
  ./internal/api/repos/domain
  ./internal/api/auth/application
  ./internal/api/boards/application
  ./internal/api/pipelines/application
  ./internal/api/projects/application
  ./internal/api/repos/application
  ./internal/api/agents/application
  ./internal/api/shared/crypto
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

go test ./internal/api/shared/git/... ./internal/agent/...

if [[ "$fail" -ne 0 ]]; then
  echo "Coverage gate failed"
  exit 1
fi
echo "Coverage gate passed"

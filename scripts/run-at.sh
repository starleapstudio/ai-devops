#!/usr/bin/env bash
# 本地 / CI 入口：必要时拉栈，编译 Agent，pytest -vv。
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

export AT_BASE_URL="${AT_BASE_URL:-http://127.0.0.1:18080}"
export AT_AGENT_BIN="${AT_AGENT_BIN:-$ROOT/bin/agent}"

started=0
cleanup() {
  if [[ "${AT_KEEP_STACK:-0}" == "1" ]]; then
    return
  fi
  if [[ "$started" -eq 1 ]]; then
    bash "$ROOT/scripts/at-down.sh" || true
  fi
}
trap cleanup EXIT

if [[ "${AT_SKIP_STACK:-0}" != "1" ]]; then
  bash "$ROOT/scripts/at-up.sh"
  started=1
else
  if ! curl -fsS "${AT_BASE_URL}/healthz" >/dev/null; then
    echo "ERROR: AT_SKIP_STACK=1 但 ${AT_BASE_URL}/healthz 不可达" >&2
    exit 1
  fi
fi

if [[ ! -x "$AT_AGENT_BIN" ]]; then
  echo "==> 编译 Agent → $AT_AGENT_BIN"
  mkdir -p "$(dirname "$AT_AGENT_BIN")"
  go build -o "$AT_AGENT_BIN" ./cmd/agent
fi

PYTHON="${AT_PYTHON:-python3}"
"$PYTHON" -m pytest -vv --tb=short "$ROOT/tests/at" "$@"

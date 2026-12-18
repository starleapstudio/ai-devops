#!/usr/bin/env bash
# 拉起 AT 所需栈（MariaDB + API）。健康检查失败则非零退出。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
COMPOSE_DIR="$ROOT/deploy/compose"
PROJECT="${AT_COMPOSE_PROJECT:-ai-devops-at}"
BASE_URL="${AT_BASE_URL:-http://127.0.0.1:18080}"
TIMEOUT_SEC="${AT_STACK_TIMEOUT_SEC:-180}"

compose() {
  if docker compose version >/dev/null 2>&1; then
    docker compose "$@"
  elif sudo docker compose version >/dev/null 2>&1; then
    sudo docker compose "$@"
  else
    echo "ERROR: docker compose 不可用" >&2
    exit 1
  fi
}

if ! docker info >/dev/null 2>&1 && ! sudo docker info >/dev/null 2>&1; then
  echo "ERROR: Docker 守护进程不可用，无法拉起 AT 栈" >&2
  exit 1
fi

export AT_BASE_URL="$BASE_URL"
cd "$COMPOSE_DIR"

echo "==> 构建并启动 db + api（project=${PROJECT}）"
if ! compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml up -d --build db api; then
  echo "ERROR: Compose 启动失败" >&2
  compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml ps || true
  compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml logs --no-color --tail=200 || true
  exit 1
fi

echo "==> 等待 ${BASE_URL}/healthz （最多 ${TIMEOUT_SEC}s）"
deadline=$((SECONDS + TIMEOUT_SEC))
ok=0
while (( SECONDS < deadline )); do
  if curl -fsS "${BASE_URL}/healthz" >/dev/null 2>&1; then
    ok=1
    break
  fi
  sleep 2
done

if [[ "$ok" -ne 1 ]]; then
  echo "ERROR: API 在 ${TIMEOUT_SEC}s 内未就绪：${BASE_URL}/healthz" >&2
  compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml ps || true
  compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml logs --no-color --tail=200 api db || true
  exit 1
fi

echo "==> 栈已就绪：${BASE_URL}"
compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml ps

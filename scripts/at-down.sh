#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PROJECT="${AT_COMPOSE_PROJECT:-ai-devops-at}"
cd "$ROOT/deploy/compose"

compose() {
  if docker compose version >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    docker compose "$@"
  else
    sudo docker compose "$@"
  fi
}

compose -p "$PROJECT" -f docker-compose.yml -f docker-compose.at.yml down -v --remove-orphans

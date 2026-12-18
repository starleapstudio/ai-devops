#!/usr/bin/env bash
# ai-devops 服务器升级脚本
# 用法: ./restart.sh <IMAGE_TAG>
# 示例: ./restart.sh cursor-phase1-pr-rebase-ff-f552-4afc4a3
#       ./restart.sh latest        （release 构建的 latest 标签）
set -euo pipefail

cd "$(dirname "$0")"

TAG="${1:-}"
if [ -z "$TAG" ]; then
  echo "用法: $0 <IMAGE_TAG>"
  echo "示例: $0 cursor-phase1-pr-rebase-ff-f552-4afc4a3"
  echo "      $0 latest"
  echo ""
  echo "可用标签见: https://hub.docker.com/r/xmcy0011/ai-devops-api/tags"
  exit 1
fi

# 关键：bashrc 里有给旧栈用的 MYSQL_PASSWORD / MYSQL_ROOT_PASSWORD 全局导出，
# 其优先级高于 .env，会污染 MariaDB 凭据，必须先清掉。
unset MYSQL_PASSWORD MYSQL_ROOT_PASSWORD

export IMAGE_TAG="$TAG"

echo "==> 拉取镜像 ($TAG)"
docker-compose pull -q

echo "==> 启动/更新栈"
docker-compose up -d

echo "==> 等待健康检查 (最长 60s)"
URL="$(grep -E '^APP_BASE_URL=' .env 2>/dev/null | cut -d= -f2 || echo http://127.0.0.1:8181)"
for i in $(seq 1 30); do
  if curl -sf -o /dev/null http://127.0.0.1:8181/healthz; then
    echo ""
    echo "✅ 升级完成: ${URL}"
    docker-compose ps
    docker image prune -f >/dev/null 2>&1 || true
    exit 0
  fi
  sleep 2
done

echo ""
echo "❌ 健康检查超时，查看日志定位:"
echo "   docker-compose logs --tail 50 api"
docker-compose ps
exit 1

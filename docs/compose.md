# Docker Compose 说明

目录：`deploy/compose/`。

## 服务与卷

| 服务 | 端口 | 说明 |
|------|------|------|
| caddy | 80/443 | 同域反代 |
| web | 内部 3000 | Next.js standalone |
| api | 内部 8080；宿主机 `${SSH_PORT:-2222}` | Go API + 迁移 + Git SSH |
| db | 3306（可映射） | MariaDB 10.11 |
| agent | — | **仅** `profiles: [demo]` |

卷：`maria_data` · `git_data` · `artifact_data`（另有 caddy 数据卷）。Git SSH 主机密钥落在 `git_data` 的 `ssh_host_ed25519_key`。

备份 / 恢复见 [backup.md](backup.md)。默认入口是 HTTP；HTTPS 见 [tls.md](tls.md)。

SSH clone URL 示例：`ssh://git@localhost:2222/{projectKey}/{repo}.git`。详见 [git-ssh.md](git-ssh.md)。

## 常用命令

```bash
cd deploy/compose
cp .env.example .env
docker compose up -d --build
docker compose logs -f api
docker compose down
docker compose --profile demo up -d
```

## CI 镜像（Docker Hub）

PR 与 `cursor/**` / `main` 分支构建会推送公共镜像。缺 `DOCKERHUB_USERNAME` / `DOCKERHUB_TOKEN` 时 `images` job **失败**，不会跳过。

标签示例（分支 `cursor/ssh-git-transport-cad6`、提交 `abc1234`）：

```bash
docker pull xmcy0011/ai-devops-api:cursor-ssh-git-transport-cad6-abc1234
docker pull xmcy0011/ai-devops-web:cursor-ssh-git-transport-cad6-abc1234
# 也可按 commit 或分支名拉取
docker pull xmcy0011/ai-devops-api:abc1234
docker pull xmcy0011/ai-devops-web:cursor-ssh-git-transport-cad6
```

生产栈：`IMAGE_TAG=<上列主标签> docker-compose pull && docker-compose up -d`。`latest` 仅在 release 发布时更新。

验收测试栈（仅 db + api，API 映射 `18080`）见 [acceptance-tests.md](acceptance-tests.md)：

```bash
bash scripts/at-up.sh
```

## 资源建议（单机起步）

见实现规划：db 1–2 vCPU / 1–2 GiB；api 512 MiB–1 GiB；web 512 MiB；caddy 128 MiB。Agent 不计入默认 Compose 内存预算。

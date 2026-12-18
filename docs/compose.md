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

## 资源建议（单机起步）

见实现规划：db 1–2 vCPU / 1–2 GiB；api 512 MiB–1 GiB；web 512 MiB；caddy 128 MiB。Agent 不计入默认 Compose 内存预算。

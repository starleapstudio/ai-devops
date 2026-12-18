# Docker Compose 说明

目录：`deploy/compose/`。

## 服务与卷

| 服务 | 端口 | 说明 |
|------|------|------|
| caddy | 80/443 | 同域反代 |
| web | 内部 3000 | Next.js standalone |
| api | 内部 8080 | Go API + 迁移 |
| db | 3306（可映射） | MariaDB 10.11 |
| agent | — | **仅** `profiles: [demo]` |

卷：`maria_data` · `git_data` · `artifact_data`（另有 caddy 数据卷）。

## 常用命令

```bash
cd deploy/compose
cp .env.example .env
docker compose up -d --build
docker compose logs -f api
docker compose down
docker compose --profile demo up -d
```

验收测试栈（仅 db + api，API 映射 `18080`）见 [acceptance-tests.md](acceptance-tests.md)：

```bash
bash scripts/at-up.sh
```

## 资源建议（单机起步）

见实现规划：db 1–2 vCPU / 1–2 GiB；api 512 MiB–1 GiB；web 512 MiB；caddy 128 MiB。Agent 不计入默认 Compose 内存预算。

# AI DevOps

自托管、中文优先的研发协作平台（Boards · Repos · Pipelines），面向小团队（≤100 用户 · ≤10 项目 · 每项目 ≤100 仓库）。

自托管研发协作平台（Boards · Repos · Pipelines · PR）。Phase 0 主旅程已落地；Phase 1 起补齐 PR rebase+FF、push 触发、SSH 等。

设计与规划见 Project 文档（非本仓）：`mvp-design.md` · `mvp-implementation.md` · `mvp-ux.md`。

## 仓库结构

```text
cmd/api              HTTP API 入口
cmd/agent            自托管 Agent 二进制
internal/            Go 业务包占位（auth、boards、git、pipelines…）
web/                 Next.js App Router + Ant Design（中文）
schemas/sql/         MariaDB 编号迁移
deploy/compose/      Caddy + web + api + MariaDB
deploy/agent/        Agent systemd 示例
docs/                安装与运维说明
```

## 快速启动（Compose）

前置：Docker / Docker Compose。

```bash
cd deploy/compose
cp .env.example .env
docker compose up -d --build
```

默认服务：

| 服务 | 说明 |
|------|------|
| `caddy` | 入口 `:80`，路由 `/` → web，`/api` `/agent` `/git` → api |
| `web` | Next.js |
| `api` | Go API（启动时尝试执行 `schemas/sql` 迁移）；Git SSH 宿主机 `:2222` |
| `db` | MariaDB 10.11（卷 `maria_data`） |

数据卷：`git_data` · `artifact_data` · `maria_data`。

健康检查：`http://localhost/healthz` 或 `http://localhost/api/v1/ping`。

验收测试（PyTest AT，不含浏览器 UI）见 [docs/acceptance-tests.md](docs/acceptance-tests.md)。

运维： [docs/backup.md](docs/backup.md) · [docs/tls.md](docs/tls.md) · [docs/checklist.md](docs/checklist.md)

### Agent 不在默认 Compose

生产/日常请安装二进制（见 [docs/agent-install.md](docs/agent-install.md)）。

可选本地体验：

```bash
docker compose --profile demo up -d
```

## 本地开发

### 后端（Go 1.22+）

架构约定见 [`docs/architecture.md`](docs/architecture.md)（按服务隔离 `internal/api` · `internal/agent`，服务内六边形；共享 `pkg/`）。

```bash
go mod tidy
make test         # UT
make cover        # 核心包覆盖率门槛 ≥80%
make api          # → bin/api
make agent        # → bin/agent
make at           # PyTest AT：Compose 拉起 db+api，覆盖 HTTP API 与系统旅程（不含 UI）

# 需要本机 MariaDB，或先起 compose 的 db
export DB_DSN='ai:ai@tcp(127.0.0.1:3306)/ai_devops?parseTime=true&loc=Local&charset=utf8mb4'
export MIGRATIONS_DIR=schemas/sql
export SESSION_SECRET=dev-only-change-me
./bin/api
```

已实现（Phase 0）：

**auth-projects**

- `POST /api/v1/auth/register|login` · `POST /api/v1/auth/logout`
- `GET|PATCH /api/v1/me` · `GET|POST /api/v1/me/pats` · `DELETE /api/v1/me/pats/{id}`
- `GET|POST /api/v1/projects` · `GET|PATCH /api/v1/projects/{key}`
- `GET|POST /api/v1/projects/{key}/members` · `PATCH|DELETE .../members/{userId}`

**git-http-browse**

- `GET|POST /api/v1/projects/{key}/repos` · `GET .../repos/{repo}`
- `GET .../tree|blob|commits|branches`
- Git Smart HTTP：`{APP_BASE_URL}/git/{projectKey}/{repo}.git`（Basic：用户名任意 + PAT；需 `repo:read`/`repo:write` ∩ 项目角色 ∩ 仓库覆盖）
- Git SSH：`ssh://git@{host}:2222/{projectKey}/{repo}.git`（已登记公钥；ACL 与仓库权限一致）。步骤见 [`docs/git-ssh.md`](docs/git-ssh.md)

**boards-crud**

- `GET|POST /api/v1/projects/{key}/work-items` · `GET|PATCH .../work-items/{id}`
- `GET|POST .../iterations` · `GET|POST .../versions`
- `GET .../work-items/{id}/links` · `POST .../parse-refs`
- `#编号` 保存时写入 `work_item` 关联；**不**自动改状态

**pipeline-manual**

- YAML 子集解析、管道定义 CRUD、**手动**触发 run
- Agent：`register` / 长轮询 `poll` / 日志 / 步骤完成 / 产物上传；Git clone 可用 Agent token（只读）
- Web：管道列表/定义/运行日志与产物；项目设置 → Agent 池（注册令牌 + 安装引导）
- 安装：[`docs/agent-install.md`](docs/agent-install.md)（Compose 默认**不含** agent）

**pr-rebase-ff / push 触发 / Secret / 仓库权限（Phase 1）**

- `GET|POST .../repos/{repo}/pulls`（`filter=mine_created|mine_assigned|active|completed|abandoned`）
- `GET|PATCH .../pulls/{number}` · `POST .../abandon` · `POST .../merge`（**仅**变基+快进）
- `POST|GET .../reviews` · `GET .../diff` · `GET .../checks` · `GET .../links`
- Git push 后按 `pipeline.yml` 的 `on.push.branches` 入队 run（`trigger=push`）；PR「检查」展示源分支 tip 上的管道运行
- Secrets：`GET|PUT|DELETE /api/v1/projects/{key}/secrets`（AES-GCM；Job `env` 注入；日志脱敏 `***`）
- 仓库权限：`GET/PUT/DELETE .../repos/{repo}/permissions[/{userId}]` · `GET .../repo-permissions`（相对项目角色覆盖）
- SSH：`GET|POST|DELETE /api/v1/me/ssh-keys`（公钥 CRUD + 指纹）；传输层 `git-upload-pack` / `git-receive-pack` 走 SSH `:2222`
- Web：PR 列表/详情；项目设置 Secrets / 仓库权限；用户设置 SSH 公钥

会话：HttpOnly Cookie（JWT，`aidevops_session`）。PAT：`Authorization: Bearer aidp_…` 或 Git Basic 密码。SSH：用户设置登记公钥后，`git` 用户登录。

### 前端

```bash
cd web
npm install
# 可选：API_INTERNAL_URL=http://127.0.0.1:8080（默认即此，用于 rewrite /api）
npm run dev       # http://localhost:3000 — 登录/注册/项目/成员/PAT 已接 API
```

生产构建：`npm run build`（`output: "standalone"`，供 Compose 镜像使用）。

## 迁移

SQL 文件位于 `schemas/sql/0001_*.sql` … `0008_*.sql`。API 进程启动时按字典序应用，并用 `schema_migrations` 表记录版本。

也可在 MariaDB 客户端中手动执行各文件（需按编号顺序）。

## 冻结决策（摘要）

1. PR 合并：**rebase + fast-forward**
2. Agent：**文档安装二进制**；Compose 默认不含 agent
3. 工作项：**手动改状态**；`#编号` 仅关联跳转
4. 前端：**Ant Design** + 中文

## 许可证

见 [LICENSE](LICENSE)。

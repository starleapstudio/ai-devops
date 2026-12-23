# PyTest 验收测试（AT）

函数级正确性由 Go 单元测试（`make test` / `make cover`）保证。  
**API 与系统旅程**由本目录的 PyTest 套件覆盖，作为独立 CI job `at` 运行。  
**不含**浏览器 UI 端到端。

当前套件覆盖：认证、项目、Boards、Repos（HTTPS Git）、PR、管道、Agent、设置，以及 v0.1 新增 API（提交详情/diff、树最近提交、提交 `#编号` 关联、迭代/版本 PATCH、取消/重跑、PAT 过期、PR 列表 `checkStatus`）。  
不依赖 SSH Git 传输；SSH 公钥只测 CRUD。浏览器 UI 仍人工验收。

## 本地运行（推荐）

前置：Docker / Docker Compose、Go 1.22+、Python 3、Git、curl。

```bash
python3 -m venv .venv-at
source .venv-at/bin/activate
pip install -r tests/at/requirements.txt

make at
```

`make at` 会：

1. `bash scripts/at-up.sh`：用 `deploy/compose/docker-compose.yml` + `docker-compose.at.yml` 构建并启动 `db`、`api`，API 映射到 `127.0.0.1:18080`。健康检查失败则退出非零。
2. 如需要则编译 `bin/agent`。
3. `pytest -vv --tb=short tests/at`（结果打印在终端）。
4. 默认结束后 `scripts/at-down.sh` 停栈并删卷。

保留栈以便复查：

```bash
AT_KEEP_STACK=1 make at
# 或
make at-up
AT_SKIP_STACK=1 pytest -vv tests/at/test_auth.py
make at-down
```

## 已有 API 时跳过 Compose

```bash
export AT_BASE_URL=http://127.0.0.1:8080
export AT_SKIP_STACK=1
# APP_BASE_URL 必须与 AT_BASE_URL 一致，否则 cloneUrl / Agent checkout 会指错地址
make agent
pytest -vv tests/at
```

## 环境变量

| 变量 | 默认 | 说明 |
|------|------|------|
| `AT_BASE_URL` | `http://127.0.0.1:18080` | 套件访问的 API 根 |
| `AT_SKIP_STACK` | 空 | `1` 时不拉 Compose |
| `AT_KEEP_STACK` | 空 | `1` 时跑完不停栈 |
| `AT_AGENT_BIN` | `bin/agent` | 宿主机 Agent 二进制 |
| `AT_COMPOSE_PROJECT` | `ai-devops-at` | Compose 项目名，避免与日常栈冲突 |

Agent **不**走 Compose demo profile：套件在会话开始时 `register` + `run`，标签 `linux`。

## CI

GitHub Actions job 名：`at`，`needs: [go]`。  
栈起不来则 job 失败。pytest 使用 `-vv`，禁止静默通过。

## 不在范围

- Web UI / 浏览器
- SSH `clone` / `push`
- 外部 Git 托管
- 工作项随 PR/管道自动改状态（旅程会断言状态保持手动值）

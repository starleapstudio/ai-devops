# 后端架构约定

对照 [clover-wallpaper-engine/backend](https://github.com/starleapstudio/clover-wallpaper-engine/tree/main/backend)：

- **按可部署服务隔离**（`cmd/<svc>` ↔ `internal/<svc>`）
- **服务内再六边形**（domain / interfaces / application / adapters）
- **跨服务共享**放 `pkg/`（禁止 `internal/api` 被 agent 反向依赖）

## 为何曾出现扁平 `internal/*`

Phase 0 先按**领域横切**落地六边形（`domain`/`application`/`adapters`），业务包（auth/boards/…）仍平铺在 `internal/`，尚未按 `cmd` 边界切开。Clover 则是 **engine / admin / gateway** 各为独立可部署单元，各自一套六边形。本仓已有 `cmd/api` + `cmd/agent`，应对齐为服务隔离。

## 目录（现状）

```text
cmd/
  api/                      # HTTP API 进程
  agent/                    # 自托管 Agent 二进制
pkg/
  httpx/                    # 跨服务共享（JSON 辅助）
internal/
  api/                      # ← 对应 cmd/api
    domain/                 # 纯领域
    interfaces/             # 端口
    application/            # 用例
    adapters/outbound/      # crypto / mysql / git
    auth|boards|…           # 过渡：入站 HTTP + Store（逐步迁入 adapters/inbound）
    config/ db/ githttp/ …
  agent/                    # ← 对应 cmd/agent（边界包；实现仍在 cmd/agent）
```

**依赖方向**

- `cmd/api` → `internal/api/...` → `pkg/...`
- `cmd/agent` → `internal/agent` / `pkg/...`（**不得** import `internal/api`）
- 服务内：`adapters` → `application` → `interfaces` ← `adapters/outbound`；`domain` 无外向依赖

## 测试

```bash
make test    # ./internal/api/... ./internal/agent/... ./pkg/...
make cover   # 核心包逐个 ≥80%（scripts/check-coverage.sh）
```

门槛包：`internal/api/domain/{auth,boards,pipelines,projects,repos}`、`internal/api/application`、`internal/api/adapters/outbound/crypto`、`pkg/httpx`。

后续阶段：旧 UT 必须通过；`make cover` 保持 ≥80%；新功能落在对应服务的 domain/application。

## 已知过渡

- API 入站 handlers 仍在 `internal/api/{auth,boards,…}`，尚未全部收到 `adapters/inbound`
- Agent 六边形未铺开（worker 客户端，协议在 `cmd/agent`）
- SQL Store / githttp / git browse 未进 cover 门槛

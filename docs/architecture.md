# 后端架构约定

对照 [clover-wallpaper-engine/backend](https://github.com/starleapstudio/clover-wallpaper-engine/tree/main/backend)：

- **按可部署服务隔离**（`cmd/<svc>` ↔ `internal/<svc>`）
- **服务内按业务模块切分，模块内再六边形**（domain / application / adapters）
- **跨模块共享**放 `internal/api/shared/`；**跨服务共享**放 `pkg/`（禁止 `internal/api` 被 agent 反向依赖）

## 目录（现状）

```text
cmd/
  api/                         # HTTP API 进程
  agent/                       # 自托管 Agent 二进制
pkg/
  httpx/                       # 跨服务共享（JSON 辅助）
internal/
  api/                         # ← 对应 cmd/api
    shared/                    # 跨业务模块
      config/ db/ domain/ ports/ crypto/ git/ httpx/
    auth|boards|projects|repos|pipelines|agents/
      domain/
      application/             # 有用例的模块
      adapters/
        inbound/               # HTTP / githttp …
        outbound/              # Store / mysql / gitstore …
  agent/                       # ← 对应 cmd/agent（边界包；实现仍在 cmd/agent）
```

**依赖方向**

- `cmd/api` → `internal/api/<module>/...` → `internal/api/shared/...` → `pkg/...`
- `cmd/agent` → `internal/agent` / `pkg/...`（**不得** import `internal/api`）
- 模块内：`adapters` → `application` → `shared/ports` ← `adapters/outbound`；`domain` 无外向依赖

## 测试

```bash
make test    # ./internal/api/... ./internal/agent/... ./pkg/...
make cover   # 核心包逐个 ≥80%（scripts/check-coverage.sh）
```

门槛包：各业务模块的 `domain` / `application`、`shared/crypto`、`pkg/httpx`。

后续阶段：旧 UT 必须通过；`make cover` 保持 ≥80%；新功能落在对应业务模块的 domain/application。

## 已知过渡

- Agent 六边形未铺开（worker 客户端，协议在 `cmd/agent`）
- SQL Store / githttp / git browse 未进 cover 门槛
- `shared/ports` 仍集中声明跨模块端口（可按模块再拆）

# 后端六边形架构约定

对照 [clover-wallpaper-engine/backend](https://github.com/starleapstudio/clover-wallpaper-engine/tree/main/backend) 的端口/适配器分层，本仓 Phase 0 起采用等价结构（单边界上下文，渐进迁移）。

## 目录

```text
internal/
  domain/                 # 纯领域：实体、校验、YAML、#编号解析（无 IO）
  interfaces/             # 端口（Ports）：出站仓储 / 密码哈希 / Token 等 interface
  application/            # 用例：编排领域 + 端口（可单测，注入 fake）
  adapters/
    inbound/
      httpx/              # JSON 编解码辅助
      # HTTP handlers 仍位于 legacy 包（auth/boards/…），逐步迁入
    outbound/
      crypto/             # bcrypt / PAT / JWT session
      mysql/              # 仓储适配（包装既有 Store）
      git/                # bare 仓路径与 browse（原 gitstore）
  auth|boards|…           # 过渡期入站 HTTP + 原 Store（与 application 并存）
  config/ db/             # 进程配置与迁移
```

**依赖方向**：`adapters` → `application` → `interfaces` ← `adapters/outbound`；`domain` 不依赖外层。

## 测试

| 层 | 方式 |
|----|------|
| domain | 表驱动纯函数测试 |
| application | 手写 fake 实现端口 |
| outbound/crypto、inbound/httpx | 标准库 / httptest |
| mysql / githttp / 大段 SQL Store | 冒烟 + 后续 sqlmock（本轮门槛不含） |

```bash
make test    # 跑 UT
make cover   # 核心包逐个 ≥80%（scripts/check-coverage.sh）
```

门槛包：`domain/{auth,boards,pipelines,projects,repos}`、`application`、`adapters/outbound/crypto`、`adapters/inbound/httpx`。

后续阶段：**旧 UT 必须通过**，`make cover` 门槛保持 ≥80%；新功能优先落在 `domain`/`application` 并补测。

## 已知未覆盖 / 过渡

- `adapters/outbound/git` 的 browse/http-backend、legacy `*/store.go` SQL、入站 HTTP handlers：依赖真实 MariaDB/git 或 sqlmock，尚未纳入 cover 门槛
- `cmd/agent` 端到端：冒烟验证，非 UT
- Boards/Pipelines/Agent HTTP 入站尚未全部改为只调 `application`（Auth 注册/登录已接 `AuthService`）

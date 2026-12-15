# Agent 二进制安装指引（占位）

> Phase 0：协议与二进制能力尚未实现；本文描述目标安装路径，便于 Compose / UI 对齐。

## 为何不在默认 Compose？

冻结决策：日常部署在宿主机（或独立机器）安装 Agent，避免「Compose 一键起」误以为开箱即有 CI。可选 `docker compose --profile demo up` 仅供体验。

## 安装步骤（目标流程）

1. 从 GitHub Release 下载对应 OS/Arch 的 `agent` 二进制（linux/darwin/windows · amd64/arm64）。
2. 在 UI「项目设置 → Agent 池」创建注册令牌（或 admin API）。
3. 注册：

   ```bash
   ./agent register \
     --url https://your-host \
     --token <registration-token> \
     --name build-1 \
     --labels linux,docker
   ```

4. 运行：

   ```bash
   ./agent run
   ```

5. 可选：使用 systemd 常驻，参见 [`deploy/agent/ai-devops-agent.service`](../deploy/agent/ai-devops-agent.service)。

## 当前脚手架行为

```bash
make agent
./bin/agent version    # 打印版本
./bin/agent register   # 退出码 2 + 提示未实现
./bin/agent run        # 同上
```

协议端点骨架：`POST /agent/v1/...`（见实现规划）；API 现仅暴露 `GET /agent/v1/ping`。

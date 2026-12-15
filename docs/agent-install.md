# Agent 二进制安装指引

> Compose **默认不含** Agent。日常请在宿主机（或独立机器）按本文安装；本地体验可用 `docker compose --profile demo up`。

## 为何不在默认 Compose？

冻结决策：避免「Compose 一键起」误以为开箱即有 CI。Agent 按标签领取任务，适合装在构建机上。

## 安装步骤

1. **获取二进制**
   - Release：下载对应 OS/Arch 的 `agent`（linux/darwin/windows · amd64/arm64）
   - 本地开发：

     ```bash
     make agent
     # 产物 ./bin/agent
     ```

2. **创建注册令牌**  
   在 UI「项目设置 → Agent 池」点击「创建注册令牌」（需项目 admin），或调用：

   ```bash
   curl -X POST -H "Cookie: aidevops_session=…" \
     http://127.0.0.1:8080/api/v1/projects/{key}/agent-registration-tokens
   ```

   令牌 **24 小时有效、一次性**；明文仅返回一次。

3. **注册**

   ```bash
   ./bin/agent register \
     --url http://127.0.0.1:8080 \
     --token <registration-token> \
     --name build-1 \
     --labels linux
   ```

   配置写入 `~/.ai-devops-agent/config.json`（可用 `--config` / `AGENT_CONFIG` 覆盖）。

4. **运行**

   ```bash
   ./bin/agent run
   ```

   Agent 长轮询 `POST /agent/v1/jobs/poll`，领取后按步骤执行 checkout / bash / publish，并回传日志与产物。

5. **可选 systemd**  
   参见 [`deploy/agent/ai-devops-agent.service`](../deploy/agent/ai-devops-agent.service)。

## 协议端点

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/agent/v1/register` | 注册令牌 → agent_id + 运行 token |
| POST | `/agent/v1/heartbeat` | Bearer；online/busy |
| POST | `/agent/v1/jobs/poll` | 长轮询（约 25s）；204 无任务 |
| POST | `/agent/v1/jobs/{id}/steps/{n}/log` | 追加日志 |
| POST | `/agent/v1/jobs/{id}/steps/{n}/complete` | 退出码（幂等） |
| POST | `/agent/v1/jobs/{id}/artifacts` | multipart 上传产物 |
| POST | `/agent/v1/jobs/{id}/complete` | 终态（幂等） |

Git clone 使用 Agent token 作为 HTTP Basic 密码（只读）。

## 标签匹配

管道 YAML `agent.labels` 须被 Agent 标签 **全部覆盖**（空标签 = 任意 Agent）。示例 hello 管道要求 `linux`。

## Compose demo profile

```bash
docker compose --profile demo up -d
```

仅供体验；生产请用宿主机二进制。

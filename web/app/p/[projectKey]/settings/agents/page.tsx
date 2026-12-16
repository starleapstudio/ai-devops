"use client";

import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import {
  Alert,
  App,
  Button,
  Empty,
  Input,
  Space,
  Steps,
  Table,
  Tag,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Agent = {
  id: number;
  name: string;
  labels: string[];
  status: string;
  lastHeartbeatAt?: string;
};

type CreatedToken = {
  token: string;
  tokenPrefix: string;
  expiresAt?: string;
};

const statusColor: Record<string, string> = {
  online: "success",
  busy: "processing",
  offline: "default",
};

export default function SettingsAgentsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message } = App.useApp();
  const [agents, setAgents] = useState<Agent[]>([]);
  const [loading, setLoading] = useState(true);
  const [token, setToken] = useState("");
  const [creating, setCreating] = useState(false);
  const apiBase =
    typeof window !== "undefined" ? window.location.origin : "https://your-host";

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiGet<{ items: Agent[] }>(
        `/api/v1/projects/${projectKey}/agents`,
      );
      setAgents(res.items || []);
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [projectKey, message]);

  useEffect(() => {
    void load();
    const t = setInterval(() => void load(), 10000);
    return () => clearInterval(t);
  }, [load]);

  const createToken = async () => {
    setCreating(true);
    try {
      const tok = await apiSend<CreatedToken>(
        `/api/v1/projects/${projectKey}/agent-registration-tokens`,
        "POST",
        {},
      );
      setToken(tok.token);
      message.success("已创建注册令牌（仅显示一次）");
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "创建失败（需 admin）");
    } finally {
      setCreating(false);
    }
  };

  return (
    <div>
      <Typography.Title level={3}>项目设置 · Agent 池</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/secrets`}>Secrets</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Alert
        type="warning"
        showIcon
        style={{ marginBottom: 16 }}
        message="Agent 默认不随 Compose 启动"
        description="请按下列步骤在宿主机安装二进制；可选 docker compose --profile demo up 仅供本地体验。"
      />
      <Steps
        direction="vertical"
        size="small"
        current={token ? 2 : 1}
        items={[
          {
            title: "下载对应 OS/Arch 的 agent 二进制",
            description: "本地开发可 make agent，产物在 ./bin/agent",
          },
          {
            title: "创建注册令牌",
            description: (
              <Space direction="vertical" style={{ width: "100%" }}>
                <Button type="primary" loading={creating} onClick={() => void createToken()}>
                  创建注册令牌（24h，一次性）
                </Button>
                {token ? (
                  <Input.TextArea
                    value={token}
                    readOnly
                    autoSize
                    style={{ fontFamily: "monospace" }}
                  />
                ) : null}
              </Space>
            ),
          },
          {
            title: "注册并运行",
            description: (
              <pre style={{ margin: 0, whiteSpace: "pre-wrap" }}>
                {`./bin/agent register \\
  --url ${apiBase} \\
  --token <registration-token> \\
  --name build-1 \\
  --labels linux
./bin/agent run`}
              </pre>
            ),
          },
        ]}
        style={{ marginBottom: 24 }}
      />
      <Typography.Paragraph>
        详细说明：仓库内 <code>docs/agent-install.md</code>
      </Typography.Paragraph>
      <Table
        rowKey="id"
        loading={loading}
        locale={{ emptyText: <Empty description="尚无已注册 Agent" /> }}
        columns={[
          { title: "名称", dataIndex: "name" },
          {
            title: "标签",
            dataIndex: "labels",
            render: (labels: string[]) => (labels || []).join(", ") || "-",
          },
          {
            title: "状态",
            dataIndex: "status",
            render: (s: string) => <Tag color={statusColor[s] || "default"}>{s}</Tag>,
          },
          {
            title: "最近心跳",
            dataIndex: "lastHeartbeatAt",
            render: (v?: string) => v || "-",
          },
        ]}
        dataSource={agents}
      />
    </div>
  );
}

"use client";

import { Alert, Empty, List, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function PipelineRunPage() {
  const { projectKey, runId } = useParams<{ projectKey: string; runId: string }>();

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/pipelines`}>← 管道</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>运行 #{runId}</Typography.Title>
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        message="等待 Agent 领取任务…"
        description={
          <>
            若长时间排队，请前往{" "}
            <Link href={`/p/${projectKey}/settings/agents`}>项目设置 → Agent 池</Link>{" "}
            按文档安装二进制（Compose 默认不含 Agent）。
          </>
        }
      />
      <Typography.Title level={5}>步骤</Typography.Title>
      <List locale={{ emptyText: <Empty description="尚无步骤" /> }} dataSource={[]} />
      <Typography.Title level={5}>日志</Typography.Title>
      <pre
        style={{
          background: "#111",
          color: "#ddd",
          padding: 12,
          minHeight: 160,
          overflow: "auto",
          borderRadius: 6,
        }}
      >
        {"# 日志流待接入\n"}
      </pre>
      <Typography.Title level={5}>产物</Typography.Title>
      <Empty description="暂无产物" />
    </div>
  );
}

"use client";

import { Alert, Button, Space, Tabs, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function PullDetailPage() {
  const { projectKey, repo, n } = useParams<{
    projectKey: string;
    repo: string;
    n: string;
  }>();

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls`}>← 拉取请求</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>
        !{n} 拉取请求详情（骨架）
      </Typography.Title>
      <Space style={{ marginBottom: 16 }}>
        <Button type="primary" disabled>
          变基并快进合并
        </Button>
        <Button danger disabled>
          放弃
        </Button>
      </Space>
      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        message="合并策略（冻结）"
        description="将源分支变基到目标分支 tip 后快进；不提供 squash / merge commit。"
      />
      <Tabs
        items={[
          { key: "overview", label: "概述", children: <Typography.Text type="secondary">描述与关联待接入</Typography.Text> },
          { key: "files", label: "文件", children: <Typography.Text type="secondary">Diff 待接入</Typography.Text> },
          { key: "checks", label: "检查", children: <Typography.Text type="secondary">管道状态（Phase 1）</Typography.Text> },
        ]}
      />
    </div>
  );
}

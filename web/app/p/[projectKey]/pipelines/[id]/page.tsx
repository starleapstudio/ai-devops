"use client";

import { Button, Descriptions, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function PipelineDefPage() {
  const { projectKey, id } = useParams<{ projectKey: string; id: string }>();

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/pipelines`}>← 管道</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>管道定义 #{id}</Typography.Title>
      <Descriptions bordered column={1} size="small" style={{ marginBottom: 16 }}>
        <Descriptions.Item label="YAML 路径">pipeline.yml</Descriptions.Item>
        <Descriptions.Item label="默认分支">main</Descriptions.Item>
      </Descriptions>
      <Button type="primary" disabled>
        手动运行（待接入）
      </Button>
    </div>
  );
}

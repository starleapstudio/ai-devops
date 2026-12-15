"use client";

import { Button, Form, Input, Select, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function NewPullPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();

  return (
    <div style={{ maxWidth: 720 }}>
      <Typography.Title level={3}>新建拉取请求</Typography.Title>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls`}>← 返回列表</Link>
      </Typography.Paragraph>
      <Form layout="vertical">
        <Form.Item label="源分支" name="source" rules={[{ required: true }]}>
          <Select options={[]} placeholder="选择分支" />
        </Form.Item>
        <Form.Item label="目标分支" name="target" rules={[{ required: true }]}>
          <Select options={[{ value: "main", label: "main" }]} />
        </Form.Item>
        <Form.Item label="标题" name="title" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item label="描述" name="description">
          <Input.TextArea rows={6} placeholder="鼓励写 #编号；关联不会自动改工作项状态" />
        </Form.Item>
        <Button type="primary" disabled>
          创建（Phase 1 完整实现）
        </Button>
      </Form>
    </div>
  );
}

"use client";

import { Button, Form, Input, InputNumber, Select, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function NewWorkItemPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div style={{ maxWidth: 720 }}>
      <Typography.Title level={3}>新建工作项</Typography.Title>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/boards`}>← 返回列表</Link>
      </Typography.Paragraph>
      <Form layout="vertical" initialValues={{ state: "New", priority: 2 }}>
        <Form.Item label="类型" name="type" rules={[{ required: true }]}>
          <Select
            options={[
              { value: "Feature", label: "Feature" },
              { value: "UserStory", label: "User Story" },
              { value: "Bug", label: "Bug" },
              { value: "Support", label: "Support" },
            ]}
          />
        </Form.Item>
        <Form.Item label="标题" name="title" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item label="描述" name="description">
          <Input.TextArea rows={6} placeholder="支持 Markdown；可用 #编号 关联（不自动改状态）" />
        </Form.Item>
        <Form.Item label="优先级" name="priority">
          <InputNumber min={1} max={4} />
        </Form.Item>
        <Button type="primary" disabled>
          创建（API 待实现）
        </Button>
      </Form>
    </div>
  );
}

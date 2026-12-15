"use client";

import { Form, Input, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function SettingsGeneralPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div style={{ maxWidth: 640 }}>
      <Typography.Title level={3}>项目设置 · 常规</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Form layout="vertical" initialValues={{ key: projectKey }}>
        <Form.Item label="名称" name="name">
          <Input disabled placeholder="待接入" />
        </Form.Item>
        <Form.Item label="标识 (key)" name="key">
          <Input disabled />
        </Form.Item>
        <Form.Item label="描述" name="description">
          <Input.TextArea disabled rows={3} />
        </Form.Item>
      </Form>
    </div>
  );
}

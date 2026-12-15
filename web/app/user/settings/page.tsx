"use client";

import { Card, Tabs, Typography } from "antd";
import Link from "next/link";

export default function UserSettingsPage() {
  return (
    <div style={{ maxWidth: 960, margin: "24px auto", paddingInline: 16 }}>
      <Typography.Title level={3}>用户设置</Typography.Title>
      <Typography.Paragraph>
        <Link href="/projects">← 返回项目列表</Link>
      </Typography.Paragraph>
      <Card>
        <Tabs
          items={[
            {
              key: "profile",
              label: "个人资料",
              children: <Typography.Text type="secondary">资料编辑待接入 API</Typography.Text>,
            },
            {
              key: "pat",
              label: "个人访问令牌 (PAT)",
              children: (
                <Typography.Text type="secondary">
                  创建时将一次性展示明文；关闭后不可再看（待实现）
                </Typography.Text>
              ),
            },
            {
              key: "ssh",
              label: "SSH 公钥",
              children: <Typography.Text type="secondary">Phase 1</Typography.Text>,
            },
          ]}
        />
      </Card>
    </div>
  );
}

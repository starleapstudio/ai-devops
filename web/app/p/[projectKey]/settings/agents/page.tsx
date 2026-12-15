"use client";

import { Alert, Empty, Steps, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function SettingsAgentsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div>
      <Typography.Title level={3}>项目设置 · Agent 池</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Alert
        type="warning"
        showIcon
        style={{ marginBottom: 16 }}
        message="Agent 默认不随 Compose 启动"
        description="请按文档安装二进制；可选 demo profile 仅供本地体验。"
      />
      <Steps
        direction="vertical"
        size="small"
        current={-1}
        items={[
          { title: "下载对应 OS/Arch 的 agent 二进制（Release）" },
          { title: "在此创建注册令牌（UI 待实现）" },
          {
            title: "注册并运行",
            description: "./agent register --url … --token … && ./agent run",
          },
        ]}
        style={{ marginBottom: 24 }}
      />
      <Typography.Paragraph>
        详细说明：仓库内 <code>docs/agent-install.md</code>
      </Typography.Paragraph>
      <Table
        rowKey="id"
        locale={{ emptyText: <Empty description="尚无已注册 Agent" /> }}
        columns={[
          { title: "名称", dataIndex: "name" },
          { title: "标签", dataIndex: "labels" },
          { title: "状态", dataIndex: "status" },
          { title: "最近心跳", dataIndex: "heartbeat" },
        ]}
        dataSource={[]}
      />
    </div>
  );
}

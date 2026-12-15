"use client";

import { Button, Empty, Space, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function SettingsMembersPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div>
      <Typography.Title level={3}>项目设置 · 成员</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Space style={{ marginBottom: 16 }}>
        <Button type="primary" disabled>
          添加成员
        </Button>
      </Space>
      <Table
        rowKey="userId"
        locale={{ emptyText: <Empty description="暂无成员数据" /> }}
        columns={[
          { title: "用户", dataIndex: "user" },
          { title: "角色", dataIndex: "role" },
        ]}
        dataSource={[]}
      />
    </div>
  );
}

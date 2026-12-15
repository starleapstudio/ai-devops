"use client";

import { Empty, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function SettingsReposPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div>
      <Typography.Title level={3}>项目设置 · 仓库权限</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
      </Typography.Paragraph>
      <Typography.Paragraph type="secondary">
        按仓覆盖用户 read/write/admin（Phase 1）。
      </Typography.Paragraph>
      <Table
        rowKey="id"
        locale={{ emptyText: <Empty description="暂无覆盖规则" /> }}
        columns={[
          { title: "仓库", dataIndex: "repo" },
          { title: "用户", dataIndex: "user" },
          { title: "级别", dataIndex: "level" },
        ]}
        dataSource={[]}
      />
    </div>
  );
}

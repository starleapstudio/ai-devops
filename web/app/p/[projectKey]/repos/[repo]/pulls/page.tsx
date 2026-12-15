"use client";

import { Button, Empty, Space, Tabs, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function PullsPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();

  const table = (
    <Table
      rowKey="number"
      locale={{ emptyText: <Empty description="暂无拉取请求" /> }}
      columns={[
        { title: "编号", dataIndex: "number", width: 80 },
        { title: "标题", dataIndex: "title" },
        { title: "源 → 目标", dataIndex: "branches", width: 200 },
        { title: "作者", dataIndex: "author", width: 120 },
        { title: "更新时间", dataIndex: "updatedAt", width: 180 },
      ]}
      dataSource={[]}
    />
  );

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          {repo} / 拉取请求
        </Typography.Title>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls/new`}>
          <Button type="primary">新建拉取请求</Button>
        </Link>
      </Space>
      <Tabs
        items={[
          { key: "mine_created", label: "我创建", children: table },
          { key: "mine_assigned", label: "分配给我", children: table },
          { key: "active", label: "活动", children: table },
          { key: "completed", label: "已完成", children: table },
          { key: "abandoned", label: "已放弃", children: table },
        ]}
      />
    </div>
  );
}

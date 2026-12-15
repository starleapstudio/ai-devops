"use client";

import { Empty, Tabs, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function PipelinesPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  const runs = (
    <Table
      rowKey="id"
      locale={{ emptyText: <Empty description="暂无运行" /> }}
      columns={[
        {
          title: "运行 #",
          dataIndex: "id",
          render: (id: string) => (
            <Link href={`/p/${projectKey}/pipelines/runs/${id}`}>{id}</Link>
          ),
        },
        { title: "管道名", dataIndex: "name" },
        { title: "状态", dataIndex: "status" },
        { title: "分支 / SHA", dataIndex: "ref" },
        { title: "触发", dataIndex: "trigger" },
        { title: "开始时间", dataIndex: "startedAt" },
      ]}
      dataSource={[]}
    />
  );

  return (
    <div>
      <Typography.Title level={3}>管道</Typography.Title>
      <Typography.Paragraph>
        定义示例入口：{" "}
        <Link href={`/p/${projectKey}/pipelines/1`}>/pipelines/1</Link>
      </Typography.Paragraph>
      <Tabs
        items={[
          { key: "recent", label: "最近", children: runs },
          { key: "all", label: "全部", children: runs },
        ]}
      />
    </div>
  );
}

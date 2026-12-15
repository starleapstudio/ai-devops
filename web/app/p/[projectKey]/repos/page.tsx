"use client";

import { Button, Empty, Space, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function ReposPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          仓库
        </Typography.Title>
        <Button type="primary" disabled>
          新建仓库
        </Button>
      </Space>
      <Table
        rowKey="name"
        locale={{ emptyText: <Empty description="尚无仓库" /> }}
        columns={[
          {
            title: "名称",
            dataIndex: "name",
            render: (name: string) => (
              <Link href={`/p/${projectKey}/repos/${name}/files`}>{name}</Link>
            ),
          },
          { title: "默认分支", dataIndex: "defaultBranch" },
        ]}
        dataSource={[]}
        pagination={false}
      />
      <Typography.Paragraph type="secondary" style={{ marginTop: 16 }}>
        示例：{" "}
        <Link href={`/p/${projectKey}/repos/app/files`}>/repos/app/files</Link>
      </Typography.Paragraph>
    </div>
  );
}

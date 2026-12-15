"use client";

import { Empty, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function RepoCommitsPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/repos/${repo}/files`}>← 文件</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>{repo} / 提交</Typography.Title>
      <Table
        rowKey="sha"
        locale={{ emptyText: <Empty description="暂无提交" /> }}
        columns={[
          { title: "SHA", dataIndex: "sha", width: 100 },
          { title: "消息", dataIndex: "message" },
          { title: "作者", dataIndex: "author", width: 140 },
          { title: "时间", dataIndex: "time", width: 180 },
        ]}
        dataSource={[]}
      />
    </div>
  );
}

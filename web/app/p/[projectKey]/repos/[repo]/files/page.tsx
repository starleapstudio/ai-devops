"use client";

import { Button, Empty, Popover, Select, Space, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function RepoFilesPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();

  return (
    <div>
      <Space style={{ marginBottom: 16 }} wrap>
        <Typography.Title level={3} style={{ margin: 0 }}>
          {repo} / 文件
        </Typography.Title>
        <Select defaultValue="main" style={{ width: 140 }} options={[{ value: "main", label: "main" }]} />
        <Popover
          title="克隆（HTTPS）"
          content={
            <div style={{ maxWidth: 360 }}>
              <Typography.Paragraph copyable>
                {`https://host/git/${projectKey}/${repo}.git`}
              </Typography.Paragraph>
              <Typography.Text type="secondary">
                使用用户设置中的 PAT 作为密码；用户名任意。
              </Typography.Text>
            </div>
          }
        >
          <Button>克隆</Button>
        </Popover>
        <Link href={`/p/${projectKey}/repos/${repo}/commits`}>提交</Link>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls`}>拉取请求</Link>
      </Space>
      <Empty description="文件树待接入 Git 浏览 API" />
    </div>
  );
}

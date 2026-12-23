"use client";

import { DiffView } from "@/components/DiffView";
import { HashText } from "@/components/HashText";
import { ApiError, apiGet } from "@/lib/api/client";
import { App, Empty, Space, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Commit = {
  sha: string;
  message: string;
  author: string;
  email: string;
  time: string;
};

export default function CommitDetailPage() {
  const { projectKey, repo, sha } = useParams<{
    projectKey: string;
    repo: string;
    sha: string;
  }>();
  const search = useSearchParams();
  const router = useRouter();
  const { message } = App.useApp();
  const ref = search.get("ref") || "";
  const [commit, setCommit] = useState<Commit | null>(null);
  const [diff, setDiff] = useState("");
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [info, df] = await Promise.all([
        apiGet<Commit>(
          `/api/v1/projects/${projectKey}/repos/${repo}/commits/${encodeURIComponent(sha)}`,
        ),
        apiGet<{ diff: string }>(
          `/api/v1/projects/${projectKey}/repos/${repo}/commits/${encodeURIComponent(sha)}/diff`,
        ),
      ]);
      setCommit(info);
      setDiff(df.diff || "");
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [message, projectKey, repo, router, sha]);

  useEffect(() => {
    void load();
  }, [load]);

  const listHref = `/p/${projectKey}/repos/${repo}/commits${ref ? `?ref=${encodeURIComponent(ref)}` : ""}`;

  if (loading && !commit) {
    return <Typography.Text type="secondary">加载中…</Typography.Text>;
  }
  if (!commit) {
    return <Empty description="提交不存在" />;
  }

  return (
    <div>
      <Typography.Paragraph>
        <Link href={listHref}>← 提交</Link>
      </Typography.Paragraph>
      <Typography.Title level={3} style={{ marginBottom: 8 }}>
        {commit.sha.slice(0, 7)}
      </Typography.Title>
      <Typography.Paragraph>
        <HashText text={commit.message} projectKey={projectKey} />
      </Typography.Paragraph>
      <Space style={{ marginBottom: 16 }} wrap>
        <Typography.Text type="secondary">
          {commit.author} · {new Date(commit.time).toLocaleString()}
        </Typography.Text>
        <Typography.Text code copyable>
          {commit.sha}
        </Typography.Text>
      </Space>
      <Typography.Title level={5}>文件变更</Typography.Title>
      {diff ? <DiffView diff={diff} maxHeight={720} /> : <Empty description="无变更或无法计算 diff" />}
    </div>
  );
}

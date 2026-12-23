"use client";

import { HashText } from "@/components/HashText";
import { ApiError, apiGet } from "@/lib/api/client";
import { App, Empty, Select, Space, Table, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Repo = { defaultBranch: string };
type Branch = { name: string };
type Commit = {
  sha: string;
  message: string;
  author: string;
  email: string;
  time: string;
};

export default function RepoCommitsPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();
  const search = useSearchParams();
  const router = useRouter();
  const { message } = App.useApp();
  const refQ = search.get("ref") || "";

  const [ref, setRef] = useState(refQ);
  const [branches, setBranches] = useState<Branch[]>([]);
  const [items, setItems] = useState<Commit[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const m = await apiGet<Repo>(`/api/v1/projects/${projectKey}/repos/${repo}`);
      const br = await apiGet<{ items: Branch[] }>(
        `/api/v1/projects/${projectKey}/repos/${repo}/branches`,
      );
      setBranches(br.items || []);
      const useRef = refQ || m.defaultBranch || "main";
      setRef(useRef);
      const res = await apiGet<{ items: Commit[] }>(
        `/api/v1/projects/${projectKey}/repos/${repo}/commits?ref=${encodeURIComponent(useRef)}`,
      );
      setItems(res.items || []);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [message, projectKey, refQ, repo, router]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/repos/${repo}/files?ref=${encodeURIComponent(ref)}`}>
          ← 文件
        </Link>
      </Typography.Paragraph>
      <Space style={{ marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          {repo} / 提交
        </Typography.Title>
        <Select
          style={{ width: 160 }}
          value={ref || undefined}
          options={(branches.length ? branches : [{ name: ref || "main" }]).map((b) => ({
            value: b.name,
            label: b.name,
          }))}
          onChange={(v) => {
            router.push(
              `/p/${projectKey}/repos/${repo}/commits?ref=${encodeURIComponent(v)}`,
            );
          }}
        />
      </Space>
      <Table
        rowKey="sha"
        loading={loading}
        locale={{ emptyText: <Empty description="暂无提交" /> }}
        columns={[
          {
            title: "SHA",
            dataIndex: "sha",
            width: 100,
            render: (sha: string) => (
              <Link
                href={`/p/${projectKey}/repos/${repo}/commits/${sha}${ref ? `?ref=${encodeURIComponent(ref)}` : ""}`}
              >
                {sha.slice(0, 7)}
              </Link>
            ),
          },
          {
            title: "消息",
            dataIndex: "message",
            render: (msg: string) => (
              <HashText text={msg.split("\n")[0]} projectKey={projectKey} />
            ),
          },
          { title: "作者", dataIndex: "author", width: 140 },
          {
            title: "时间",
            dataIndex: "time",
            width: 200,
            render: (t: string) => new Date(t).toLocaleString(),
          },
        ]}
        dataSource={items}
        pagination={{ pageSize: 20 }}
      />
    </div>
  );
}

"use client";

import { CodeHighlight } from "@/components/CodeHighlight";
import { ApiError, apiGet } from "@/lib/api/client";
import {
  App,
  Breadcrumb,
  Button,
  Empty,
  Popover,
  Select,
  Space,
  Table,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useMemo, useState } from "react";

type Repo = {
  name: string;
  defaultBranch: string;
  cloneUrl: string;
  sshCloneUrl?: string;
};

type Branch = { name: string; sha: string; isHead: boolean };
type TreeEntry = {
  name: string;
  path: string;
  type: "tree" | "blob";
  size?: number;
  lastCommitSha?: string;
  lastCommitMessage?: string;
  lastCommitTime?: string;
};

type Blob = {
  path: string;
  size: number;
  isBinary: boolean;
  content?: string;
  tooLarge?: boolean;
};

export default function RepoFilesPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();
  const search = useSearchParams();
  const router = useRouter();
  const { message } = App.useApp();

  const ref = search.get("ref") || "";
  const path = search.get("path") || "";

  const [meta, setMeta] = useState<Repo | null>(null);
  const [branches, setBranches] = useState<Branch[]>([]);
  const [entries, setEntries] = useState<TreeEntry[]>([]);
  const [blob, setBlob] = useState<Blob | null>(null);
  const [loading, setLoading] = useState(true);
  const [currentRef, setCurrentRef] = useState(ref);

  const load = useCallback(async () => {
    setLoading(true);
    setBlob(null);
    try {
      const m = await apiGet<Repo>(`/api/v1/projects/${projectKey}/repos/${repo}`);
      setMeta(m);
      const br = await apiGet<{ items: Branch[] }>(
        `/api/v1/projects/${projectKey}/repos/${repo}/branches`,
      );
      setBranches(br.items || []);
      const useRef = ref || m.defaultBranch || "main";
      setCurrentRef(useRef);

      // If path points to a file, show blob; else tree.
      // Heuristic: try tree first; if 404 and path set, try blob.
      if (path) {
        try {
          const tree = await apiGet<{ entries: TreeEntry[] }>(
            `/api/v1/projects/${projectKey}/repos/${repo}/tree?ref=${encodeURIComponent(useRef)}&path=${encodeURIComponent(path)}`,
          );
          setEntries(tree.entries || []);
        } catch (e) {
          if (e instanceof ApiError && e.status === 404) {
            const b = await apiGet<Blob>(
              `/api/v1/projects/${projectKey}/repos/${repo}/blob?ref=${encodeURIComponent(useRef)}&path=${encodeURIComponent(path)}`,
            );
            setBlob(b);
            setEntries([]);
          } else {
            throw e;
          }
        }
      } else {
        const tree = await apiGet<{ entries: TreeEntry[] }>(
          `/api/v1/projects/${projectKey}/repos/${repo}/tree?ref=${encodeURIComponent(useRef)}`,
        );
        setEntries(tree.entries || []);
      }
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [message, path, projectKey, ref, repo, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const crumbs = useMemo(() => {
    const parts = path ? path.split("/").filter(Boolean) : [];
    const items = [
      {
        title: (
          <Link href={`/p/${projectKey}/repos/${repo}/files?ref=${encodeURIComponent(currentRef)}`}>
            {repo}
          </Link>
        ),
      },
    ];
    let acc = "";
    for (const part of parts) {
      acc = acc ? `${acc}/${part}` : part;
      const p = acc;
      items.push({
        title: (
          <Link
            href={`/p/${projectKey}/repos/${repo}/files?ref=${encodeURIComponent(currentRef)}&path=${encodeURIComponent(p)}`}
          >
            {part}
          </Link>
        ),
      });
    }
    return items;
  }, [currentRef, path, projectKey, repo]);

  const setQuery = (nextRef: string, nextPath: string) => {
    const q = new URLSearchParams();
    q.set("ref", nextRef);
    if (nextPath) q.set("path", nextPath);
    router.push(`/p/${projectKey}/repos/${repo}/files?${q.toString()}`);
  };

  return (
    <div>
      <Space style={{ marginBottom: 16 }} wrap>
        <Typography.Title level={3} style={{ margin: 0 }}>
          {repo} / 文件
        </Typography.Title>
        <Select
          style={{ width: 160 }}
          value={currentRef || undefined}
          placeholder="分支"
          options={(branches.length
            ? branches
            : [{ name: meta?.defaultBranch || "main", sha: "", isHead: true }]
          ).map((b) => ({ value: b.name, label: b.name }))}
          onChange={(v) => setQuery(v, "")}
        />
        <Popover
          title="克隆"
          content={
            <div style={{ maxWidth: 480 }}>
              <Typography.Text strong>HTTPS</Typography.Text>
              <Typography.Paragraph copyable={{ text: meta?.cloneUrl || "" }}>
                {meta?.cloneUrl || "…"}
              </Typography.Paragraph>
              <Typography.Text type="secondary">
                用户名任意，密码使用「用户设置 → PAT」。需含 repo:read / repo:write。
              </Typography.Text>
              <Typography.Paragraph strong style={{ marginTop: 12, marginBottom: 4 }}>
                SSH
              </Typography.Paragraph>
              <Typography.Paragraph copyable={{ text: meta?.sshCloneUrl || "" }}>
                {meta?.sshCloneUrl || "…"}
              </Typography.Paragraph>
              <Typography.Text type="secondary">
                使用「用户设置 → SSH 公钥」已登记的密钥；登录名 git。权限与仓库 ACL 一致。
              </Typography.Text>
            </div>
          }
        >
          <Button>克隆</Button>
        </Popover>
        <Link href={`/p/${projectKey}/repos/${repo}/commits?ref=${encodeURIComponent(currentRef)}`}>
          提交
        </Link>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls`}>拉取请求</Link>
      </Space>

      <Breadcrumb items={crumbs} style={{ marginBottom: 16 }} />

      {blob ? (
        <div>
          {blob.tooLarge ? (
            <Empty description="文件过大（超过 2MiB），请本地 clone 查看" />
          ) : blob.isBinary ? (
            <Empty description="二进制文件，请本地 clone 查看" />
          ) : (
            <CodeHighlight code={blob.content || ""} filename={blob.path} maxHeight={720} />
          )}
        </div>
      ) : (
        <Table
          rowKey="path"
          loading={loading}
          locale={{
            emptyText: (
              <Empty description="空仓库或尚无文件。请用 PAT 推送首个提交。" />
            ),
          }}
          columns={[
            {
              title: "名称",
              dataIndex: "name",
              render: (_: string, row: TreeEntry) => (
                <Link
                  href={`/p/${projectKey}/repos/${repo}/files?ref=${encodeURIComponent(currentRef)}&path=${encodeURIComponent(row.path)}`}
                >
                  {row.type === "tree" ? `${row.name}/` : row.name}
                </Link>
              ),
            },
            {
              title: "类型",
              dataIndex: "type",
              width: 100,
              render: (t: string) => (t === "tree" ? "目录" : "文件"),
            },
            {
              title: "大小",
              dataIndex: "size",
              width: 120,
              render: (s?: number) => (s ? `${s} B` : "—"),
            },
            {
              title: "最近提交",
              dataIndex: "lastCommitMessage",
              render: (_: unknown, row: TreeEntry) =>
                row.lastCommitMessage ? (
                  <Link
                    href={`/p/${projectKey}/repos/${repo}/commits/${row.lastCommitSha || ""}?ref=${encodeURIComponent(currentRef)}`}
                  >
                    {row.lastCommitMessage}
                    {row.lastCommitTime
                      ? ` · ${new Date(row.lastCommitTime).toLocaleString()}`
                      : ""}
                  </Link>
                ) : (
                  "—"
                ),
            },
          ]}
          dataSource={entries}
          pagination={false}
        />
      )}
    </div>
  );
}

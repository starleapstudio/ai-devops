"use client";

import { useProjectRole } from "@/hooks/useProjectRole";
import { ApiError, apiGet } from "@/lib/api/client";
import { READER_HINT } from "@/lib/format";
import { App, Button, Empty, Space, Table, Tabs, Tag, Tooltip, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Pull = {
  number: number;
  title: string;
  sourceBranch: string;
  targetBranch: string;
  authorName: string;
  status: string;
  updatedAt: string;
  checkStatus?: string;
};

const checkColor: Record<string, string> = {
  failed: "#ff4d4f",
  running: "#1677ff",
  succeeded: "#52c41a",
  none: "#d9d9d9",
};

const FILTERS: { key: string; label: string }[] = [
  { key: "mine_created", label: "我创建" },
  { key: "mine_assigned", label: "分配给我" },
  { key: "active", label: "活动" },
  { key: "completed", label: "已完成" },
  { key: "abandoned", label: "已放弃" },
];

const statusColor: Record<string, string> = {
  active: "processing",
  completed: "success",
  abandoned: "default",
};

export default function PullsPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();
  const search = useSearchParams();
  const router = useRouter();
  const { message } = App.useApp();
  const filter = search.get("filter") || "active";
  const { writable } = useProjectRole(projectKey);

  const [items, setItems] = useState<Pull[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiGet<{ items: Pull[] }>(
        `/api/v1/projects/${projectKey}/repos/${repo}/pulls?filter=${encodeURIComponent(filter)}`,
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
  }, [filter, message, projectKey, repo, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const table = (
    <Table
      rowKey="number"
      loading={loading}
      locale={{ emptyText: <Empty description="暂无拉取请求" /> }}
      columns={[
        {
          title: "编号",
          dataIndex: "number",
          width: 80,
          render: (n: number) => (
            <Link href={`/p/${projectKey}/repos/${repo}/pulls/${n}`}>!{n}</Link>
          ),
        },
        {
          title: "标题",
          dataIndex: "title",
          render: (title: string, row: Pull) => (
            <Link href={`/p/${projectKey}/repos/${repo}/pulls/${row.number}`}>{title}</Link>
          ),
        },
        {
          title: "源 → 目标",
          width: 220,
          render: (_: unknown, row: Pull) => (
            <Typography.Text code>
              {row.sourceBranch} → {row.targetBranch}
            </Typography.Text>
          ),
        },
        { title: "作者", dataIndex: "authorName", width: 120 },
        {
          title: "状态",
          dataIndex: "status",
          width: 100,
          render: (s: string) => <Tag color={statusColor[s] || "default"}>{s}</Tag>,
        },
        {
          title: "检查",
          dataIndex: "checkStatus",
          width: 80,
          render: (s?: string) => {
            const st = s || "none";
            return (
              <span
                title={st}
                style={{
                  display: "inline-block",
                  width: 10,
                  height: 10,
                  borderRadius: "50%",
                  background: checkColor[st] || checkColor.none,
                }}
              />
            );
          },
        },
        {
          title: "更新时间",
          dataIndex: "updatedAt",
          width: 180,
          render: (t: string) => new Date(t).toLocaleString(),
        },
      ]}
      dataSource={items}
      pagination={{ pageSize: 20 }}
    />
  );

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          {repo} / 拉取请求
        </Typography.Title>
        <Tooltip title={writable ? undefined : READER_HINT}>
          <Button
            type="primary"
            disabled={!writable}
            onClick={() => router.push(`/p/${projectKey}/repos/${repo}/pulls/new`)}
          >
            新建拉取请求
          </Button>
        </Tooltip>
      </Space>
      <Tabs
        activeKey={filter}
        onChange={(key) => {
          router.push(`/p/${projectKey}/repos/${repo}/pulls?filter=${encodeURIComponent(key)}`);
        }}
        items={FILTERS.map((f) => ({
          key: f.key,
          label: f.label,
          children: table,
        }))}
      />
    </div>
  );
}

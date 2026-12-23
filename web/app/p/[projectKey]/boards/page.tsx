"use client";

import { ApiError, apiGet, type Project } from "@/lib/api/client";
import {
  App,
  Button,
  Empty,
  Form,
  Select,
  Space,
  Table,
  Tag,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type WorkItem = {
  id: number;
  type: string;
  title: string;
  state: string;
  assigneeName?: string;
  iterationName?: string;
  versionName?: string;
  updatedAt: string;
};

type Iteration = { id: number; name: string };
type Version = { id: number; name: string };
type Member = { userId: number; displayName: string; username: string };

const typeColor: Record<string, string> = {
  Feature: "purple",
  UserStory: "blue",
  Bug: "red",
  Support: "green",
};

export default function BoardsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message } = App.useApp();
  const router = useRouter();
  const [items, setItems] = useState<WorkItem[]>([]);
  const [iterations, setIterations] = useState<Iteration[]>([]);
  const [versions, setVersions] = useState<Version[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [loading, setLoading] = useState(true);
  const [filters, setFilters] = useState<{
    type?: string;
    state?: string;
    iteration?: string;
    version?: string;
    assignee?: string;
  }>({});

  const loadMeta = useCallback(async () => {
    const [iters, vers, mems] = await Promise.all([
      apiGet<{ items: Iteration[] }>(`/api/v1/projects/${projectKey}/iterations`),
      apiGet<{ items: Version[] }>(`/api/v1/projects/${projectKey}/versions`),
      apiGet<{ items: Member[] }>(`/api/v1/projects/${projectKey}/members`),
    ]);
    setIterations(iters.items || []);
    setVersions(vers.items || []);
    setMembers(mems.items || []);
  }, [projectKey]);

  const loadItems = useCallback(async () => {
    setLoading(true);
    try {
      await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      const q = new URLSearchParams();
      if (filters.type) q.set("type", filters.type);
      if (filters.state) q.set("state", filters.state);
      if (filters.iteration) q.set("iteration", filters.iteration);
      if (filters.version) q.set("version", filters.version);
      if (filters.assignee) q.set("assignee", filters.assignee);
      const qs = q.toString();
      const res = await apiGet<{ items: WorkItem[] }>(
        `/api/v1/projects/${projectKey}/work-items${qs ? `?${qs}` : ""}`,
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
  }, [filters, message, projectKey, router]);

  useEffect(() => {
    void loadMeta().catch(() => undefined);
  }, [loadMeta]);

  useEffect(() => {
    void loadItems();
  }, [loadItems]);

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          工作项
        </Typography.Title>
        <Space>
          <Link href={`/p/${projectKey}/boards/iterations`}>迭代</Link>
          <Link href={`/p/${projectKey}/boards/versions`}>版本</Link>
          <Link href={`/p/${projectKey}/boards/new`}>
            <Button type="primary">新建工作项</Button>
          </Link>
        </Space>
      </Space>
      <Form layout="inline" style={{ marginBottom: 16 }}>
        <Form.Item label="类型">
          <Select
            allowClear
            style={{ width: 140 }}
            value={filters.type}
            onChange={(v) => setFilters((f) => ({ ...f, type: v }))}
            options={[
              { value: "Feature", label: "Feature" },
              { value: "UserStory", label: "User Story" },
              { value: "Bug", label: "Bug" },
              { value: "Support", label: "Support" },
            ]}
          />
        </Form.Item>
        <Form.Item label="状态">
          <Select
            allowClear
            style={{ width: 120 }}
            value={filters.state}
            onChange={(v) => setFilters((f) => ({ ...f, state: v }))}
            options={["New", "Active", "Resolved", "Closed"].map((v) => ({
              value: v,
              label: v,
            }))}
          />
        </Form.Item>
        <Form.Item label="迭代">
          <Select
            allowClear
            style={{ width: 160 }}
            value={filters.iteration}
            onChange={(v) => setFilters((f) => ({ ...f, iteration: v }))}
            options={[
              { value: "none", label: "未设置" },
              ...iterations.map((i) => ({ value: String(i.id), label: i.name })),
            ]}
          />
        </Form.Item>
        <Form.Item label="版本">
          <Select
            allowClear
            style={{ width: 140 }}
            value={filters.version}
            onChange={(v) => setFilters((f) => ({ ...f, version: v }))}
            options={[
              { value: "none", label: "未设置" },
              ...versions.map((v) => ({ value: String(v.id), label: v.name })),
            ]}
          />
        </Form.Item>
        <Form.Item label="指派人">
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            style={{ width: 160 }}
            value={filters.assignee}
            onChange={(v) => setFilters((f) => ({ ...f, assignee: v }))}
            options={[
              { value: "none", label: "未指派" },
              ...members.map((m) => ({
                value: String(m.userId),
                label: m.displayName || m.username,
              })),
            ]}
          />
        </Form.Item>
        <Button
          onClick={() => {
            setFilters({});
          }}
        >
          清空
        </Button>
      </Form>
      <Table
        rowKey="id"
        loading={loading}
        locale={{ emptyText: <Empty description="本筛选条件下无工作项" /> }}
        columns={[
          {
            title: "ID",
            dataIndex: "id",
            width: 80,
            render: (id: number) => (
              <Link href={`/p/${projectKey}/boards/${id}`}>#{id}</Link>
            ),
          },
          {
            title: "类型",
            dataIndex: "type",
            width: 110,
            render: (t: string) => <Tag color={typeColor[t] || "default"}>{t}</Tag>,
          },
          {
            title: "标题",
            dataIndex: "title",
            render: (title: string, row: WorkItem) => (
              <Link href={`/p/${projectKey}/boards/${row.id}`}>{title}</Link>
            ),
          },
          {
            title: "状态",
            dataIndex: "state",
            width: 100,
            render: (s: string) => <Tag>{s}</Tag>,
          },
          {
            title: "指派人",
            dataIndex: "assigneeName",
            width: 120,
            render: (n?: string) => n || "—",
          },
          {
            title: "迭代",
            dataIndex: "iterationName",
            width: 120,
            render: (n?: string) => n || "—",
          },
          {
            title: "版本",
            dataIndex: "versionName",
            width: 100,
            render: (n?: string) => n || "—",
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
    </div>
  );
}

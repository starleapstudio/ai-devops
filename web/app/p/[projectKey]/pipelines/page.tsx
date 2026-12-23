"use client";

import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { formatDuration } from "@/lib/format";
import {
  App,
  Button,
  Empty,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Tabs,
  Table,
  Tag,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Pipeline = {
  id: number;
  name: string;
  repoId: number;
  repoName?: string;
  yamlPath: string;
  defaultBranch: string;
};

type Run = {
  id: number;
  pipelineId: number;
  pipelineName?: string;
  status: string;
  trigger: string;
  commitSha: string;
  branch: string;
  startedAt?: string;
  finishedAt?: string;
  createdAt: string;
};

type Repo = { id: number; name: string; defaultBranch: string };

const statusColor: Record<string, string> = {
  queued: "default",
  running: "processing",
  succeeded: "success",
  failed: "error",
  canceled: "warning",
};

export default function PipelinesPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message } = App.useApp();
  const [pipelines, setPipelines] = useState<Pipeline[]>([]);
  const [runs, setRuns] = useState<Run[]>([]);
  const [repos, setRepos] = useState<Repo[]>([]);
  const [loading, setLoading] = useState(true);
  const [scope, setScope] = useState<"recent" | "all">("recent");
  const [open, setOpen] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [p, r, reposRes] = await Promise.all([
        apiGet<{ items: Pipeline[] }>(`/api/v1/projects/${projectKey}/pipelines`),
        apiGet<{ items: Run[] }>(
          `/api/v1/projects/${projectKey}/pipelines/runs?scope=${scope}`,
        ),
        apiGet<{ items: Repo[] }>(`/api/v1/projects/${projectKey}/repos`),
      ]);
      setPipelines(p.items || []);
      setRuns(r.items || []);
      setRepos(reposRes.items || []);
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [projectKey, scope, message]);

  useEffect(() => {
    void load();
  }, [load]);

  const runsTable = (
    <Table
      rowKey="id"
      loading={loading}
      locale={{ emptyText: <Empty description="暂无运行" /> }}
      columns={[
        {
          title: "运行 #",
          dataIndex: "id",
          render: (id: number) => (
            <Link href={`/p/${projectKey}/pipelines/runs/${id}`}>{id}</Link>
          ),
        },
        {
          title: "管道名",
          dataIndex: "pipelineName",
          render: (name: string, row: Run) => (
            <Link href={`/p/${projectKey}/pipelines/${row.pipelineId}`}>
              {name || row.pipelineId}
            </Link>
          ),
        },
        {
          title: "状态",
          dataIndex: "status",
          render: (s: string) => <Tag color={statusColor[s] || "default"}>{s}</Tag>,
        },
        {
          title: "分支 / SHA",
          render: (_: unknown, row: Run) =>
            `${row.branch} / ${row.commitSha?.slice(0, 7) || "-"}`,
        },
        { title: "触发", dataIndex: "trigger" },
        {
          title: "开始时间",
          dataIndex: "startedAt",
          render: (v: string | undefined, row: Run) =>
            new Date(v || row.createdAt).toLocaleString(),
        },
        {
          title: "时长",
          render: (_: unknown, row: Run) =>
            formatDuration(row.startedAt, row.finishedAt, row.createdAt),
        },
      ]}
      dataSource={runs}
    />
  );

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          管道
        </Typography.Title>
        <Button type="primary" onClick={() => setOpen(true)}>
          新建管道
        </Button>
      </Space>

      <Typography.Title level={5}>定义</Typography.Title>
      <Table
        rowKey="id"
        loading={loading}
        style={{ marginBottom: 24 }}
        locale={{ emptyText: <Empty description="暂无管道定义" /> }}
        columns={[
          {
            title: "名称",
            dataIndex: "name",
            render: (name: string, row: Pipeline) => (
              <Link href={`/p/${projectKey}/pipelines/${row.id}`}>{name}</Link>
            ),
          },
          { title: "仓库", dataIndex: "repoName" },
          { title: "YAML", dataIndex: "yamlPath" },
          { title: "默认分支", dataIndex: "defaultBranch" },
        ]}
        dataSource={pipelines}
        pagination={false}
      />

      <Tabs
        activeKey={scope}
        onChange={(k) => setScope(k as "recent" | "all")}
        items={[
          { key: "recent", label: "最近", children: runsTable },
          { key: "all", label: "全部", children: runsTable },
        ]}
      />

      <Modal
        title="新建管道"
        open={open}
        onCancel={() => setOpen(false)}
        footer={null}
        destroyOnClose
      >
        <Form
          layout="vertical"
          onFinish={async (vals) => {
            try {
              const created = await apiSend<Pipeline>(
                `/api/v1/projects/${projectKey}/pipelines`,
                "POST",
                vals,
              );
              message.success("已创建");
              setOpen(false);
              window.location.href = `/p/${projectKey}/pipelines/${created.id}`;
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "创建失败");
            }
          }}
        >
          <Form.Item name="name" label="名称" rules={[{ required: true }]}>
            <Input placeholder="build" />
          </Form.Item>
          <Form.Item name="repoId" label="仓库" rules={[{ required: true }]}>
            <Select
              options={repos.map((r) => ({ value: r.id, label: r.name }))}
              placeholder="选择仓库"
            />
          </Form.Item>
          <Form.Item name="yamlPath" label="YAML 路径" initialValue="pipeline.yml">
            <Input />
          </Form.Item>
          <Form.Item name="defaultBranch" label="默认分支" initialValue="main">
            <Input />
          </Form.Item>
          <Button type="primary" htmlType="submit" block>
            创建
          </Button>
        </Form>
      </Modal>
    </div>
  );
}

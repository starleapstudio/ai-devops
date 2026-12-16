"use client";

import {
  ApiError,
  apiGet,
  apiSend,
  type Member,
  type Project,
} from "@/lib/api/client";
import {
  App,
  Button,
  Empty,
  Form,
  Modal,
  Select,
  Space,
  Table,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Repo = { id: number; name: string };
type PermRow = {
  repoId: number;
  repoName: string;
  userId: number;
  username: string;
  displayName: string;
  level: string;
};

const levelLabel: Record<string, string> = {
  read: "只读",
  write: "读写",
  admin: "管理",
};

export default function SettingsReposPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message, modal } = App.useApp();
  const router = useRouter();
  const [project, setProject] = useState<Project | null>(null);
  const [repos, setRepos] = useState<Repo[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [items, setItems] = useState<PermRow[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const p = await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      setProject(p);
      const [r, m, perms] = await Promise.all([
        apiGet<{ items: Repo[] }>(`/api/v1/projects/${projectKey}/repos`),
        apiGet<{ items: Member[] }>(`/api/v1/projects/${projectKey}/members`),
        apiGet<{ items: PermRow[] }>(
          `/api/v1/projects/${projectKey}/repo-permissions`,
        ),
      ]);
      setRepos(r.items || []);
      setMembers(m.items || []);
      setItems(perms.items || []);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [message, projectKey, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const isAdmin = project?.myRole === "admin";

  return (
    <div>
      <Typography.Title level={3}>项目设置 · 仓库权限</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/secrets`}>Secrets</Link>
      </Typography.Paragraph>
      <Typography.Paragraph type="secondary">
        默认继承项目角色（admin→管理，developer→读写，reader→只读）。可为单用户上调或下调。
      </Typography.Paragraph>
      <Space style={{ marginBottom: 16 }}>
        <Button
          type="primary"
          disabled={!isAdmin || repos.length === 0}
          onClick={() => setOpen(true)}
        >
          添加覆盖
        </Button>
      </Space>
      <Table
        rowKey={(r) => `${r.repoId}-${r.userId}`}
        loading={loading}
        locale={{ emptyText: <Empty description="暂无覆盖规则" /> }}
        dataSource={items}
        columns={[
          { title: "仓库", dataIndex: "repoName" },
          {
            title: "用户",
            render: (_: unknown, row: PermRow) =>
              row.displayName
                ? `${row.username}（${row.displayName}）`
                : row.username,
          },
          {
            title: "级别",
            dataIndex: "level",
            render: (v: string) => levelLabel[v] || v,
          },
          {
            title: "操作",
            render: (_: unknown, row: PermRow) => (
              <Button
                danger
                size="small"
                disabled={!isAdmin}
                onClick={() => {
                  modal.confirm({
                    title: `移除 ${row.username} 在 ${row.repoName} 的覆盖？`,
                    onOk: async () => {
                      try {
                        await apiSend(
                          `/api/v1/projects/${projectKey}/repos/${row.repoName}/permissions/${row.userId}`,
                          "DELETE",
                        );
                        message.success("已移除");
                        await load();
                      } catch (e) {
                        message.error(
                          e instanceof ApiError ? e.message : "失败",
                        );
                      }
                    },
                  });
                }}
              >
                移除
              </Button>
            ),
          },
        ]}
      />
      <Modal
        title="添加仓库权限覆盖"
        open={open}
        onCancel={() => setOpen(false)}
        confirmLoading={saving}
        onOk={async () => {
          try {
            const values = await form.validateFields();
            setSaving(true);
            await apiSend(
              `/api/v1/projects/${projectKey}/repos/${values.repo}/permissions/${values.userId}`,
              "PUT",
              { level: values.level },
            );
            message.success("已保存");
            setOpen(false);
            form.resetFields();
            await load();
          } catch (e) {
            if (e && typeof e === "object" && "errorFields" in e) return;
            message.error(e instanceof ApiError ? e.message : "保存失败");
          } finally {
            setSaving(false);
          }
        }}
        destroyOnClose
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="repo"
            label="仓库"
            rules={[{ required: true, message: "必选" }]}
          >
            <Select
              options={repos.map((r) => ({ value: r.name, label: r.name }))}
            />
          </Form.Item>
          <Form.Item
            name="userId"
            label="成员"
            rules={[{ required: true, message: "必选" }]}
          >
            <Select
              options={members.map((m) => ({
                value: m.userId,
                label: `${m.username}（${m.role}）`,
              }))}
            />
          </Form.Item>
          <Form.Item
            name="level"
            label="级别"
            rules={[{ required: true, message: "必选" }]}
          >
            <Select
              options={[
                { value: "read", label: "只读" },
                { value: "write", label: "读写" },
                { value: "admin", label: "管理" },
              ]}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

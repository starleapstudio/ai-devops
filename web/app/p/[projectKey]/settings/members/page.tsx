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
  Input,
  Modal,
  Select,
  Space,
  Table,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

const roleLabel: Record<string, string> = {
  admin: "管理员",
  developer: "开发者",
  reader: "只读",
};

export default function SettingsMembersPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message, modal } = App.useApp();
  const router = useRouter();
  const [project, setProject] = useState<Project | null>(null);
  const [items, setItems] = useState<Member[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const p = await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      setProject(p);
      const res = await apiGet<{ items: Member[] }>(
        `/api/v1/projects/${projectKey}/members`,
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
  }, [message, projectKey, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const isAdmin = project?.myRole === "admin";

  return (
    <div>
      <Typography.Title level={3}>项目设置 · 成员</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/secrets`}>Secrets</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Space style={{ marginBottom: 16 }}>
        <Button type="primary" disabled={!isAdmin} onClick={() => setOpen(true)}>
          添加成员
        </Button>
      </Space>
      <Table
        rowKey="userId"
        loading={loading}
        locale={{ emptyText: <Empty description="暂无成员" /> }}
        columns={[
          {
            title: "用户",
            render: (_: unknown, row: Member) =>
              `${row.displayName || row.username} (${row.username})`,
          },
          {
            title: "角色",
            dataIndex: "role",
            render: (role: string, row: Member) =>
              isAdmin ? (
                <Select
                  value={role}
                  style={{ width: 120 }}
                  options={Object.entries(roleLabel).map(([value, label]) => ({
                    value,
                    label,
                  }))}
                  onChange={async (next) => {
                    try {
                      await apiSend(
                        `/api/v1/projects/${projectKey}/members/${row.userId}`,
                        "PATCH",
                        { role: next },
                      );
                      message.success("已更新角色");
                      await load();
                    } catch (e) {
                      message.error(e instanceof ApiError ? e.message : "更新失败");
                    }
                  }}
                />
              ) : (
                roleLabel[role] || role
              ),
          },
          {
            title: "操作",
            render: (_: unknown, row: Member) =>
              isAdmin ? (
                <Button
                  danger
                  type="link"
                  onClick={() => {
                    modal.confirm({
                      title: "移除成员？",
                      okText: "移除",
                      okButtonProps: { danger: true },
                      onOk: async () => {
                        try {
                          await apiSend(
                            `/api/v1/projects/${projectKey}/members/${row.userId}`,
                            "DELETE",
                          );
                          message.success("已移除");
                          await load();
                        } catch (e) {
                          message.error(e instanceof ApiError ? e.message : "移除失败");
                        }
                      },
                    });
                  }}
                >
                  移除
                </Button>
              ) : null,
          },
        ]}
        dataSource={items}
        pagination={false}
      />

      <Modal
        title="添加成员"
        open={open}
        onCancel={() => setOpen(false)}
        confirmLoading={saving}
        onOk={() => form.submit()}
        okText="添加"
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          initialValues={{ role: "developer" }}
          onFinish={async (values: { username: string; role: string }) => {
            setSaving(true);
            try {
              await apiSend(`/api/v1/projects/${projectKey}/members`, "POST", values);
              message.success("已添加");
              setOpen(false);
              form.resetFields();
              await load();
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "添加失败");
            } finally {
              setSaving(false);
            }
          }}
        >
          <Form.Item
            label="用户名或邮箱"
            name="username"
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item label="角色" name="role" rules={[{ required: true }]}>
            <Select
              options={Object.entries(roleLabel).map(([value, label]) => ({
                value,
                label,
              }))}
            />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

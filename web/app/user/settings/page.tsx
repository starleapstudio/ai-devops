"use client";

import {
  ApiError,
  apiGet,
  apiSend,
  type CreatedPAT,
  type PAT,
  type User,
} from "@/lib/api/client";
import {
  App,
  Button,
  Card,
  Form,
  Input,
  Modal,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
} from "antd";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type SSHKey = {
  id: number;
  title: string;
  publicKey: string;
  fingerprint: string;
  createdAt: string;
};

export default function UserSettingsPage() {
  const { message, modal } = App.useApp();
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [pats, setPats] = useState<PAT[]>([]);
  const [sshKeys, setSshKeys] = useState<SSHKey[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [patOpen, setPatOpen] = useState(false);
  const [sshOpen, setSshOpen] = useState(false);
  const [creating, setCreating] = useState(false);
  const [form] = Form.useForm();
  const [patForm] = Form.useForm();
  const [sshForm] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const me = await apiGet<User>("/api/v1/me");
      setUser(me);
      form.setFieldsValue({
        displayName: me.displayName,
        email: me.email,
      });
      const [res, ssh] = await Promise.all([
        apiGet<{ items: PAT[] }>("/api/v1/me/pats"),
        apiGet<{ items: SSHKey[] }>("/api/v1/me/ssh-keys"),
      ]);
      setPats(res.items || []);
      setSshKeys(ssh.items || []);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [form, message, router]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div style={{ maxWidth: 960, margin: "24px auto", paddingInline: 16 }}>
      <Typography.Title level={3}>用户设置</Typography.Title>
      <Typography.Paragraph>
        <Link href="/projects">← 返回项目列表</Link>
      </Typography.Paragraph>
      <Card loading={loading}>
        <Tabs
          items={[
            {
              key: "profile",
              label: "个人资料",
              children: (
                <Form
                  form={form}
                  layout="vertical"
                  style={{ maxWidth: 420 }}
                  onFinish={async (values: { displayName: string; email: string }) => {
                    setSaving(true);
                    try {
                      const updated = await apiSend<User>("/api/v1/me", "PATCH", values);
                      setUser(updated);
                      message.success("已保存");
                    } catch (e) {
                      message.error(e instanceof ApiError ? e.message : "保存失败");
                    } finally {
                      setSaving(false);
                    }
                  }}
                >
                  <Form.Item label="用户名">
                    <Input value={user?.username} disabled />
                  </Form.Item>
                  <Form.Item label="显示名" name="displayName" rules={[{ required: true }]}>
                    <Input />
                  </Form.Item>
                  <Form.Item
                    label="邮箱"
                    name="email"
                    rules={[{ required: true, type: "email" }]}
                  >
                    <Input />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" loading={saving}>
                    保存
                  </Button>
                </Form>
              ),
            },
            {
              key: "pat",
              label: "个人访问令牌 (PAT)",
              children: (
                <>
                  <Space style={{ marginBottom: 16 }}>
                    <Button type="primary" onClick={() => setPatOpen(true)}>
                      创建令牌
                    </Button>
                  </Space>
                  <Table
                    rowKey="id"
                    dataSource={pats}
                    pagination={false}
                    columns={[
                      { title: "名称", dataIndex: "name" },
                      { title: "前缀", dataIndex: "tokenPrefix" },
                      {
                        title: "权限范围",
                        dataIndex: "scopes",
                        render: (scopes: string[]) =>
                          (scopes || []).map((s) => <Tag key={s}>{s}</Tag>),
                      },
                      {
                        title: "过期",
                        dataIndex: "expiresAt",
                        render: (t?: string) => (t ? new Date(t).toLocaleString() : "永不过期"),
                      },
                      {
                        title: "最后使用",
                        dataIndex: "lastUsedAt",
                        render: (t?: string) => (t ? new Date(t).toLocaleString() : "—"),
                      },
                      {
                        title: "创建时间",
                        dataIndex: "createdAt",
                        render: (t: string) => new Date(t).toLocaleString(),
                      },
                      {
                        title: "操作",
                        render: (_: unknown, row: PAT) => (
                          <Button
                            danger
                            type="link"
                            onClick={() => {
                              modal.confirm({
                                title: "吊销此令牌？",
                                content: "吊销后不可恢复。",
                                okText: "吊销",
                                okButtonProps: { danger: true },
                                onOk: async () => {
                                  try {
                                    await apiSend(`/api/v1/me/pats/${row.id}`, "DELETE");
                                    message.success("已吊销");
                                    await load();
                                  } catch (e) {
                                    message.error(
                                      e instanceof ApiError ? e.message : "吊销失败",
                                    );
                                  }
                                },
                              });
                            }}
                          >
                            吊销
                          </Button>
                        ),
                      },
                    ]}
                  />
                </>
              ),
            },
            {
              key: "ssh",
              label: "SSH 公钥",
              children: (
                <>
                  <Typography.Paragraph type="secondary">
                    登记公钥后可用 SSH clone/push。默认 URL：ssh://git@localhost:2222/项目Key/仓库名.git
                    （Compose 映射 2222）。登录名 git 或本人用户名。HTTPS 仍可用 PAT。
                  </Typography.Paragraph>
                  <Space style={{ marginBottom: 16 }}>
                    <Button type="primary" onClick={() => setSshOpen(true)}>
                      添加公钥
                    </Button>
                  </Space>
                  <Table
                    rowKey="id"
                    dataSource={sshKeys}
                    pagination={false}
                    columns={[
                      { title: "标题", dataIndex: "title" },
                      { title: "指纹", dataIndex: "fingerprint" },
                      {
                        title: "创建时间",
                        dataIndex: "createdAt",
                        render: (t: string) => new Date(t).toLocaleString(),
                      },
                      {
                        title: "操作",
                        render: (_: unknown, row: SSHKey) => (
                          <Button
                            danger
                            type="link"
                            onClick={() => {
                              modal.confirm({
                                title: "删除此公钥？",
                                okText: "删除",
                                okButtonProps: { danger: true },
                                onOk: async () => {
                                  try {
                                    await apiSend(`/api/v1/me/ssh-keys/${row.id}`, "DELETE");
                                    message.success("已删除");
                                    await load();
                                  } catch (e) {
                                    message.error(
                                      e instanceof ApiError ? e.message : "删除失败",
                                    );
                                  }
                                },
                              });
                            }}
                          >
                            删除
                          </Button>
                        ),
                      },
                    ]}
                  />
                </>
              ),
            },
          ]}
        />
      </Card>

      <Modal
        title="添加 SSH 公钥"
        open={sshOpen}
        onCancel={() => setSshOpen(false)}
        confirmLoading={creating}
        onOk={() => sshForm.submit()}
        okText="添加"
        destroyOnHidden
      >
        <Form
          form={sshForm}
          layout="vertical"
          onFinish={async (values: { title: string; publicKey: string }) => {
            setCreating(true);
            try {
              await apiSend("/api/v1/me/ssh-keys", "POST", values);
              setSshOpen(false);
              sshForm.resetFields();
              message.success("已添加");
              await load();
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "添加失败");
            } finally {
              setCreating(false);
            }
          }}
        >
          <Form.Item label="标题" name="title" rules={[{ required: true }]}>
            <Input placeholder="例如 laptop" />
          </Form.Item>
          <Form.Item label="公钥" name="publicKey" rules={[{ required: true }]}>
            <Input.TextArea rows={4} placeholder="ssh-ed25519 AAAA… comment" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="创建个人访问令牌"
        open={patOpen}
        onCancel={() => setPatOpen(false)}
        confirmLoading={creating}
        onOk={() => patForm.submit()}
        okText="创建"
        destroyOnHidden
      >
        <Form
          form={patForm}
          layout="vertical"
          initialValues={{
            scopes: "repo:read,repo:write,pipeline:run",
          }}
          onFinish={async (values: { name: string; scopes: string; expiresAt?: string }) => {
            setCreating(true);
            try {
              const scopes = values.scopes
                .split(",")
                .map((s) => s.trim())
                .filter(Boolean);
              const body: { name: string; scopes: string[]; expiresAt?: string } = {
                name: values.name,
                scopes,
              };
              if (values.expiresAt) {
                body.expiresAt = new Date(values.expiresAt).toISOString();
              }
              const created = await apiSend<CreatedPAT>("/api/v1/me/pats", "POST", body);
              setPatOpen(false);
              patForm.resetFields();
              await load();
              modal.success({
                title: "请立即复制令牌",
                content: (
                  <Typography.Paragraph copyable>{created.token}</Typography.Paragraph>
                ),
                okText: "我已保存",
              });
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "创建失败");
            } finally {
              setCreating(false);
            }
          }}
        >
          <Form.Item label="名称" name="name" rules={[{ required: true }]}>
            <Input placeholder="例如 laptop" />
          </Form.Item>
          <Form.Item
            label="权限范围（逗号分隔）"
            name="scopes"
            rules={[{ required: true }]}
          >
            <Input />
          </Form.Item>
          <Form.Item label="过期时间（可选）" name="expiresAt">
            <Input type="datetime-local" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

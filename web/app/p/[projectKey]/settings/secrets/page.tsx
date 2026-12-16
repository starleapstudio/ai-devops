"use client";

import {
  ApiError,
  apiGet,
  apiSend,
  type Project,
} from "@/lib/api/client";
import {
  App,
  Button,
  Empty,
  Form,
  Input,
  Modal,
  Space,
  Table,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type SecretMeta = {
  id: number;
  name: string;
  createdAt: string;
};

export default function SettingsSecretsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message, modal } = App.useApp();
  const router = useRouter();
  const [project, setProject] = useState<Project | null>(null);
  const [items, setItems] = useState<SecretMeta[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const p = await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      setProject(p);
      const res = await apiGet<{ items: SecretMeta[] }>(
        `/api/v1/projects/${projectKey}/secrets`,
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
      <Typography.Title level={3}>项目设置 · Secrets</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/general`}>常规</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Typography.Paragraph type="secondary">
        密钥加密存储，管道 Job 注入为环境变量；日志中出现明文时会脱敏为 ***。创建后不可再查看明文。
      </Typography.Paragraph>
      <Space style={{ marginBottom: 16 }}>
        <Button type="primary" disabled={!isAdmin} onClick={() => setOpen(true)}>
          添加 / 更新 Secret
        </Button>
      </Space>
      <Table
        rowKey="id"
        loading={loading}
        locale={{ emptyText: <Empty description="暂无 Secret" /> }}
        dataSource={items}
        columns={[
          { title: "名称", dataIndex: "name" },
          {
            title: "创建时间",
            dataIndex: "createdAt",
            render: (v: string) => (v ? new Date(v).toLocaleString() : "—"),
          },
          {
            title: "操作",
            render: (_: unknown, row: SecretMeta) => (
              <Button
                danger
                size="small"
                disabled={!isAdmin}
                onClick={() => {
                  modal.confirm({
                    title: `删除 Secret「${row.name}」？`,
                    onOk: async () => {
                      try {
                        await apiSend(
                          `/api/v1/projects/${projectKey}/secrets/${encodeURIComponent(row.name)}`,
                          "DELETE",
                        );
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
      <Modal
        title="添加 / 更新 Secret"
        open={open}
        onCancel={() => setOpen(false)}
        confirmLoading={saving}
        onOk={async () => {
          try {
            const values = await form.validateFields();
            setSaving(true);
            await apiSend(`/api/v1/projects/${projectKey}/secrets`, "PUT", values);
            message.success("已保存（明文仅此一次）");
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
            name="name"
            label="名称"
            rules={[
              { required: true, message: "必填" },
              {
                pattern: /^[A-Za-z_][A-Za-z0-9_]*$/,
                message: "需为环境变量风格名称",
              },
            ]}
          >
            <Input placeholder="API_TOKEN" />
          </Form.Item>
          <Form.Item
            name="value"
            label="值"
            rules={[{ required: true, message: "必填" }]}
          >
            <Input.Password placeholder="明文仅提交时可见" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

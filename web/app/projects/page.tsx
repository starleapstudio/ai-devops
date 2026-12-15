"use client";

import {
  ApiError,
  apiGet,
  apiSend,
  type Project,
  type User,
} from "@/lib/api/client";
import {
  App,
  Button,
  Empty,
  Form,
  Input,
  Layout,
  Modal,
  Space,
  Table,
  Typography,
  theme,
} from "antd";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

const { Header, Content } = Layout;

export default function ProjectsPage() {
  const { token } = theme.useToken();
  const { message } = App.useApp();
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [items, setItems] = useState<Project[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [creating, setCreating] = useState(false);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const me = await apiGet<User>("/api/v1/me");
      setUser(me);
      const res = await apiGet<{ items: Project[] }>("/api/v1/projects");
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
  }, [message, router]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Header
        style={{
          display: "flex",
          alignItems: "center",
          background: token.colorBgContainer,
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
          paddingInline: 20,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          AI DevOps
        </Typography.Title>
        <div style={{ flex: 1 }} />
        <Space>
          {user ? (
            <Typography.Text type="secondary">{user.displayName || user.username}</Typography.Text>
          ) : null}
          <Link href="/user/settings">用户设置</Link>
          <Button
            type="link"
            onClick={async () => {
              await apiSend("/api/v1/auth/logout", "POST");
              router.replace("/login");
            }}
          >
            退出
          </Button>
        </Space>
      </Header>
      <Content style={{ padding: 24 }}>
        <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
          <Typography.Title level={3} style={{ margin: 0 }}>
            我的项目
          </Typography.Title>
          <Button type="primary" onClick={() => setOpen(true)}>
            新建项目
          </Button>
        </Space>
        <Table
          rowKey="key"
          loading={loading}
          locale={{ emptyText: <Empty description="还没有项目" /> }}
          columns={[
            {
              title: "名称",
              dataIndex: "name",
              render: (name: string, row: Project) => (
                <Link href={`/p/${row.key}/overview`}>{name}</Link>
              ),
            },
            { title: "标识", dataIndex: "key" },
            {
              title: "我的角色",
              dataIndex: "myRole",
              render: (role: string) =>
                role === "admin" ? "管理员" : role === "developer" ? "开发者" : "只读",
            },
            {
              title: "操作",
              render: (_: unknown, row: Project) => (
                <Link href={`/p/${row.key}/overview`}>进入</Link>
              ),
            },
          ]}
          dataSource={items}
          pagination={false}
        />
      </Content>

      <Modal
        title="新建项目"
        open={open}
        onCancel={() => setOpen(false)}
        confirmLoading={creating}
        onOk={() => form.submit()}
        okText="创建"
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={async (values: { key: string; name: string; description?: string }) => {
            setCreating(true);
            try {
              const p = await apiSend<Project>("/api/v1/projects", "POST", values);
              message.success("已创建");
              setOpen(false);
              form.resetFields();
              router.push(`/p/${p.key}/overview`);
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "创建失败");
            } finally {
              setCreating(false);
            }
          }}
        >
          <Form.Item
            label="名称"
            name="name"
            rules={[{ required: true, message: "请输入名称" }]}
          >
            <Input />
          </Form.Item>
          <Form.Item
            label="标识 (key)"
            name="key"
            rules={[
              { required: true, message: "请输入 key" },
              {
                pattern: /^[a-zA-Z][a-zA-Z0-9_-]{1,31}$/,
                message: "字母开头，2–32 位，仅字母数字_-",
              },
            ]}
          >
            <Input placeholder="例如 demo" />
          </Form.Item>
          <Form.Item label="描述" name="description">
            <Input.TextArea rows={3} />
          </Form.Item>
        </Form>
      </Modal>
    </Layout>
  );
}

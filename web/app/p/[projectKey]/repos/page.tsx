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

type Repo = {
  id: number;
  name: string;
  defaultBranch: string;
  cloneUrl: string;
  createdAt: string;
};

export default function ReposPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message } = App.useApp();
  const router = useRouter();
  const [items, setItems] = useState<Repo[]>([]);
  const [role, setRole] = useState("");
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [creating, setCreating] = useState(false);
  const [form] = Form.useForm();

  const canWrite = role === "admin" || role === "developer";

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const p = await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      setRole(p.myRole || "");
      const res = await apiGet<{ items: Repo[] }>(
        `/api/v1/projects/${projectKey}/repos`,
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

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          仓库
        </Typography.Title>
        <Button type="primary" disabled={!canWrite} onClick={() => setOpen(true)}>
          新建仓库
        </Button>
      </Space>
      <Table
        rowKey="name"
        loading={loading}
        locale={{ emptyText: <Empty description="尚无仓库" /> }}
        columns={[
          {
            title: "名称",
            dataIndex: "name",
            render: (name: string) => (
              <Link href={`/p/${projectKey}/repos/${name}/files`}>{name}</Link>
            ),
          },
          { title: "默认分支", dataIndex: "defaultBranch" },
          {
            title: "操作",
            render: (_: unknown, row: Repo) => (
              <Space>
                <Link href={`/p/${projectKey}/repos/${row.name}/files`}>文件</Link>
                <Link href={`/p/${projectKey}/repos/${row.name}/commits`}>提交</Link>
                <Link href={`/p/${projectKey}/repos/${row.name}/pulls`}>拉取请求</Link>
              </Space>
            ),
          },
        ]}
        dataSource={items}
        pagination={false}
      />

      <Modal
        title="新建仓库"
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
          onFinish={async (values: { name: string }) => {
            setCreating(true);
            try {
              const repo = await apiSend<Repo>(
                `/api/v1/projects/${projectKey}/repos`,
                "POST",
                values,
              );
              message.success("仓库已创建");
              setOpen(false);
              form.resetFields();
              router.push(`/p/${projectKey}/repos/${repo.name}/files`);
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
            rules={[
              { required: true },
              {
                pattern: /^[a-zA-Z][a-zA-Z0-9._-]{0,127}$/,
                message: "字母开头，可含字母数字._-",
              },
            ]}
          >
            <Input placeholder="例如 app" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

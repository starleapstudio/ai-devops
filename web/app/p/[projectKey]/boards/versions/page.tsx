"use client";

import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { useProjectRole } from "@/hooks/useProjectRole";
import { READER_HINT } from "@/lib/format";
import { App, Button, Empty, Form, Input, Modal, Space, Table, Tooltip, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Version = { id: number; name: string };

export default function VersionsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const router = useRouter();
  const { message } = App.useApp();
  const { writable } = useProjectRole(projectKey);
  const [items, setItems] = useState<Version[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Version | null>(null);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiGet<{ items: Version[] }>(
        `/api/v1/projects/${projectKey}/versions`,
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
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/boards`}>← 工作项</Link>
        {" · "}
        <Link href={`/p/${projectKey}/boards/iterations`}>迭代</Link>
      </Typography.Paragraph>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          版本
        </Typography.Title>
        <Tooltip title={writable ? undefined : READER_HINT}>
          <Button
            type="primary"
            disabled={!writable}
            onClick={() => {
              setEditing(null);
              form.resetFields();
              setOpen(true);
            }}
          >
            新建版本
          </Button>
        </Tooltip>
      </Space>
      <Table
        rowKey="id"
        loading={loading}
        locale={{ emptyText: <Empty description="暂无版本" /> }}
        dataSource={items}
        pagination={false}
        columns={[
          { title: "名称", dataIndex: "name" },
          {
            title: "操作",
            render: (_: unknown, row: Version) => (
              <Tooltip title={writable ? undefined : READER_HINT}>
                <Button
                  type="link"
                  disabled={!writable}
                  onClick={() => {
                    setEditing(row);
                    form.setFieldsValue({ name: row.name });
                    setOpen(true);
                  }}
                >
                  重命名
                </Button>
              </Tooltip>
            ),
          },
        ]}
      />
      <Modal
        title={editing ? "重命名版本" : "新建版本"}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={() => form.submit()}
        okText="保存"
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={async (vals: { name: string }) => {
            try {
              if (editing) {
                await apiSend(`/api/v1/projects/${projectKey}/versions/${editing.id}`, "PATCH", {
                  name: vals.name,
                });
              } else {
                await apiSend(`/api/v1/projects/${projectKey}/versions`, "POST", {
                  name: vals.name,
                });
              }
              message.success("已保存");
              setOpen(false);
              await load();
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "保存失败");
            }
          }}
        >
          <Form.Item label="名称" name="name" rules={[{ required: true }]}>
            <Input placeholder="例如 v1.0.0" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

"use client";

import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { useProjectRole } from "@/hooks/useProjectRole";
import { READER_HINT } from "@/lib/format";
import {
  App,
  Button,
  DatePicker,
  Empty,
  Form,
  Input,
  Modal,
  Space,
  Table,
  Tooltip,
  Typography,
} from "antd";
import dayjs from "dayjs";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Iteration = {
  id: number;
  name: string;
  startDate?: string;
  endDate?: string;
};

export default function IterationsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const router = useRouter();
  const { message } = App.useApp();
  const { writable } = useProjectRole(projectKey);
  const [items, setItems] = useState<Iteration[]>([]);
  const [loading, setLoading] = useState(true);
  const [open, setOpen] = useState(false);
  const [editing, setEditing] = useState<Iteration | null>(null);
  const [form] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiGet<{ items: Iteration[] }>(
        `/api/v1/projects/${projectKey}/iterations`,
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

  const openCreate = () => {
    setEditing(null);
    form.resetFields();
    setOpen(true);
  };

  const openEdit = (row: Iteration) => {
    setEditing(row);
    form.setFieldsValue({
      name: row.name,
      range:
        row.startDate && row.endDate
          ? [dayjs(row.startDate), dayjs(row.endDate)]
          : undefined,
    });
    setOpen(true);
  };

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/boards`}>← 工作项</Link>
        {" · "}
        <Link href={`/p/${projectKey}/boards/versions`}>版本</Link>
      </Typography.Paragraph>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          迭代
        </Typography.Title>
        <Tooltip title={writable ? undefined : READER_HINT}>
          <Button type="primary" disabled={!writable} onClick={openCreate}>
            新建迭代
          </Button>
        </Tooltip>
      </Space>
      <Table
        rowKey="id"
        loading={loading}
        locale={{ emptyText: <Empty description="暂无迭代" /> }}
        dataSource={items}
        pagination={false}
        columns={[
          { title: "名称", dataIndex: "name" },
          { title: "开始", dataIndex: "startDate", render: (v?: string) => v || "—" },
          { title: "结束", dataIndex: "endDate", render: (v?: string) => v || "—" },
          {
            title: "操作",
            render: (_: unknown, row: Iteration) => (
              <Tooltip title={writable ? undefined : READER_HINT}>
                <Button type="link" disabled={!writable} onClick={() => openEdit(row)}>
                  编辑
                </Button>
              </Tooltip>
            ),
          },
        ]}
      />
      <Modal
        title={editing ? "编辑迭代" : "新建迭代"}
        open={open}
        onCancel={() => setOpen(false)}
        onOk={() => form.submit()}
        okText="保存"
        destroyOnHidden
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={async (vals: { name: string; range?: [dayjs.Dayjs, dayjs.Dayjs] }) => {
            const startDate = vals.range?.[0]?.format("YYYY-MM-DD") || null;
            const endDate = vals.range?.[1]?.format("YYYY-MM-DD") || null;
            try {
              if (editing) {
                await apiSend(`/api/v1/projects/${projectKey}/iterations/${editing.id}`, "PATCH", {
                  name: vals.name,
                  startDate,
                  endDate,
                });
              } else {
                await apiSend(`/api/v1/projects/${projectKey}/iterations`, "POST", {
                  name: vals.name,
                });
                if (startDate || endDate) {
                  const listed = await apiGet<{ items: Iteration[] }>(
                    `/api/v1/projects/${projectKey}/iterations`,
                  );
                  const created = (listed.items || []).find((i) => i.name === vals.name);
                  if (created) {
                    await apiSend(
                      `/api/v1/projects/${projectKey}/iterations/${created.id}`,
                      "PATCH",
                      { startDate, endDate },
                    );
                  }
                }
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
            <Input />
          </Form.Item>
          <Form.Item label="日期" name="range">
            <DatePicker.RangePicker style={{ width: "100%" }} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

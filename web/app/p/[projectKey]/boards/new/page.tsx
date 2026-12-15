"use client";

import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { App, Button, Form, Input, InputNumber, Select, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";

type Iteration = { id: number; name: string };
type Version = { id: number; name: string };
type Member = { userId: number; displayName: string; username: string };
type WorkItem = { id: number };

export default function NewWorkItemPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const router = useRouter();
  const { message } = App.useApp();
  const [loading, setLoading] = useState(false);
  const [iterations, setIterations] = useState<Iteration[]>([]);
  const [versions, setVersions] = useState<Version[]>([]);
  const [members, setMembers] = useState<Member[]>([]);

  useEffect(() => {
    void (async () => {
      try {
        const [iters, vers, mems] = await Promise.all([
          apiGet<{ items: Iteration[] }>(`/api/v1/projects/${projectKey}/iterations`),
          apiGet<{ items: Version[] }>(`/api/v1/projects/${projectKey}/versions`),
          apiGet<{ items: Member[] }>(`/api/v1/projects/${projectKey}/members`),
        ]);
        setIterations(iters.items || []);
        setVersions(vers.items || []);
        setMembers(mems.items || []);
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) {
          router.replace("/login");
        }
      }
    })();
  }, [projectKey, router]);

  return (
    <div style={{ maxWidth: 720 }}>
      <Typography.Title level={3}>新建工作项</Typography.Title>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/boards`}>← 返回列表</Link>
      </Typography.Paragraph>
      <Form
        layout="vertical"
        initialValues={{ type: "UserStory", state: "New", priority: 2 }}
        onFinish={async (values: {
          type: string;
          title: string;
          description?: string;
          state: string;
          assigneeId?: number;
          iterationId?: number;
          versionId?: number;
          priority: number;
        }) => {
          setLoading(true);
          try {
            const wi = await apiSend<WorkItem>(
              `/api/v1/projects/${projectKey}/work-items`,
              "POST",
              values,
            );
            message.success("已创建");
            router.push(`/p/${projectKey}/boards/${wi.id}`);
          } catch (e) {
            message.error(e instanceof ApiError ? e.message : "创建失败");
          } finally {
            setLoading(false);
          }
        }}
      >
        <Form.Item label="类型" name="type" rules={[{ required: true }]}>
          <Select
            options={[
              { value: "Feature", label: "Feature" },
              { value: "UserStory", label: "User Story" },
              { value: "Bug", label: "Bug" },
              { value: "Support", label: "Support" },
            ]}
          />
        </Form.Item>
        <Form.Item label="标题" name="title" rules={[{ required: true }]}>
          <Input />
        </Form.Item>
        <Form.Item label="描述" name="description">
          <Input.TextArea
            rows={6}
            placeholder="支持纯文本；可用 #编号 关联其他工作项（不会自动改状态）"
          />
        </Form.Item>
        <Form.Item label="状态" name="state">
          <Select
            options={["New", "Active", "Resolved", "Closed"].map((v) => ({
              value: v,
              label: v,
            }))}
          />
        </Form.Item>
        <Form.Item label="指派人" name="assigneeId">
          <Select
            allowClear
            showSearch
            optionFilterProp="label"
            options={members.map((m) => ({
              value: m.userId,
              label: m.displayName || m.username,
            }))}
          />
        </Form.Item>
        <Form.Item label="迭代" name="iterationId">
          <Select
            allowClear
            options={iterations.map((i) => ({ value: i.id, label: i.name }))}
          />
        </Form.Item>
        <Form.Item label="版本" name="versionId">
          <Select
            allowClear
            options={versions.map((v) => ({ value: v.id, label: v.name }))}
          />
        </Form.Item>
        <Form.Item label="优先级" name="priority">
          <InputNumber min={1} max={4} />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={loading}>
          创建
        </Button>
      </Form>
    </div>
  );
}

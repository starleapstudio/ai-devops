"use client";

import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { App, Button, Form, Input, Select, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Branch = { name: string };
type Repo = { defaultBranch: string };
type Pull = { number: number };
type Member = { userId: number; displayName: string; username: string };

export default function NewPullPage() {
  const { projectKey, repo } = useParams<{ projectKey: string; repo: string }>();
  const router = useRouter();
  const { message } = App.useApp();
  const [form] = Form.useForm();
  const [branches, setBranches] = useState<Branch[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    try {
      const m = await apiGet<Repo>(`/api/v1/projects/${projectKey}/repos/${repo}`);
      const br = await apiGet<{ items: Branch[] }>(
        `/api/v1/projects/${projectKey}/repos/${repo}/branches`,
      );
      setBranches(br.items || []);
      const mem = await apiGet<{ items: Member[] }>(
        `/api/v1/projects/${projectKey}/members`,
      );
      setMembers(mem.items || []);
      form.setFieldsValue({
        targetBranch: m.defaultBranch || "main",
      });
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载分支失败");
    }
  }, [form, message, projectKey, repo, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const onFinish = async (values: {
    sourceBranch: string;
    targetBranch: string;
    title: string;
    description?: string;
    assigneeIds?: number[];
  }) => {
    setSubmitting(true);
    try {
      const pr = await apiSend<Pull>(
        `/api/v1/projects/${projectKey}/repos/${repo}/pulls`,
        "POST",
        {
          title: values.title,
          description: values.description || "",
          sourceBranch: values.sourceBranch,
          targetBranch: values.targetBranch,
          assigneeIds: values.assigneeIds || [],
        },
      );
      message.success("拉取请求已创建");
      router.push(`/p/${projectKey}/repos/${repo}/pulls/${pr.number}`);
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "创建失败");
    } finally {
      setSubmitting(false);
    }
  };

  const opts = branches.map((b) => ({ value: b.name, label: b.name }));

  return (
    <div style={{ maxWidth: 720 }}>
      <Typography.Title level={3}>新建拉取请求</Typography.Title>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls`}>← 返回列表</Link>
      </Typography.Paragraph>
      <Form layout="vertical" form={form} onFinish={onFinish}>
        <Form.Item label="源分支" name="sourceBranch" rules={[{ required: true, message: "请选择源分支" }]}>
          <Select options={opts} placeholder="选择分支" showSearch />
        </Form.Item>
        <Form.Item label="目标分支" name="targetBranch" rules={[{ required: true, message: "请选择目标分支" }]}>
          <Select options={opts} showSearch />
        </Form.Item>
        <Form.Item label="标题" name="title" rules={[{ required: true, message: "请输入标题" }]}>
          <Input />
        </Form.Item>
        <Form.Item
          label="描述"
          name="description"
          extra="鼓励写 #编号；关联不会自动改工作项状态"
        >
          <Input.TextArea rows={6} placeholder="Fixes #123" />
        </Form.Item>
        <Form.Item label="审阅人 / 指派人" name="assigneeIds">
          <Select
            mode="multiple"
            allowClear
            optionFilterProp="label"
            options={members.map((m) => ({
              value: m.userId,
              label: m.displayName || m.username,
            }))}
            placeholder="可选"
          />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={submitting}>
          创建
        </Button>
      </Form>
    </div>
  );
}

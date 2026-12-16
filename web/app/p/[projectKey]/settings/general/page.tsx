"use client";

import { ApiError, apiGet, apiSend, type Project } from "@/lib/api/client";
import { App, Button, Form, Input, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

export default function SettingsGeneralPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const { message } = App.useApp();
  const router = useRouter();
  const [form] = Form.useForm();
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [role, setRole] = useState<string>("");

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const p = await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      setRole(p.myRole || "");
      form.setFieldsValue({
        key: p.key,
        name: p.name,
        description: p.description,
      });
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [form, message, projectKey, router]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <div style={{ maxWidth: 640 }}>
      <Typography.Title level={3}>项目设置 · 常规</Typography.Title>
      <Typography.Paragraph type="secondary">
        <Link href={`/p/${projectKey}/settings/members`}>成员</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/agents`}>Agent 池</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/secrets`}>Secrets</Link>
        {" · "}
        <Link href={`/p/${projectKey}/settings/repos`}>仓库权限</Link>
      </Typography.Paragraph>
      <Form
        form={form}
        layout="vertical"
        onFinish={async (values: { name: string; description?: string }) => {
          setSaving(true);
          try {
            await apiSend(`/api/v1/projects/${projectKey}`, "PATCH", values);
            message.success("已保存");
            await load();
          } catch (e) {
            message.error(e instanceof ApiError ? e.message : "保存失败");
          } finally {
            setSaving(false);
          }
        }}
      >
        <Form.Item label="标识 (key)" name="key">
          <Input disabled />
        </Form.Item>
        <Form.Item label="名称" name="name" rules={[{ required: true }]}>
          <Input disabled={role !== "admin" || loading} />
        </Form.Item>
        <Form.Item label="描述" name="description">
          <Input.TextArea rows={3} disabled={role !== "admin" || loading} />
        </Form.Item>
        {role === "admin" ? (
          <Button type="primary" htmlType="submit" loading={saving}>
            保存
          </Button>
        ) : null}
      </Form>
    </div>
  );
}

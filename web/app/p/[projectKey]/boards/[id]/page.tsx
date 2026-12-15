"use client";

import { HashText } from "@/components/HashText";
import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import {
  Alert,
  App,
  Button,
  Col,
  Form,
  Input,
  InputNumber,
  List,
  Row,
  Select,
  Space,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type WorkItem = {
  id: number;
  type: string;
  title: string;
  description: string;
  state: string;
  assigneeId?: number;
  iterationId?: number;
  versionId?: number;
  priority: number;
};

type LinkItem = {
  id: number;
  linkType: string;
  targetId: string;
  title?: string;
};

type Iteration = { id: number; name: string };
type Version = { id: number; name: string };
type Member = { userId: number; displayName: string; username: string };

export default function WorkItemDetailPage() {
  const { projectKey, id } = useParams<{ projectKey: string; id: string }>();
  const router = useRouter();
  const { message } = App.useApp();
  const [form] = Form.useForm();
  const [wi, setWi] = useState<WorkItem | null>(null);
  const [links, setLinks] = useState<LinkItem[]>([]);
  const [iterations, setIterations] = useState<Iteration[]>([]);
  const [versions, setVersions] = useState<Version[]>([]);
  const [members, setMembers] = useState<Member[]>([]);
  const [saving, setSaving] = useState(false);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [item, linkRes, iters, vers, mems] = await Promise.all([
        apiGet<WorkItem>(`/api/v1/projects/${projectKey}/work-items/${id}`),
        apiGet<{ items: LinkItem[] }>(
          `/api/v1/projects/${projectKey}/work-items/${id}/links`,
        ),
        apiGet<{ items: Iteration[] }>(`/api/v1/projects/${projectKey}/iterations`),
        apiGet<{ items: Version[] }>(`/api/v1/projects/${projectKey}/versions`),
        apiGet<{ items: Member[] }>(`/api/v1/projects/${projectKey}/members`),
      ]);
      setWi(item);
      setLinks(linkRes.items || []);
      setIterations(iters.items || []);
      setVersions(vers.items || []);
      setMembers(mems.items || []);
      form.setFieldsValue({
        type: item.type,
        title: item.title,
        description: item.description,
        state: item.state,
        assigneeId: item.assigneeId,
        iterationId: item.iterationId,
        versionId: item.versionId,
        priority: item.priority,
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
  }, [form, id, message, projectKey, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const save = async (values: Record<string, unknown>) => {
    setSaving(true);
    try {
      const body = {
        ...values,
        assigneeId: values.assigneeId ?? null,
        iterationId: values.iterationId ?? null,
        versionId: values.versionId ?? null,
      };
      await apiSend(`/api/v1/projects/${projectKey}/work-items/${id}`, "PATCH", body);
      message.success("已保存（关联不会自动更改状态）");
      await load();
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "保存失败");
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/boards`}>← 工作项</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>
        #{id} {wi?.title || (loading ? "…" : "")}
      </Typography.Title>
      <Form form={form} layout="vertical" onFinish={save}>
        <Row gutter={24}>
          <Col xs={24} md={16}>
            <Typography.Title level={5}>描述预览</Typography.Title>
            <div
              style={{
                background: "#fff",
                padding: 16,
                borderRadius: 6,
                marginBottom: 16,
                minHeight: 80,
              }}
            >
              {wi?.description ? (
                <HashText text={wi.description} projectKey={projectKey} />
              ) : (
                <Typography.Text type="secondary">暂无描述</Typography.Text>
              )}
            </div>
            <Form.Item label="标题" name="title" rules={[{ required: true }]}>
              <Input />
            </Form.Item>
            <Form.Item label="描述" name="description">
              <Input.TextArea
                rows={6}
                placeholder="可用 #编号 关联其他工作项（不会自动改状态）"
              />
            </Form.Item>
            <Form.Item label="类型" name="type">
              <Select
                options={[
                  { value: "Feature", label: "Feature" },
                  { value: "UserStory", label: "User Story" },
                  { value: "Bug", label: "Bug" },
                  { value: "Support", label: "Support" },
                ]}
              />
            </Form.Item>
            <Button type="primary" htmlType="submit" loading={saving}>
              保存
            </Button>
          </Col>
          <Col xs={24} md={8}>
            <Form.Item
              label="状态（仅手动）"
              name="state"
              extra="系统不会因 PR/管道自动改状态"
            >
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
              <InputNumber min={1} max={4} style={{ width: "100%" }} />
            </Form.Item>
            <Alert
              type="info"
              showIcon
              style={{ marginBottom: 16 }}
              message="关联不会自动更改状态"
            />
            <Typography.Title level={5}>关联</Typography.Title>
            <List
              size="small"
              locale={{ emptyText: "暂无关联（描述中的 #编号 保存后会出现）" }}
              dataSource={links}
              renderItem={(item) => (
                <List.Item>
                  {item.linkType === "work_item" ? (
                    <Link href={`/p/${projectKey}/boards/${item.targetId}`}>
                      #{item.targetId} {item.title || ""}
                    </Link>
                  ) : (
                    <Typography.Text>
                      {item.linkType}: {item.targetId}
                    </Typography.Text>
                  )}
                </List.Item>
              )}
            />
            <Space style={{ marginTop: 16 }} wrap>
              <Button
                onClick={async () => {
                  const name = window.prompt("迭代名称");
                  if (!name) return;
                  try {
                    await apiSend(`/api/v1/projects/${projectKey}/iterations`, "POST", {
                      name,
                    });
                    message.success("迭代已创建");
                    await load();
                  } catch (e) {
                    message.error(e instanceof ApiError ? e.message : "创建失败");
                  }
                }}
              >
                新建迭代
              </Button>
              <Button
                onClick={async () => {
                  const name = window.prompt("版本名称（如 v1.0.0）");
                  if (!name) return;
                  try {
                    await apiSend(`/api/v1/projects/${projectKey}/versions`, "POST", {
                      name,
                    });
                    message.success("版本已创建");
                    await load();
                  } catch (e) {
                    message.error(e instanceof ApiError ? e.message : "创建失败");
                  }
                }}
              >
                新建版本
              </Button>
            </Space>
          </Col>
        </Row>
      </Form>
    </div>
  );
}

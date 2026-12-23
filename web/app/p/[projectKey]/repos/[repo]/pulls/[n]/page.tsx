"use client";

import { DiffView } from "@/components/DiffView";
import { HashText } from "@/components/HashText";
import { useProjectRole } from "@/hooks/useProjectRole";
import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { READER_HINT } from "@/lib/format";
import {
  Alert,
  App,
  Button,
  Empty,
  Form,
  Input,
  List,
  Modal,
  Select,
  Space,
  Tabs,
  Tag,
  Tooltip,
  Typography,
} from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Pull = {
  number: number;
  title: string;
  description: string;
  sourceBranch: string;
  targetBranch: string;
  authorName: string;
  status: string;
  mergeCommitSha?: string;
  assigneeIds?: number[];
  updatedAt: string;
};

type Member = { userId: number; displayName: string; username: string };

type Review = {
  id: number;
  reviewerId?: number;
  reviewerName: string;
  state: string;
  body: string;
  createdAt: string;
};

type WILink = {
  workItemId: number;
  title: string;
  type: string;
  state: string;
};

type CheckRun = {
  runId: number;
  pipelineName: string;
  status: string;
  trigger: string;
  commitSha: string;
  branch: string;
  createdAt: string;
};

const statusColor: Record<string, string> = {
  active: "processing",
  completed: "success",
  abandoned: "default",
};

const reviewColor: Record<string, string> = {
  approved: "success",
  commented: "default",
  rejected: "error",
};

export default function PullDetailPage() {
  const { projectKey, repo, n } = useParams<{
    projectKey: string;
    repo: string;
    n: string;
  }>();
  const router = useRouter();
  const { message, modal } = App.useApp();
  const number = Number(n);
  const { writable } = useProjectRole(projectKey);

  const [pr, setPr] = useState<Pull | null>(null);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [links, setLinks] = useState<WILink[]>([]);
  const [diff, setDiff] = useState("");
  const [checks, setChecks] = useState<CheckRun[]>([]);
  const [checkSha, setCheckSha] = useState("");
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [reviewOpen, setReviewOpen] = useState(false);
  const [reviewForm] = Form.useForm();
  const [members, setMembers] = useState<Member[]>([]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [pull, revs, ln, df, ck, mems] = await Promise.all([
        apiGet<Pull>(`/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}`),
        apiGet<{ items: Review[] }>(
          `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/reviews`,
        ),
        apiGet<{ items: WILink[] }>(
          `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/links`,
        ),
        apiGet<{ diff: string }>(
          `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/diff`,
        ),
        apiGet<{ commitSha: string; items: CheckRun[] }>(
          `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/checks`,
        ),
        apiGet<{ items: Member[] }>(`/api/v1/projects/${projectKey}/members`),
      ]);
      setPr(pull);
      setReviews(revs.items || []);
      setLinks(ln.items || []);
      setDiff(df.diff || "");
      setChecks(ck.items || []);
      setCheckSha(ck.commitSha || "");
      setMembers(mems.items || []);
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) {
        router.replace("/login");
        return;
      }
      message.error(e instanceof ApiError ? e.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }, [message, number, projectKey, repo, router]);

  useEffect(() => {
    void load();
  }, [load]);

  const active = pr?.status === "active";
  const canAct = Boolean(active && writable);
  const actHint = !writable ? READER_HINT : !active ? "仅活动中的拉取请求可操作" : undefined;

  const onMerge = () => {
    modal.confirm({
      title: "变基并快进合并",
      content:
        "将源分支变基到目标分支 tip 后快进合并。不提供 squash / merge commit。冲突时请本地解决并推送源分支后重试。",
      okText: "确认合并",
      cancelText: "取消",
      onOk: async () => {
        setBusy(true);
        try {
          await apiSend(
            `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/merge`,
            "POST",
          );
          message.success("已变基并快进合并");
          await load();
        } catch (e) {
          message.error(e instanceof ApiError ? e.message : "合并失败");
        } finally {
          setBusy(false);
        }
      },
    });
  };

  const onAbandon = () => {
    modal.confirm({
      title: "放弃拉取请求？",
      content: "状态将变为已放弃，不会删除分支。",
      okText: "放弃",
      okButtonProps: { danger: true },
      cancelText: "取消",
      onOk: async () => {
        setBusy(true);
        try {
          await apiSend(
            `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/abandon`,
            "POST",
          );
          message.success("已放弃");
          await load();
        } catch (e) {
          message.error(e instanceof ApiError ? e.message : "操作失败");
        } finally {
          setBusy(false);
        }
      },
    });
  };

  const submitReview = async (values: { state: string; body?: string }) => {
    setBusy(true);
    try {
      await apiSend(
        `/api/v1/projects/${projectKey}/repos/${repo}/pulls/${number}/reviews`,
        "POST",
        { state: values.state, body: values.body || "" },
      );
      message.success("审阅已提交");
      setReviewOpen(false);
      reviewForm.resetFields();
      await load();
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "提交失败");
    } finally {
      setBusy(false);
    }
  };

  if (loading && !pr) {
    return <Typography.Text type="secondary">加载中…</Typography.Text>;
  }
  if (!pr) {
    return <Empty description="拉取请求不存在" />;
  }

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/repos/${repo}/pulls`}>← 拉取请求</Link>
      </Typography.Paragraph>
      <Space align="start" style={{ width: "100%", justifyContent: "space-between", marginBottom: 8 }}>
        <div>
          <Typography.Title level={3} style={{ marginBottom: 8 }}>
            !{pr.number} {pr.title}{" "}
            <Tag color={statusColor[pr.status] || "default"}>{pr.status}</Tag>
          </Typography.Title>
          <Typography.Text type="secondary">
            {pr.authorName} ·{" "}
            <Typography.Text code>
              {pr.sourceBranch} → {pr.targetBranch}
            </Typography.Text>
            {pr.mergeCommitSha ? (
              <>
                {" · "}
                <Link
                  href={`/p/${projectKey}/repos/${repo}/commits/${pr.mergeCommitSha}`}
                >
                  {pr.mergeCommitSha.slice(0, 7)}
                </Link>
              </>
            ) : null}
          </Typography.Text>
        </div>
        <Space>
          <Tooltip title={actHint}>
            <Button disabled={!canAct || busy} onClick={() => setReviewOpen(true)}>
              审阅
            </Button>
          </Tooltip>
          <Tooltip title={actHint}>
            <Button type="primary" disabled={!canAct || busy} loading={busy} onClick={onMerge}>
              变基并快进合并
            </Button>
          </Tooltip>
          <Tooltip title={actHint}>
            <Button danger disabled={!canAct || busy} onClick={onAbandon}>
              放弃
            </Button>
          </Tooltip>
        </Space>
      </Space>

      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        message="合并策略（冻结）"
        description="将源分支变基到目标分支 tip 后快进；不提供 squash / merge commit。"
      />

      <div style={{ display: "flex", gap: 24, alignItems: "flex-start" }}>
        <div style={{ flex: 1, minWidth: 0 }}>
          <Tabs
            items={[
              {
                key: "overview",
                label: "概述",
                children: (
                  <div>
                    <Typography.Title level={5}>描述</Typography.Title>
                    {pr.description ? (
                      <HashText text={pr.description} projectKey={projectKey} />
                    ) : (
                      <Typography.Text type="secondary">无描述</Typography.Text>
                    )}
                    <Typography.Title level={5} style={{ marginTop: 24 }}>
                      审阅
                    </Typography.Title>
                    <List
                      locale={{ emptyText: "暂无审阅" }}
                      dataSource={reviews}
                      renderItem={(item) => (
                        <List.Item>
                          <Space direction="vertical" size={0}>
                            <Space>
                              <Typography.Text strong>{item.reviewerName}</Typography.Text>
                              <Tag color={reviewColor[item.state] || "default"}>{item.state}</Tag>
                              <Typography.Text type="secondary">
                                {new Date(item.createdAt).toLocaleString()}
                              </Typography.Text>
                            </Space>
                            {item.body ? <Typography.Paragraph>{item.body}</Typography.Paragraph> : null}
                          </Space>
                        </List.Item>
                      )}
                    />
                  </div>
                ),
              },
              {
                key: "files",
                label: "文件",
                children: diff ? (
                  <DiffView diff={diff} />
                ) : (
                  <Empty description="无变更或无法计算 diff" />
                ),
              },
              {
                key: "checks",
                label: "检查",
                children: (
                  <div>
                    {checkSha ? (
                      <Typography.Paragraph type="secondary" style={{ marginBottom: 12 }}>
                        源分支 tip：{" "}
                        <Link href={`/p/${projectKey}/repos/${repo}/commits/${checkSha}`}>
                          {checkSha.slice(0, 7)}
                        </Link>
                      </Typography.Paragraph>
                    ) : null}
                    <List
                      locale={{
                        emptyText: "暂无关联管道运行（推送匹配分支后将自动触发）",
                      }}
                      dataSource={checks}
                      renderItem={(item) => (
                        <List.Item>
                          <Space>
                            <Tag
                              color={
                                item.status === "succeeded"
                                  ? "success"
                                  : item.status === "failed"
                                    ? "error"
                                    : item.status === "running" || item.status === "queued"
                                      ? "processing"
                                      : "default"
                              }
                            >
                              {item.status}
                            </Tag>
                            <Link href={`/p/${projectKey}/pipelines/runs/${item.runId}`}>
                              #{item.runId} {item.pipelineName}
                            </Link>
                            <Typography.Text type="secondary">{item.trigger}</Typography.Text>
                          </Space>
                        </List.Item>
                      )}
                    />
                  </div>
                ),
              },
            ]}
          />
        </div>
        <div style={{ width: 260, flexShrink: 0 }}>
          <Typography.Title level={5}>审阅人</Typography.Title>
          <List
            size="small"
            locale={{ emptyText: "未指定审阅人" }}
            dataSource={(pr.assigneeIds || []).map((id) => {
              const m = members.find((x) => x.userId === id);
              const latest = [...reviews]
                .reverse()
                .find(
                  (r) =>
                    r.reviewerId === id ||
                    r.reviewerName === (m?.displayName || m?.username),
                );
              return {
                id,
                name: m?.displayName || m?.username || `用户 ${id}`,
                state: latest?.state,
              };
            })}
            renderItem={(item) => (
              <List.Item>
                <Space>
                  <span>{item.name}</span>
                  {item.state ? (
                    <Tag color={reviewColor[item.state] || "default"}>{item.state}</Tag>
                  ) : (
                    <Typography.Text type="secondary">待审阅</Typography.Text>
                  )}
                </Space>
              </List.Item>
            )}
          />
          <Typography.Title level={5} style={{ marginTop: 16 }}>
            关联工作项
          </Typography.Title>
          <Typography.Paragraph type="secondary" style={{ fontSize: 12 }}>
            关联不会自动更改状态
          </Typography.Paragraph>
          <List
            size="small"
            locale={{ emptyText: "无关联" }}
            dataSource={links}
            renderItem={(item) => (
              <List.Item>
                <Link href={`/p/${projectKey}/boards/${item.workItemId}`}>
                  #{item.workItemId} {item.title}
                </Link>
              </List.Item>
            )}
          />
        </div>
      </div>

      <Modal
        title="提交审阅"
        open={reviewOpen}
        onCancel={() => setReviewOpen(false)}
        footer={null}
        destroyOnClose
      >
        <Form
          form={reviewForm}
          layout="vertical"
          initialValues={{ state: "commented" }}
          onFinish={submitReview}
        >
          <Form.Item label="结果" name="state" rules={[{ required: true }]}>
            <Select
              options={[
                { value: "approved", label: "批准" },
                { value: "commented", label: "评论" },
                { value: "rejected", label: "拒绝" },
              ]}
            />
          </Form.Item>
          <Form.Item label="内容" name="body">
            <Input.TextArea rows={4} />
          </Form.Item>
          <Button type="primary" htmlType="submit" loading={busy} block>
            提交
          </Button>
        </Form>
      </Modal>
    </div>
  );
}

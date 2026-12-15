"use client";

import { ApiError, apiGet } from "@/lib/api/client";
import { Alert, Empty, List, Space, Tag, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Step = {
  id: number;
  stepIndex: number;
  name: string;
  status: string;
  exitCode?: number;
};

type Run = {
  id: number;
  pipelineId: number;
  pipelineName?: string;
  status: string;
  trigger: string;
  commitSha: string;
  branch: string;
  steps?: Step[];
};

type Artifact = {
  id: number;
  name: string;
  sizeBytes: number;
  downloadUrl?: string;
};

const statusColor: Record<string, string> = {
  queued: "default",
  running: "processing",
  pending: "default",
  succeeded: "success",
  failed: "error",
  canceled: "warning",
  skipped: "default",
};

export default function PipelineRunPage() {
  const { projectKey, runId } = useParams<{ projectKey: string; runId: string }>();
  const [run, setRun] = useState<Run | null>(null);
  const [artifacts, setArtifacts] = useState<Artifact[]>([]);
  const [logStep, setLogStep] = useState(0);
  const [logText, setLogText] = useState("");
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const res = await apiGet<{ run: Run; artifacts: Artifact[] }>(
        `/api/v1/projects/${projectKey}/pipelines/runs/${runId}`,
      );
      setRun(res.run);
      setArtifacts(res.artifacts || []);
      setError("");
      const steps = res.run.steps || [];
      const active =
        steps.find((s) => s.status === "running") ||
        steps.find((s) => s.status === "failed") ||
        steps[steps.length - 1];
      const idx = active?.stepIndex ?? 0;
      setLogStep(idx);
      const logs = await apiGet<{ content: string }>(
        `/api/v1/projects/${projectKey}/pipelines/runs/${runId}/logs?step=${idx}`,
      );
      setLogText(logs.content || "");
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "加载失败");
    }
  }, [projectKey, runId]);

  useEffect(() => {
    void load();
    const t = setInterval(() => {
      void load();
    }, 2000);
    return () => clearInterval(t);
  }, [load]);

  const waiting = run?.status === "queued";

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/pipelines`}>← 管道</Link>
        {run?.pipelineId ? (
          <>
            {" · "}
            <Link href={`/p/${projectKey}/pipelines/${run.pipelineId}`}>
              {run.pipelineName || `定义 #${run.pipelineId}`}
            </Link>
          </>
        ) : null}
      </Typography.Paragraph>
      <Space align="center" style={{ marginBottom: 12 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          运行 #{runId}
        </Typography.Title>
        {run ? <Tag color={statusColor[run.status]}>{run.status}</Tag> : null}
      </Space>
      {run ? (
        <Typography.Paragraph type="secondary">
          {run.branch} / {run.commitSha?.slice(0, 12)} · 触发 {run.trigger}
        </Typography.Paragraph>
      ) : null}
      {error ? <Alert type="error" message={error} style={{ marginBottom: 16 }} /> : null}
      {waiting ? (
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          message="等待 Agent 领取任务…"
          description={
            <>
              若长时间排队，请前往{" "}
              <Link href={`/p/${projectKey}/settings/agents`}>项目设置 → Agent 池</Link>{" "}
              按文档安装二进制（Compose 默认不含 Agent）。
            </>
          }
        />
      ) : null}

      <Typography.Title level={5}>步骤</Typography.Title>
      <List
        locale={{ emptyText: <Empty description="尚无步骤" /> }}
        dataSource={run?.steps || []}
        renderItem={(s) => (
          <List.Item
            style={{ cursor: "pointer" }}
            onClick={() => {
              setLogStep(s.stepIndex);
              void apiGet<{ content: string }>(
                `/api/v1/projects/${projectKey}/pipelines/runs/${runId}/logs?step=${s.stepIndex}`,
              ).then((logs) => setLogText(logs.content || ""));
            }}
          >
            <Space>
              <Tag color={statusColor[s.status]}>{s.status}</Tag>
              <span>
                #{s.stepIndex} {s.name}
              </span>
              {s.exitCode != null ? (
                <Typography.Text type="secondary">exit {s.exitCode}</Typography.Text>
              ) : null}
            </Space>
          </List.Item>
        )}
      />

      <Typography.Title level={5}>日志（步骤 #{logStep}）</Typography.Title>
      <pre
        style={{
          background: "#111",
          color: "#ddd",
          padding: 12,
          minHeight: 160,
          overflow: "auto",
          borderRadius: 6,
          fontFamily: "ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace",
        }}
      >
        {logText || (waiting ? "# 等待 Agent 领取任务…\n" : "# 暂无日志\n")}
      </pre>

      <Typography.Title level={5}>产物</Typography.Title>
      {artifacts.length === 0 ? (
        <Empty description="暂无产物" />
      ) : (
        <List
          dataSource={artifacts}
          renderItem={(a) => (
            <List.Item>
              <a href={a.downloadUrl || `#`} download={a.name}>
                {a.name}
              </a>
              <Typography.Text type="secondary" style={{ marginLeft: 12 }}>
                {a.sizeBytes} bytes
              </Typography.Text>
            </List.Item>
          )}
        />
      )}
    </div>
  );
}

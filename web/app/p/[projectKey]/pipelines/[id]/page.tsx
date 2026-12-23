"use client";

import { CodeHighlight } from "@/components/CodeHighlight";
import { useProjectRole } from "@/hooks/useProjectRole";
import { ApiError, apiGet, apiSend } from "@/lib/api/client";
import { READER_HINT } from "@/lib/format";
import { App, Button, Descriptions, Input, Space, Tooltip, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type Pipeline = {
  id: number;
  name: string;
  repoName?: string;
  yamlPath: string;
  defaultBranch: string;
  yamlPreview?: string;
};

type Run = { id: number };

export default function PipelineDefPage() {
  const { projectKey, id } = useParams<{ projectKey: string; id: string }>();
  const { message } = App.useApp();
  const router = useRouter();
  const [pipe, setPipe] = useState<Pipeline | null>(null);
  const [branch, setBranch] = useState("");
  const [running, setRunning] = useState(false);
  const { writable } = useProjectRole(projectKey);

  const load = useCallback(async () => {
    try {
      const p = await apiGet<Pipeline>(`/api/v1/projects/${projectKey}/pipelines/${id}`);
      setPipe(p);
      setBranch(p.defaultBranch);
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "加载失败");
    }
  }, [projectKey, id, message]);

  useEffect(() => {
    void load();
  }, [load]);

  const trigger = async () => {
    setRunning(true);
    try {
      const run = await apiSend<Run>(
        `/api/v1/projects/${projectKey}/pipelines/${id}/runs`,
        "POST",
        { branch: branch || undefined },
      );
      message.success(`已排队运行 #${run.id}`);
      router.push(`/p/${projectKey}/pipelines/runs/${run.id}`);
    } catch (e) {
      message.error(e instanceof ApiError ? e.message : "触发失败");
    } finally {
      setRunning(false);
    }
  };

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/pipelines`}>← 管道</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>
        {pipe?.name || `管道定义 #${id}`}
      </Typography.Title>
      <Descriptions bordered column={1} size="small" style={{ marginBottom: 16 }}>
        <Descriptions.Item label="仓库">{pipe?.repoName || "-"}</Descriptions.Item>
        <Descriptions.Item label="YAML 路径">{pipe?.yamlPath || "-"}</Descriptions.Item>
        <Descriptions.Item label="默认分支">{pipe?.defaultBranch || "-"}</Descriptions.Item>
      </Descriptions>
      <Space style={{ marginBottom: 16 }}>
        <Input
          style={{ width: 200 }}
          value={branch}
          onChange={(e) => setBranch(e.target.value)}
          placeholder="分支"
        />
        <Tooltip title={writable ? undefined : READER_HINT}>
          <Button
            type="primary"
            loading={running}
            disabled={!writable}
            onClick={() => void trigger()}
          >
            手动运行
          </Button>
        </Tooltip>
      </Space>
      <Typography.Title level={5}>YAML 预览</Typography.Title>
      <CodeHighlight
        code={pipe?.yamlPreview || "# 仓库中无 pipeline.yml 时使用内置 hello 示例"}
        language="yaml"
        maxHeight={420}
      />
    </div>
  );
}

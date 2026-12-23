"use client";

import { ApiError, apiGet, type Project, type User } from "@/lib/api/client";
import { App, Card, Col, Empty, List, Row, Tag, Typography } from "antd";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";

type WorkItem = {
  id: number;
  title: string;
  type: string;
  state: string;
};

type Run = {
  id: number;
  pipelineName?: string;
  status: string;
  branch: string;
};

type Repo = { name: string };
type Pull = {
  number: number;
  title: string;
  status: string;
  authorId?: number;
  assigneeIds?: number[];
  repoName?: string;
};

export default function OverviewPage() {
  const { projectKey } = useParams<{ projectKey: string }>();
  const router = useRouter();
  const { message } = App.useApp();
  const [mine, setMine] = useState<WorkItem[]>([]);
  const [runs, setRuns] = useState<Run[]>([]);
  const [prs, setPrs] = useState<Pull[]>([]);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      await apiGet<Project>(`/api/v1/projects/${projectKey}`);
      const me = await apiGet<User>("/api/v1/me");
      const [wis, runRes, repos] = await Promise.all([
        apiGet<{ items: WorkItem[] }>(
          `/api/v1/projects/${projectKey}/work-items?assignee=${me.id}`,
        ),
        apiGet<{ items: Run[] }>(`/api/v1/projects/${projectKey}/pipelines/runs?scope=all`),
        apiGet<{ items: Repo[] }>(`/api/v1/projects/${projectKey}/repos`),
      ]);
      setMine((wis.items || []).filter((w) => w.state !== "Closed").slice(0, 5));
      setRuns(
        (runRes.items || [])
          .filter((r) => r.status === "queued" || r.status === "running")
          .slice(0, 5),
      );
      const recent: Pull[] = [];
      for (const repo of repos.items || []) {
        const listed = await apiGet<{ items: Pull[] }>(
          `/api/v1/projects/${projectKey}/repos/${repo.name}/pulls?filter=active`,
        );
        for (const p of listed.items || []) {
          const related =
            p.authorId === me.id || (p.assigneeIds || []).includes(me.id);
          if (related || recent.length < 5) {
            recent.push({ ...p, repoName: repo.name });
          }
        }
      }
      const uniq: Pull[] = [];
      const seen = new Set<string>();
      for (const p of recent) {
        const k = `${p.repoName}#${p.number}`;
        if (seen.has(k)) continue;
        seen.add(k);
        const related =
          p.authorId === me.id || (p.assigneeIds || []).includes(me.id);
        if (related) uniq.push(p);
      }
      if (uniq.length < 5) {
        for (const p of recent) {
          const k = `${p.repoName}#${p.number}`;
          if (uniq.some((x) => `${x.repoName}#${x.number}` === k)) continue;
          uniq.push(p);
          if (uniq.length >= 5) break;
        }
      }
      setPrs(uniq.slice(0, 5));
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
      <Typography.Title level={3}>概览</Typography.Title>
      <Row gutter={[16, 16]}>
        <Col xs={24} md={8}>
          <Card
            title="我的工作项"
            loading={loading}
            extra={<Link href={`/p/${projectKey}/boards`}>查看全部</Link>}
          >
            <List
              locale={{ emptyText: <Empty description="没有指派给我的未关闭工作项" /> }}
              dataSource={mine}
              renderItem={(item) => (
                <List.Item>
                  <Link href={`/p/${projectKey}/boards/${item.id}`}>
                    #{item.id} {item.title}
                  </Link>
                  <Tag>{item.state}</Tag>
                </List.Item>
              )}
            />
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card
            title="进行中的管道"
            loading={loading}
            extra={<Link href={`/p/${projectKey}/pipelines`}>查看全部</Link>}
          >
            <List
              locale={{ emptyText: <Empty description="暂无排队或运行中的管道" /> }}
              dataSource={runs}
              renderItem={(item) => (
                <List.Item>
                  <Link href={`/p/${projectKey}/pipelines/runs/${item.id}`}>
                    #{item.id} {item.pipelineName || "管道"}
                  </Link>
                  <Tag color="processing">{item.status}</Tag>
                </List.Item>
              )}
            />
          </Card>
        </Col>
        <Col xs={24} md={8}>
          <Card
            title="最近拉取请求"
            loading={loading}
            extra={<Link href={`/p/${projectKey}/repos`}>查看仓库</Link>}
          >
            <List
              locale={{ emptyText: <Empty description="暂无活动中的拉取请求" /> }}
              dataSource={prs}
              renderItem={(item) => (
                <List.Item>
                  <Link
                    href={`/p/${projectKey}/repos/${item.repoName}/pulls/${item.number}`}
                  >
                    {item.repoName} !{item.number} {item.title}
                  </Link>
                </List.Item>
              )}
            />
          </Card>
        </Col>
      </Row>
    </div>
  );
}

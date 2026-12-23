"use client";

import {
  CloudServerOutlined,
  CodeOutlined,
  DashboardOutlined,
  LogoutOutlined,
  ProjectOutlined,
  SettingOutlined,
} from "@ant-design/icons";
import { ApiError, apiGet, apiSend, type Project, type User } from "@/lib/api/client";
import { Button, Dropdown, Layout, Menu, Select, Typography, theme } from "antd";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState, type ReactNode } from "react";

const { Header, Sider, Content } = Layout;

export function ProjectShell({
  projectKey,
  children,
}: {
  projectKey: string;
  children: ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const { token } = theme.useToken();
  const base = `/p/${projectKey}`;
  const [projects, setProjects] = useState<Project[]>([]);
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    void Promise.all([
      apiGet<{ items: Project[] }>("/api/v1/projects"),
      apiGet<User>("/api/v1/me"),
    ])
      .then(([res, me]) => {
        setProjects(res.items || []);
        setUser(me);
      })
      .catch((e) => {
        if (e instanceof ApiError && e.status === 401) {
          router.replace("/login");
        }
      });
  }, [router]);

  const selected = (() => {
    if (pathname.includes("/boards")) return ["boards"];
    if (pathname.includes("/repos")) return ["repos"];
    if (pathname.includes("/pipelines")) return ["pipelines"];
    if (pathname.includes("/settings")) return ["settings"];
    return ["overview"];
  })();

  const logout = async () => {
    try {
      await apiSend("/api/v1/auth/logout", "POST");
    } catch {
      /* ignore */
    }
    router.replace("/login");
  };

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Header
        style={{
          display: "flex",
          alignItems: "center",
          gap: 16,
          background: token.colorBgContainer,
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
          paddingInline: 20,
        }}
      >
        <Link href="/projects" style={{ textDecoration: "none" }}>
          <Typography.Title level={4} style={{ margin: 0 }}>
            AI DevOps
          </Typography.Title>
        </Link>
        <Select
          style={{ minWidth: 220 }}
          value={projectKey}
          options={
            projects.length
              ? projects.map((p) => ({
                  value: p.key,
                  label: `${p.name} (${p.key})`,
                }))
              : [{ value: projectKey, label: projectKey }]
          }
          onChange={(key) => router.push(`/p/${key}/overview`)}
        />
        <div style={{ flex: 1 }} />
        <Link href="/projects">项目列表</Link>
        <Dropdown
          menu={{
            items: [
              {
                key: "settings",
                label: <Link href="/user/settings">用户设置</Link>,
              },
              {
                key: "logout",
                icon: <LogoutOutlined />,
                label: "退出登录",
                onClick: () => void logout(),
              },
            ],
          }}
        >
          <Button type="text">{user?.displayName || user?.username || "账户"}</Button>
        </Dropdown>
      </Header>
      <Layout>
        <Sider width={200} theme="light" style={{ borderRight: `1px solid ${token.colorBorderSecondary}` }}>
          <Menu
            mode="inline"
            selectedKeys={selected}
            style={{ height: "100%", borderInlineEnd: 0 }}
            items={[
              {
                key: "overview",
                icon: <DashboardOutlined />,
                label: <Link href={`${base}/overview`}>概览</Link>,
              },
              {
                key: "boards",
                icon: <ProjectOutlined />,
                label: <Link href={`${base}/boards`}>Boards</Link>,
              },
              {
                key: "repos",
                icon: <CodeOutlined />,
                label: <Link href={`${base}/repos`}>Repos</Link>,
              },
              {
                key: "pipelines",
                icon: <CloudServerOutlined />,
                label: <Link href={`${base}/pipelines`}>Pipelines</Link>,
              },
              {
                key: "settings",
                icon: <SettingOutlined />,
                label: <Link href={`${base}/settings/general`}>项目设置</Link>,
              },
            ]}
          />
        </Sider>
        <Content style={{ padding: 24, background: token.colorBgLayout }}>
          {children}
        </Content>
      </Layout>
    </Layout>
  );
}

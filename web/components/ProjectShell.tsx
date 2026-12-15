"use client";

import {
  CloudServerOutlined,
  CodeOutlined,
  DashboardOutlined,
  ProjectOutlined,
  SettingOutlined,
} from "@ant-design/icons";
import { Layout, Menu, Typography, theme } from "antd";
import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

const { Header, Sider, Content } = Layout;

export function ProjectShell({
  projectKey,
  children,
}: {
  projectKey: string;
  children: ReactNode;
}) {
  const pathname = usePathname();
  const { token } = theme.useToken();
  const base = `/p/${projectKey}`;

  const selected = (() => {
    if (pathname.includes("/boards")) return ["boards"];
    if (pathname.includes("/repos")) return ["repos"];
    if (pathname.includes("/pipelines")) return ["pipelines"];
    if (pathname.includes("/settings")) return ["settings"];
    return ["overview"];
  })();

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Header
        style={{
          display: "flex",
          alignItems: "center",
          gap: 24,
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
        <Typography.Text type="secondary">项目 {projectKey}</Typography.Text>
        <div style={{ flex: 1 }} />
        <Link href="/projects" style={{ marginRight: 16 }}>
          项目列表
        </Link>
        <Link href="/user/settings">用户设置</Link>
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

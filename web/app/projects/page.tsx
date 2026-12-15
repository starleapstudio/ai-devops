"use client";

import { Button, Empty, Layout, Space, Table, Typography, theme } from "antd";
import Link from "next/link";

const { Header, Content } = Layout;

export default function ProjectsPage() {
  const { token } = theme.useToken();

  return (
    <Layout style={{ minHeight: "100vh" }}>
      <Header
        style={{
          display: "flex",
          alignItems: "center",
          background: token.colorBgContainer,
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
          paddingInline: 20,
        }}
      >
        <Typography.Title level={4} style={{ margin: 0 }}>
          AI DevOps
        </Typography.Title>
        <div style={{ flex: 1 }} />
        <Space>
          <Link href="/user/settings">用户设置</Link>
          <Link href="/login">登录</Link>
        </Space>
      </Header>
      <Content style={{ padding: 24 }}>
        <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
          <Typography.Title level={3} style={{ margin: 0 }}>
            我的项目
          </Typography.Title>
          <Button type="primary" disabled>
            新建项目
          </Button>
        </Space>
        <Table
          rowKey="key"
          locale={{ emptyText: <Empty description="还没有项目（骨架）" /> }}
          columns={[
            {
              title: "名称",
              dataIndex: "name",
              render: (name: string, row: { key: string }) => (
                <Link href={`/p/${row.key}/overview`}>{name}</Link>
              ),
            },
            { title: "标识", dataIndex: "key" },
            { title: "我的角色", dataIndex: "role" },
          ]}
          dataSource={[]}
          pagination={false}
        />
        <Typography.Paragraph type="secondary" style={{ marginTop: 16 }}>
          示例入口（无数据时）：{" "}
          <Link href="/p/demo/overview">/p/demo/overview</Link>
        </Typography.Paragraph>
      </Content>
    </Layout>
  );
}

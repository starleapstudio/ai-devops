"use client";

import { Button, Empty, Form, Select, Space, Table, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function BoardsPage() {
  const { projectKey } = useParams<{ projectKey: string }>();

  return (
    <div>
      <Space style={{ width: "100%", justifyContent: "space-between", marginBottom: 16 }}>
        <Typography.Title level={3} style={{ margin: 0 }}>
          工作项
        </Typography.Title>
        <Link href={`/p/${projectKey}/boards/new`}>
          <Button type="primary">新建工作项</Button>
        </Link>
      </Space>
      <Form layout="inline" style={{ marginBottom: 16 }}>
        <Form.Item label="类型">
          <Select
            allowClear
            style={{ width: 140 }}
            options={[
              { value: "Feature", label: "Feature" },
              { value: "UserStory", label: "User Story" },
              { value: "Bug", label: "Bug" },
              { value: "Support", label: "Support" },
            ]}
          />
        </Form.Item>
        <Form.Item label="状态">
          <Select
            allowClear
            style={{ width: 120 }}
            options={["New", "Active", "Resolved", "Closed"].map((v) => ({
              value: v,
              label: v,
            }))}
          />
        </Form.Item>
        <Form.Item label="迭代">
          <Select allowClear style={{ width: 140 }} options={[]} placeholder="全部" />
        </Form.Item>
        <Form.Item label="版本">
          <Select allowClear style={{ width: 140 }} options={[]} placeholder="全部" />
        </Form.Item>
      </Form>
      <Table
        rowKey="id"
        locale={{ emptyText: <Empty description="本筛选条件下无工作项" /> }}
        columns={[
          { title: "ID", dataIndex: "id", width: 80 },
          { title: "类型", dataIndex: "type", width: 100 },
          { title: "标题", dataIndex: "title" },
          { title: "状态", dataIndex: "state", width: 100 },
          { title: "指派人", dataIndex: "assignee", width: 120 },
          { title: "迭代", dataIndex: "iteration", width: 120 },
          { title: "版本", dataIndex: "version", width: 100 },
        ]}
        dataSource={[]}
        pagination={{ pageSize: 20 }}
      />
    </div>
  );
}

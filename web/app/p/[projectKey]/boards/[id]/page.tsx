"use client";

import { Alert, Col, Form, Row, Select, Typography } from "antd";
import Link from "next/link";
import { useParams } from "next/navigation";

export default function WorkItemDetailPage() {
  const { projectKey, id } = useParams<{ projectKey: string; id: string }>();

  return (
    <div>
      <Typography.Paragraph>
        <Link href={`/p/${projectKey}/boards`}>← 工作项</Link>
      </Typography.Paragraph>
      <Typography.Title level={3}>
        #{id} 工作项详情（骨架）
      </Typography.Title>
      <Row gutter={24}>
        <Col xs={24} md={16}>
          <Typography.Paragraph type="secondary">
            描述 Markdown 与 `#编号` 跳转待接入。
          </Typography.Paragraph>
        </Col>
        <Col xs={24} md={8}>
          <Form layout="vertical">
            <Form.Item label="状态（仅手动）" name="state" initialValue="New">
              <Select
                options={["New", "Active", "Resolved", "Closed"].map((v) => ({
                  value: v,
                  label: v,
                }))}
              />
            </Form.Item>
          </Form>
          <Alert
            type="info"
            showIcon
            message="关联不会自动更改状态"
            description="侧栏关联列表（PR / 提交 / 运行）待接入。"
          />
        </Col>
      </Row>
    </div>
  );
}

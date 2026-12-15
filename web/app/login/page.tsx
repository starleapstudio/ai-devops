"use client";

import { Button, Card, Form, Input, Typography } from "antd";
import Link from "next/link";

export default function LoginPage() {
  return (
    <div
      style={{
        minHeight: "100vh",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        padding: 24,
      }}
    >
      <Card style={{ width: 400 }}>
        <Typography.Title level={3} style={{ textAlign: "center", marginBottom: 4 }}>
          AI DevOps
        </Typography.Title>
        <Typography.Paragraph type="secondary" style={{ textAlign: "center" }}>
          自托管研发协作
        </Typography.Paragraph>
        <Form layout="vertical" onFinish={() => undefined}>
          <Form.Item
            label="用户名或邮箱"
            name="username"
            rules={[{ required: true, message: "请输入用户名或邮箱" }]}
          >
            <Input autoComplete="username" />
          </Form.Item>
          <Form.Item
            label="密码"
            name="password"
            rules={[{ required: true, message: "请输入密码" }]}
          >
            <Input.Password autoComplete="current-password" />
          </Form.Item>
          <Button type="primary" htmlType="submit" block disabled>
            登录（API 待实现）
          </Button>
        </Form>
        <Typography.Paragraph style={{ marginTop: 16, marginBottom: 0 }}>
          还没有账号？<Link href="/register">注册</Link>
        </Typography.Paragraph>
      </Card>
    </div>
  );
}

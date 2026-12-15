"use client";

import { ApiError, apiSend, type User } from "@/lib/api/client";
import { App, Button, Card, Form, Input, Typography } from "antd";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

export default function LoginPage() {
  const router = useRouter();
  const { message } = App.useApp();
  const [loading, setLoading] = useState(false);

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
        <Form
          layout="vertical"
          onFinish={async (values: { username: string; password: string }) => {
            setLoading(true);
            try {
              await apiSend<User>("/api/v1/auth/login", "POST", values);
              message.success("登录成功");
              router.replace("/projects");
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "登录失败");
            } finally {
              setLoading(false);
            }
          }}
        >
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
          <Button type="primary" htmlType="submit" block loading={loading}>
            登录
          </Button>
        </Form>
        <Typography.Paragraph style={{ marginTop: 16, marginBottom: 0 }}>
          还没有账号？<Link href="/register">注册</Link>
        </Typography.Paragraph>
      </Card>
    </div>
  );
}

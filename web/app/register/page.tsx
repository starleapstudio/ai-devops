"use client";

import { ApiError, apiSend, type User } from "@/lib/api/client";
import { App, Button, Card, Form, Input, Typography } from "antd";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

type FormValues = {
  username: string;
  email: string;
  displayName?: string;
  password: string;
  confirm: string;
};

export default function RegisterPage() {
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
        <Typography.Title level={3} style={{ textAlign: "center" }}>
          注册
        </Typography.Title>
        <Form
          layout="vertical"
          onFinish={async (values: FormValues) => {
            if (values.password !== values.confirm) {
              message.error("两次密码不一致");
              return;
            }
            setLoading(true);
            try {
              await apiSend<User>("/api/v1/auth/register", "POST", {
                username: values.username,
                email: values.email,
                displayName: values.displayName,
                password: values.password,
              });
              message.success("注册成功");
              router.replace("/projects");
            } catch (e) {
              message.error(e instanceof ApiError ? e.message : "注册失败");
            } finally {
              setLoading(false);
            }
          }}
        >
          <Form.Item label="用户名" name="username" rules={[{ required: true }]}>
            <Input autoComplete="username" />
          </Form.Item>
          <Form.Item
            label="邮箱"
            name="email"
            rules={[{ required: true, type: "email" }]}
          >
            <Input autoComplete="email" />
          </Form.Item>
          <Form.Item label="显示名" name="displayName">
            <Input />
          </Form.Item>
          <Form.Item
            label="密码"
            name="password"
            rules={[{ required: true, min: 8, message: "至少 8 位" }]}
          >
            <Input.Password autoComplete="new-password" />
          </Form.Item>
          <Form.Item
            label="确认密码"
            name="confirm"
            dependencies={["password"]}
            rules={[{ required: true }]}
          >
            <Input.Password autoComplete="new-password" />
          </Form.Item>
          <Button type="primary" htmlType="submit" block loading={loading}>
            注册
          </Button>
        </Form>
        <Typography.Paragraph style={{ marginTop: 16, marginBottom: 0 }}>
          已有账号？<Link href="/login">登录</Link>
        </Typography.Paragraph>
      </Card>
    </div>
  );
}

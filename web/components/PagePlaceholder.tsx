"use client";

import { Alert, Typography } from "antd";

export function PagePlaceholder({
  title,
  description,
}: {
  title: string;
  description?: string;
}) {
  return (
    <div>
      <Typography.Title level={3}>{title}</Typography.Title>
      {description ? (
        <Typography.Paragraph type="secondary">{description}</Typography.Paragraph>
      ) : null}
      <Alert
        type="info"
        showIcon
        message="Phase 0 页面骨架"
        description="路由与 Ant Design 中文布局已就绪；业务数据将在后续任务接入。"
      />
    </div>
  );
}

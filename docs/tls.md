# TLS / HTTPS

设计安全底线要求传输走 HTTPS。默认 Compose 与服务器编排仍用 HTTP，方便内网测试：

- `deploy/compose/Caddyfile`：`auto_https off`，监听 `:80`
- `deploy/server/Caddyfile`：同上

日常部署请改用 HTTPS。

## 推荐路径：Caddy 自动证书

1. 准备可解析到本机的域名，并放行 80/443。
2. 用示例替换 Caddyfile：

```bash
cd deploy/compose
cp Caddyfile.https.example Caddyfile
# 把 devops.example.com 改成你的域名
```

3. 在 `.env` 中设置：

```bash
APP_BASE_URL=https://devops.example.com
HTTP_PORT=80
HTTPS_PORT=443
```

4. 重启：`docker compose up -d --build`

Caddy 会申请并续期 Let's Encrypt 证书。Git clone URL、Cookie、`APP_BASE_URL` 都必须是 `https://`。

## 自备证书或反向代理

若前面已有 Nginx / 负载均衡终止 TLS：

- 保持 Caddy 只在内网听 HTTP，或
- 在 Caddy 中写 `tls /path/cert.pem /path/key.pem`

无论哪种，对外入口必须是 HTTPS，且 `APP_BASE_URL` 与浏览器访问地址一致，否则 Cookie 与 clone URL 会错。

## 不在本文件范围

SSH Git（`:2222`）是独立传输，不经过 Caddy TLS。SSH 使用主机密钥与用户公钥，见 [git-ssh.md](git-ssh.md)。

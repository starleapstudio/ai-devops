# Git clone / push（HTTPS 与 SSH）

平台内置 Git。同一仓库提供两条传输：

| 协议 | Clone URL | 凭证 |
|------|-----------|------|
| HTTPS | `{APP_BASE_URL}/git/{projectKey}/{repo}.git` | 用户名任意，密码为 PAT（需 `repo:read` / `repo:write`） |
| SSH | `ssh://git@{SSH_PUBLIC_HOST}:{SSH_PUBLIC_PORT}/{projectKey}/{repo}.git` | 用户设置中已登记的 SSH 公钥；登录名 `git` 或本人用户名 |

Compose 默认把容器 `2222` 映射到宿主机 `SSH_PORT`（默认 **2222**）。Caddy 只反代 HTTP，**不**转发 SSH。

## 登记公钥

1. 本机生成密钥（若还没有）：

```bash
ssh-keygen -t ed25519 -C "you@example.com" -f ~/.ssh/id_ed25519_aidevops
```

2. 登录 Web → **用户设置 → SSH 公钥**，粘贴 `~/.ssh/id_ed25519_aidevops.pub` 全文。
3. 权限与仓库 ACL 一致：项目角色（admin / developer / reader）∩ 可选的仓库级覆盖。reader 可 clone，不可 push；developer 被覆盖为 `read` 后同样不可 push。

## 本地 clone / push

Compose 已启动且公钥已登记后：

```bash
export GIT_SSH_COMMAND='ssh -i ~/.ssh/id_ed25519_aidevops -o IdentitiesOnly=yes -p 2222'

git clone ssh://git@localhost:2222/demo/app.git
cd app
# 修改文件后
git add .
git commit -m "update"
git push origin HEAD
```

首次连接会提示主机指纹（TOFU）。主机密钥保存在 Git 数据卷，重建容器但保留 `git_data` 时指纹不变。

也可用 scp 风格（非 22 端口时请显式写端口）：

```bash
git clone ssh://git@localhost:2222/demo/app.git
```

## 本机直接跑 API（非 Compose）

```bash
export SSH_ADDR=:2222
export SSH_PUBLIC_HOST=127.0.0.1
export SSH_PUBLIC_PORT=2222
export GIT_DATA_DIR=./data/git
./bin/api
```

关闭 SSH：`SSH_ADDR=off`。

## 排障

- `Permission denied (publickey)`：公钥未登记、指纹不匹配，或 SSH 登录名不是 `git`/本人用户名。
- `repository not found` / `forbidden`：项目或仓库名错误，或当前用户无读/写权限。
- 连不上端口：确认 Compose 已映射 `2222`，且本机防火墙放行；生产栈 `deploy/server` 同样映射 SSH，与 Caddy `8181` HTTP 入口分开。

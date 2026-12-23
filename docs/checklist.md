# v0.1 核对清单

对照 `mvp-design.md` / `mvp-ux.md` 与缺口报告 §3（不含 v2）。状态含义：

- **done**：`main` 上已经具备
- **in this PR**：本 PR 落地
- **still open**：尚未完成

更新时间：2026-12-23（Asia/Shanghai）。

## 主闭环（main 已有）

| 项 | 状态 |
|----|------|
| 注册登录、项目与成员 | done |
| 仓库、HTTPS Git、文件树 / blob / 提交列表 | done |
| 工作项 CRUD、手动改状态、描述 `#编号` 关联 | done |
| PR 创建 / 审阅 / 放弃 / 变基并快进合并 | done |
| 管道手动运行、日志、产物、Agent 长轮询 | done |
| PAT、SSH 公钥、仓库权限、Secrets | done |

## §3.1 浏览与审阅

| # | 项 | 状态 |
|---|----|------|
| 1 | 提交详情页、SHA 可点、单提交 diff API | in this PR |
| 2 | 文件预览、PR unified diff、YAML 语法高亮 | in this PR |

## §3.2 冻结决策与 UX

| # | 项 | 状态 |
|---|----|------|
| 3 | 提交消息 `#编号` 自动关联并可跳转（不改状态） | in this PR |
| 4 | 工作项侧栏 PR / 提交 / 运行可点击跳转 | in this PR |
| 5 | 概览：我的工作项、进行中管道、最近 PR | in this PR |

## §3.3 运维底线

| # | 项 | 状态 |
|---|----|------|
| 6 | 备份/恢复文档 + 恢复演练记录 | in this PR |
| 7 | 产物 TTL 清理（`ARTIFACT_TTL_DAYS`） | in this PR |
| 8 | Agent 心跳超时回收 Job | in this PR |
| 9 | 定时 `git gc` | in this PR |

说明：第 6 项已写入 `docs/backup.md`，并完成 `git_data` / `artifact_data` 的文件级打包往返。完整 MariaDB dump/restore 需在有 Docker Compose 的测试服再跑一遍，记录表留了抽查空位。

## §3.4 UX 细节

| # | 项 | 状态 |
|---|----|------|
| 10 | 顶栏项目切换器 + 退出登录 | in this PR |
| 11 | 文件树「最近提交」摘要列 | in this PR |
| 12 | PR 列表检查点、创建时审阅人、详情侧栏审阅人 | in this PR |
| 13 | 运行取消 / 重跑、列表时长列 | in this PR |
| 14 | 工作项描述 Markdown 渲染（仍支持 `#编号`） | in this PR |
| 15 | PAT 过期 / 最后使用列，创建时可设过期 | in this PR |
| 16 | reader 禁用 + Tooltip：PR 合并/审阅/放弃、管道手动运行 | in this PR |
| 17 | 迭代 / 版本管理页（列表、改日期、重命名） | in this PR |
| 18 | TLS 说明与 HTTPS Caddy 示例（默认仍 HTTP） | in this PR |

## 测试

| 项 | 状态 |
|----|------|
| Go UT 绿灯，`make cover` 核心包 ≥80% | in this PR |
| PyTest AT 覆盖新增 API | in this PR |
| 浏览器 E2E | still open（按约定人工灰发，本 PR 不做） |

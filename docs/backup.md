# 备份与恢复

需要同时保住三份数据，缺一不可：

| 数据 | 位置 | 内容 |
|------|------|------|
| MariaDB | 卷 `maria_data` | 用户、项目、工作项、PR 元数据、管道运行、PAT、权限 |
| Git 裸仓 | 卷 `git_data`（`GIT_DATA_DIR`） | 仓库对象、引用、SSH 主机密钥 |
| 产物 | 卷 `artifact_data`（`ARTIFACT_DATA_DIR`） | 管道上传的 artifact 文件 |

只恢复数据库、不恢复 `git_data`，页面能列出仓库但 clone / 浏览会空。只恢复 Git、不恢复数据库，仓库对不上项目。

## 备份

在 Compose 目录执行。先记下当前镜像标签，便于对照恢复。

```bash
cd deploy/compose   # 或 deploy/server
mkdir -p backups/$(date +%Y%m%d-%H%M%S)
STAMP=$(ls -1dt backups/* | head -1)

# 1) 数据库（不停库；一致性依赖 InnoDB）
docker compose exec -T db \
  mysqldump -uai -pai --single-transaction --routines --triggers ai_devops \
  > "$STAMP/ai_devops.sql"

# 2) Git 与产物：从运行中的卷打包
docker run --rm \
  -v "$(docker compose ps -q api | xargs docker inspect -f '{{range .Mounts}}{{if eq .Destination "/data/git"}}{{.Name}}{{end}}{{end}}')":/git:ro \
  -v "$(docker compose ps -q api | xargs docker inspect -f '{{range .Mounts}}{{if eq .Destination "/data/artifacts"}}{{.Name}}{{end}}{{end}}')":/art:ro \
  -v "$PWD/$STAMP":/out \
  alpine:3.20 \
  sh -c 'tar -C /git -czf /out/git_data.tgz . && tar -C /art -czf /out/artifact_data.tgz .'
```

更稳妥的做法：短暂停 API 再备份，避免 dump 与 Git 引用出现一瞬间不一致。

```bash
docker compose stop api
# 执行上面的 dump 与 tar
docker compose start api
```

把 `$STAMP` 目录拷到机器外。保留周期由运维自定；产物另有 TTL（默认 14 天，`ARTIFACT_TTL_DAYS`），过期文件会被 API 维护任务删除，备份策略应覆盖你需要的窗口。

## 恢复

1. 停 API，避免写入。
2. 恢复数据库：

```bash
docker compose stop api
docker compose exec -T db mysql -uai -pai ai_devops < backups/<stamp>/ai_devops.sql
```

3. 恢复 Git 与产物卷（先清空再解压，避免残留）：

```bash
docker run --rm \
  -v <compose项目名>_git_data:/git \
  -v <compose项目名>_artifact_data:/art \
  -v "$PWD/backups/<stamp>":/in:ro \
  alpine:3.20 \
  sh -c 'rm -rf /git/* /art/* && tar -C /git -xzf /in/git_data.tgz && tar -C /art -xzf /in/artifact_data.tgz'
```

卷名用 `docker volume ls` 确认。`git_data` 里应包含各 `*.git` 目录以及 `ssh_host_ed25519_key`（若已启用 SSH）。

4. 启动 API：`docker compose start api`，检查 `/healthz`，再 clone 一个仓库、打开一个工作项、下载一个未过期产物。

## 恢复演练步骤

在**非生产**或维护窗口做一次，并填写下面记录。

1. 按「备份」生成一套 `sql + git_data.tgz + artifact_data.tgz`。
2. 记录抽查点：某个项目 key、仓库名、最近提交 SHA、一个工作项 ID、一个产物名。
3. 在另一套 Compose（或停写后）按「恢复」操作。
4. 核对：登录、打开工作项、文件树能看到抽查 SHA 的文件、HTTPS clone 成功、产物能下载。
5. 把结果写入演练记录。

## 演练记录

| 字段 | 内容 |
|------|------|
| 日期 | 2026-12-23（Asia/Shanghai） |
| 环境 | 实现本说明的开发环境（无 Docker / 无 MariaDB 守护进程） |
| 操作 | 用临时目录模拟 `git_data` 与 `artifact_data`：写入样例后 `tar` 打包，清空目录，再解压核对文件仍在 |
| 结果 | 文件级往返成功（打包 → 清空 → 解压后样例文件仍在）。完整 MariaDB dump/restore 需在有 Compose 的机器上按上文再做一遍，并补全下表抽查点 |
| 抽查 | 待测试服执行：项目 key / 仓库 / SHA / 工作项 / 产物 |
| 执行人 | 实现代理（文档与步骤已入库；生产演练留给运维） |

运维在测试服跑完后，把本表改成实际日期、抽查值和「通过 / 失败」。

## 维护任务（与备份相关）

API 进程内定时执行：

- 产物 TTL：`ARTIFACT_TTL_DAYS`（默认 14），间隔 `ARTIFACT_CLEANUP_INTERVAL_SEC`
- Agent 心跳超时回收：`AGENT_HEARTBEAT_TIMEOUT_SEC`（默认 90）
- Git GC：`GIT_GC_INTERVAL_HOURS`（默认 24），对 `GIT_DATA_DIR` 下每个 `*.git` 执行 `git gc --auto`

这些任务**不能替代备份**。GC 与 TTL 会删对象，备份必须覆盖你仍要找回的数据。

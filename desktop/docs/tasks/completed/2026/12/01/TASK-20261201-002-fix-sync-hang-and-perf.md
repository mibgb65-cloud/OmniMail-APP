# TASK-20261201-002: 修复邮箱同步卡死、补齐实时进度诊断并优化多账号内存与 CPU 峰值

- **状态**：Completed（代码已提交、自动化验证通过、Windows 本地 Alpha 23 已构建）
- **实现提交**：`92e0dc9beaecb1845a1363a11cec025f8a596869`（`fix(sync): 修复邮箱同步偶发卡死并优化多账号内存与列表性能`）
- **关联 Issue**：[#35](https://github.com/mibgb65-cloud/OmniMail-APP/issues/35)、[#37](https://github.com/mibgb65-cloud/OmniMail-APP/issues/37)
- **分支 / 工作树**：`fix/sync-hang-and-perf`（独立工作树 `.task/fix-sync-perf`，基于 `origin/dev`，与主工作区 `#17` 完全隔离且未新增 `schema_migrations` 版本号）
- **关联文档**：[`docs/architecture/OVERVIEW.md`](../../../../../architecture/OVERVIEW.md)

## 1. 原始需求与根因汇总

1. **同步偶发卡死与慢同步（Issue #35）**：
   - `ConnectIMAP` 登录成功后清空了 Socket 超时，`FlushOpQueue`、`DiscoverMailboxes`、`Select`、`syncExistingFlags`、`UIDSearch` 与 `Logout` 在半开连接下无限阻塞；
   - `IDLE` 推送唤醒每次仍遍历全部标准目录，`syncExistingFlags` 全表扫描历史未读；异常退出后 `accounts.status='syncing'` 可能残留；
   - 顶栏胶囊在 `syncing` 期间点击无响应，缺乏实时阶段/耗时展示与直达重连/日志导出入口；另存诊断包取消时仍写入内部目录。
2. **14+ 多账号全量同步 ~1 GB 内存峰值与高 CPU 占用（Issue #37）**：
   - `cas.go` 每次读写 `.eml.zst` 均重新实例化 `zstd.Writer` / `zstd.Reader`；
   - `ListMessages` 逐封调用 `GetMessageItem`（50 次 `N+1` 查询并传输完整 HTML/邮件头），且 `needsLegacyHTMLBlobRebuild` 将所有无 `<style>` 邮件误判为需解压 `.eml.zst` 重建；
   - 14+ 账户并发同步无全局信号量限制，单批 25 封大附件邮件无字节上限；前端 `onMailDelta` 高频无节流重拉全量通讯录/黑名单/规则，`outbox.Scheduler` 空队列每秒轮询。

## 2. 实际改动摘要

1. **存储、列表批量查询与发件按需唤醒（#37）**：
   - `desktop/internal/storage/cas.go`：改为包级并发安全单例 `sharedZstdCodecs()`（`WithEncoderConcurrency(2)` + `WithDecoderConcurrency(0)`）；
   - `desktop/internal/storage/db.go`：在连接 DSN 与 PRAGMA 增加 `cache_size(-16000)` 限制单库页缓存上限（不改动 `RunMigrations`）；
   - `desktop/internal/search/list_batch.go`、`query.go`、`detail_cid.go` 与 `desktop/internal/mailrepair/`：`ListMessages` 改为 `1 + 2` 批量查询（不查正文与原始头），修正 `needsLegacyHTMLBlobRebuild` 死循环判据并加进程内单次检查去重；前端 `mailOtpMerge.ts` 保留已水合阅读器详情防闪烁；
   - `desktop/internal/outbox/scheduler.go`、`job_events.go`、`queue_ops.go`：改为最近到期 `Timer` + `wakeCh` 事件唤醒，空队列零轮询。
2. **IMAP 命令超时、IDLE 快速路径、并发信号量与飞行快照（#35 + #37）**：
   - `desktop/internal/mailproto/imap_connect.go`、`desktop/internal/syncer/imap_timeout.go`：新增 20s 认证超时、25s 控制/标志超时、30s 刷队列超时、3s 登出超时与单轮 4 分钟总超时，超时主动关闭底层连接打断半开阻塞，并记录连接路由；
   - `desktop/internal/syncer/worker*.go`、`mailbox_flags.go`、`manager.go`：全局 4 槽同步并发信号量、单批 20 MiB `RFC822.SIZE` 自适应切分与入库后切片置空；`IDLE` 唤醒且已初始化收件箱时仅同步 `INBOX`；历史未读标志对账上限收敛为 240 封；会话打开时自动清理残留 `status='syncing'`；支持 `WorkerSnapshots()` 与 `AccountService.ReconnectSync`。
3. **诊断包快照增强、顶栏实时进度浮层与事件合并（#35 + #37）**：
   - `desktop/internal/diagnostics/bundle_export.go`、`desktop/services/diagnostic_service.go`：诊断包写入 `inFlightWorkers` 快照与脱敏 `sync-rolling-redacted.log`，修复保存对话框取消仍静默落盘问题；
   - `desktop/frontend/src/state/syncChipModel.ts`、`SyncStatusPopover.tsx`、`SyncingAccountRows.tsx`、`SyncTab.tsx`：顶栏 `正在同步…` 支持点击展开实时账户阶段与秒数，超过 15 秒显示慢同步横幅及「重连同步 / 导出诊断日志」，「设置 → 同步与网络」新增同步日志与 `.zip` 诊断包直达卡片；
   - `desktop/frontend/src/state/mailDeltaCoalescer.ts`、`useDesktopBridge.ts`、`useWorkspaceStore.ts`、`useAppActions.ts`：`omnimail:mail:delta` 250ms 去重合并，增量刷新改为轻量 `refreshAccountsOnly()`，手动同步提示与真实同步状态对齐。

## 3. 验证结果与未验证事项

- **已执行验证（全部通过）**：
  - 在 `.task/fix-sync-perf` 执行全量单文件行数审计：所有手写新增/改动 `.go`、`.ts`、`.tsx`、`.css`、`.mjs` 文件均 `<= 200` 行；
  - 执行 `task verify` 全绿通过（退出码 `0`）：Wails v3 TS 绑定生成、`gofmt`、`prettier --check`、`eslint`（0 error）、`tsc --noEmit` + Vite 构建、Node 测试（`165/165` 通过）、Vitest 组件测试（`17/17` 文件、`36/36` 用例通过）、`go vet ./...`、`go test ./...`（24 个 Go 测试包全绿，含新增 `cas_zstd_test.go`、`list_batch_test.go`、`sync_perf_timeout_test.go`、`bundle_snapshots_test.go`、`scheduler_wakeup_test.go`）及 `bin/omnimail.exe` 开发版构建；
  - 核查主工作区 `E:\go\new\wails3-v\newui\OmniMail-APP` 分支 `feat/contact-chat-view` 未受任何污染。
- **未验证事项**：
  - 未在 14 个真实外部邮箱在线环境下启动桌面 GUI 进行长时任务管理器实测（待本地覆盖更新 Alpha 23 后实机观察）。

## 4. Windows 本地 Alpha 23 构建记录（2026-12-01）

- 从实现提交 `92e0dc9` 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.23`，前端生产压缩构建、Windows amd64 无 CGO 生产编译与 NSIS 打包均通过；Alpha 安装包仅用于本地覆盖更新验收，不推送标签或触发线上发版。
- 主工作区产物：`dist/release/v0.0.2-alpha.23/OmniMail-windows-Setup-v0.0.2.alpha.23.exe`（`8,108,768` 字节 / `7.73 MB`），产品版本 `v0.0.2-alpha.23`，PE 数字版本 `0.0.2.23`。
- SHA-256：`1fef8a63fa1a21e327fb6281dadd89b4b57d214569d96164f32d85bb8861eed3`（与同目录 `SHA256SUMS.txt` 复核一致）。
- 签名：使用本地代码签名证书 `CN=OmniMail`（指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）完成主程序与安装包双重签名；未运行安装器、未启动桌面程序、未更改系统证书信任设置。

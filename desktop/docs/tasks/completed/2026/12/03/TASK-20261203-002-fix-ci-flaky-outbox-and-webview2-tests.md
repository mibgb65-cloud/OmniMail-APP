# TASK-20261203-002：修复 CI 偶发 outbox 投递竞态与 Windows WebView2 冷启超时

- **状态**：Completed
- **所属端**：`desktop/`
- **创建日期**：2026-12-03
- **完成日期**：2026-12-03
- **分支**：`fix/ci-flaky-outbox-and-webview2-tests`（基于 `origin/dev` `244f1fd`）
- **实现提交**：`9aed842`

## 背景与问题根因

在 `v0.0.2-beta.4` 晋级与发版 CI/Release 流水线中，先后复现了两处既有测试稳定性问题：

1. **`internal/outbox` 异步投递竞态（`TestIdentityLockAndUndoSendRace`）**：
   - `SendDraft(..., BypassUndoWindow: true)` 在 `persistJob` 中直接 `go s.processDueJobs(sess.Ctx, sess)`，该后台协程未受互斥序列化也未纳入生命周期等待；
   - 测试在 `SendDraft` 返回后紧接着同步调用 `sched.processDueJobs(sess.Ctx, sess)`，当后台协程抢先将任务置为 `sending` 时，主协程的 `processDueJobs` 未捞到待发任务立即返回，导致断言命中 `expected 1 SMTP delivery, got 0` 或 `State:sending`；同时未受管理的后台协程在 `OnSessionClosing` / 测试关闭数据库时存在潜在竞态。
2. **`internal/musemail` Windows 独立 WebView2 宿主初始化超时（`TestIsolatedWebView2HostLaunchAndCookieExtractionOnWindows`）**：
   - `login_host_windows.go` 对 Edge WebView2 STA 宿主初始化硬编码 `15 * time.Second` 超时，且超时误复用 `errGatewayTimeout()`（「连接 Muse 邮件服务响应超时」）；
   - GitHub `windows-latest` Runner 并行跑 28 个 Go 测试包且首次冷启 WebView2 时，初始化常在 15.5s–17.5s 触发边界超时。

## 实际改动

1. **串行化与收敛 `outbox.Scheduler` 异步投递生命周期**：
   - `desktop/internal/outbox/scheduler.go`（193 行）：新增 `deliverMu sync.Mutex` 与 `asyncWG sync.WaitGroup`，`OnSessionClosing` 末尾等待 `asyncWG.Wait()`；
   - `desktop/internal/outbox/job_events.go`（103 行）：新增 `spawnProcessDueJobs(sess)` 统一托管异步投递协程；
   - `desktop/internal/outbox/deliver.go`（195 行）：`processDueJobs` 加 `deliverMu` 互斥锁，消除并发抢占中途穿透返回；
   - `desktop/internal/outbox/queue_persist.go`（125 行）与 `desktop/internal/outbox/queue_ops.go`（91 行）：替换裸 `go s.processDueJobs` 为 `s.spawnProcessDueJobs(sess)`；
   - `desktop/internal/outbox/outbox_test.go`（191 行）与 `desktop/internal/outbox/live_send_test.go`（152 行）：同步等待 `sched.asyncWG.Wait()` 并在 `t.Cleanup` 收敛后台协程。
2. **放宽 Windows WebView2 冷启超时并区分错误文案**：
   - `desktop/internal/musemail/errors.go`（196 行）：新增 `errWebViewInitTimeout()`（保留 `ERR_MUSE_GATEWAY_TIMEOUT`，标记 `[webview2_init]` 阶段与本地宿主初始化超时提示）；
   - `desktop/internal/musemail/login_host_windows.go`（199 行）：将初始化超时由 `15s` 放宽至 `45s` 并返回 `errWebViewInitTimeout()`；
   - `desktop/internal/musemail/webview_vtbl_windows_test.go`（194 行）：将 Cookie 提取测试超时从 `5s` 放宽至 `15s`。

## 验证结果

- **源码行数校验**：全部 10 个改动文件物理行数均严格 `<= 200` 行；
- **定向压测**：
  - `go test -count=30 ./internal/outbox`：30/30 全绿（`16.275s`）；
  - `go test -count=3 ./internal/musemail`：3/3 全绿（`8.744s`）；
- **全量门禁**：`task verify`（Node `v22.19.0` / pnpm `12.6.0`）全绿——Wails 绑定、`gofmt`、Prettier、ESLint（`0 errors`）、TypeScript + Vite 构建、170 项 Node 单测、30 套共 61 项 Vitest 单测、`go vet`、28 个 Go 测试包全绿；
- **跨平台校验**：`darwin/arm64`（`-tags "purego"`）与 `linux/amd64`（`-tags "purego,gtk3"`）`CGO_ENABLED=0 go vet ./...` 均通过。

## 未验证事项

- 未在本地实机执行 macOS / Linux 运行时测试，将交由 GitHub Actions `CI`（`verify` / `verify-macos` / `verify-linux`）三端流水线复核。

## 关联文档

- [桌面端任务流程](../../../../README.md)

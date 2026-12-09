# TASK-20261128-005：账号接入悬浮进度浮卡与失败回填展开闭环（替换 SyncProgressModal）

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`ec24bb7`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.7`（`dist/release/v0.0.2-alpha.7/OmniMail-windows-Setup-v0.0.2.alpha.7.exe`，`7.46 MB`，PE `0.0.2.7`，SHA-256：`5ad142eb3d1012d4b81c2ced7cc339bc8ef141ad6026e834fe4e2ce4de99bfa3`）
- **设计稿基准**：`OmniMail-redesign.fig` · `10 · 连接与首次同步`（亮色 `1116847455:739` / 暗色 `1116847455:1041`）

## 1. 背景与目标

1. 在 `ProviderGuideModal` 与 `ManualImapModal` 点击「测试并连接」后立刻收起弹窗（`onboarding` 首屏自动切入 `mail` 工作区），在右下角展示非阻塞悬浮进度卡（`.connect-sync-dock`），后台异步执行 `testConnection` 与 `addAccount`。
2. 握手通过并创建账户后，同一浮卡无缝衔接至首次同步进度（消费 `desktopBridge.syncProgressByAccount`），同步完成后进入就绪态并在 `3.5s` 后自然淡出（支持悬停暂停倒计时与 `×` 提前关闭）。
3. 连接或入库失败时，浮卡转为红色失败态常驻；点击浮卡或「展开修改」重新打开原接入弹窗并完整回填原表单字段、自签名证书指纹（`detectedCert`）与 4 步 `ConnectionTestReport`。
4. 首次同步失败或部分完成时，浮卡转警告态常驻，提供「查看详情」与「重试同步」，不引导重填密码。
5. `OAuthFlowModal` 授权回调成功后直接关闭弹窗并向浮卡注册 `syncing` 任务；彻底移除居中阻塞式 `SyncProgressModal` 与 `OverlayModal` 的 `sync-progress` 分支。
6. 严格遵守内存凭据红线：`secret` / `password` 仅驻留内存，入库成功、手动关闭失败卡、取消恢复弹窗或切换本地空间 / PIN 锁屏时立即清零且绝不触碰 `localStorage` / `sessionStorage`。

## 2. 实际改动摘要

- **后端契约核验（零 Go 协议与 SQLite Schema 改动）**：
  - 核实 `AccountService.TestConnection`、`AccountService.AddAccount`、`AccountService.TriggerSync` 与 `SyncWorker` 的 `omnimail:sync:progress` 事件已完全支撑本任务。
- **全局内存连接与首次同步状态机**：
  - 新增 `desktop/frontend/src/state/accountConnectTasks.ts`（179 行）、`accountConnectTimers.ts`（90 行）、`accountConnectHelpers.ts`（136 行）、`accountConnectRunner.ts`（106 行）、`accountConnectController.ts`（195 行）与 `useAccountConnectStore.ts`（127 行）；
  - 实现归一化邮箱并发防重、310ms 四步模拟握手、自签证书指纹自动写回草稿、首次同步事件消费与空收件箱防僵尸卡兜底、3500ms 悬停可暂停淡出、`sessionEpoch` 跨空间异步隔离及全路径内存凭据即时擦除。
- **三入口收口与阻塞式弹窗清理**：
  - 更新 `types/ui.ts`、`AppContext.tsx`、`useShortcuts.ts`、`OverlayRouter.tsx`、`addAccountCatalog.ts`、`App.tsx`；
  - 改造 `ProviderGuideModal` / `useProviderGuideController` / `ProviderGuideForm`、`ManualImapModal` / `useManualImapController` 与 `OAuthFlowModal`；
  - 删除 `desktop/frontend/src/components/onboarding/SyncProgressModal.tsx`。
- **右下角悬浮进度浮卡与双主题样式**：
  - 新增 `ConnectSyncDock.tsx`（61 行）、`ConnectSyncDockCard.tsx`（158 行）、`ConnectSyncCardBody.tsx`（151 行）；
  - 新增 `connect-sync-dock.css`（183 行）、`connect-sync-dock-cards.css`（193 行）、`connect-sync-dock-actions.css`（124 行）并在 `main.tsx` 中紧邻 `compose.css` 引入，支持 `ComposeDock` 避让（`bottom: 84px`）、最多展开 3 张 + 顶部汇总胶囊、以及 `prefers-reduced-motion` 降级。
- **双语国际化同步**：
  - 新增 `i18n/{zh,en}/connectDock.ts`，清理废弃同步弹窗专属词条，并在 `i18n/normalizers.ts` 补齐后端同步阶段英文映射。
- **自动化测试覆盖**：
  - 新增状态机单测 `useAccountConnectStore.test.ts`、`accountConnectTasks.test.ts`（含 `accountConnectTestFixtures.ts`）与组件单测 `ConnectSyncDock.test.tsx`。

## 3. 验证结果

- `task verify`：Wails v3 绑定生成、`gofmt`、`prettier --check`、`eslint`、`tsc --noEmit`、前端开发构建、Node 153 项单测、Vitest 4 套件 10 项组件单测、`go vet ./...`、`go test ./...` 与 `desktop/bin/omnimail.exe` 构建全部零错误通过。
- 前端生产构建与类型复验：`pnpm typecheck && pnpm test && pnpm lint && pnpm build` 零错误通过。
- 行数红线核验：本次新增与修改的全部手写源码及测试文件均严格 `<= 200` 行（最高 196 行）。
- 未验证事项：真实桌面窗口下人工鼠标悬停视觉观感（已通过 jsdom 组件单测与假定时器状态机单测覆盖交互逻辑）。
- 关联文档：[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。

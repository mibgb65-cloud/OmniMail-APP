# TASK-20261128-007：修复 OAuth 浏览器授权过程中及授权成功瞬间连环拉起浏览器标签页且弹窗不关闭问题

- **状态**：`Completed`
- **日期**：`2026-11-28`
- **实现提交**：`2f8394e`（分支 `feat/sensitive-mail-tiered-guard`）
- **本地打包**：`v0.0.2-alpha.9`（`dist/release/v0.0.2-alpha.9/OmniMail-windows-Setup-v0.0.2.alpha.9.exe`，`7.46 MB`，PE `0.0.2.9`，SHA-256：`0c2256fc804f07fbcf6114fff5c3318727e68e50a42e3dc73fccf2959cec568e`）

## 1. 根因分析

1. `desktop/frontend/src/components/onboarding/OAuthFlowModal.tsx` 中负责调用 `accountApi.startOAuthFlow(provider)` 的主 `useEffect` 依赖了 `trackOAuthInitialSync`、`refreshProfilesAndAccounts`、`setOverlay`、`setScreen`。
2. `desktop/frontend/src/state/useAccountConnectStore.ts` 中 `trackOAuthInitialSync` 等动作方法在依赖 `[controller, desktopBridge.syncProgressByAccount, tasks]` 的 `useMemo` 内每次重新构造；只要后台任意账号推送 `omnimail:sync:progress`（尤其是授权通过后 `StartAccount` 立刻发出的首轮同步进度），就会触发 `trackOAuthInitialSync` 引用重建。
3. 主 `useEffect` 反复触发 cleanup 与重跑：cleanup 将局部 `mounted` 置为 `false`，导致授权成功回调内的 `setOverlay({ type: "none" })` 被跳过（弹窗卡住不关），而重跑的 effect 又反复调用 `startOAuthFlow(provider)` 连环拉起多个浏览器登录页。

## 2. 实际改动摘要

- **收敛 `OAuthFlowModal` 副作用依赖并加固完成态门控（`desktop/frontend/src/components/onboarding/OAuthFlowModal.tsx`，196 行）**：
  - 用 `latestRef` 在独立 effect 中同步最新 `workspace` 与 `trackOAuthInitialSync` 引用，将启动 OAuth 的主 `useEffect` 依赖数组严格收敛为 `[provider, retryTick]`；
  - 引入组件级 `unmountedRef` 与当前服务商完成态保护 `completedRef`：收到 `ok: true` 后立即置位 `completedRef`，杜绝后续重渲染重复调用 `startOAuthFlow` 或误触发 `cancelOAuthFlow`，并确保在 `refreshProfilesAndAccounts()` 异步等待期间重渲染后依然正常执行 `trackOAuthInitialSync`、`setOverlay({ type: "none" })` 与 `setScreen("mail")`。
- **稳定连接状态库方法引用（`desktop/frontend/src/state/useAccountConnectStore.ts`，167 行）**：
  - 使用 `useCallback(..., [controller])`（配合 `syncProgressRef`）稳定 `getTask`、`startCredentialConnect`、`trackOAuthInitialSync`、`expandFailedTask`、`retrySyncIssue`、`pauseAutoDismiss`、`resumeAutoDismiss`、`dismissTask`、`resetAllTasks` 全部动作函数引用，不再随 `syncProgressByAccount` 或 `tasks` 更新而重建。
- **后端同服务商残留监听防御性清理（`desktop/internal/oauth/flow_runner.go` 176 行、`pkce_flow.go` 177 行、`flow_validate.go` 127 行）**：
  - 在 `pendingFlow` 记录 `provider`，`Manager.StartFlow` 启动新环回监听前及入表时主动清理同一 `provider` 遗留的未完成 `pendingFlow`（释放旧端口与 HTTP 服务协程），且不影响其他服务商的并行流程。
- **自动化回归测试**：
  - 前端新增 `desktop/frontend/spec/oauth-flow-modal.spec.tsx`（195 行）：覆盖等待阶段与授权成功刷新期间连续推送 `syncProgressByAccount` 更新、`startOAuthFlow` 严格只调用 1 次、方法引用恒定、弹窗可靠关闭与浮卡同步任务登记。
  - 后端补充 `TestStartFlowReplacesStalePendingFlowForSameProvider`（`desktop/internal/oauth/oauth_test.go`，124 行）：验证重复调用同一 `provider` 时旧监听端口立即释放且不干扰其他 `provider`。

## 3. 验证结果

- `task verify`：Wails v3 绑定、`gofmt`、`prettier --check`、`eslint`、`tsc --noEmit`、开发构建、Node 153 项单测、Vitest 5 套件 11 项组件单测、`go vet ./...`、`go test ./...` 与 `desktop/bin/omnimail.exe` 编译全部通过。
- 前端生产构建：`pnpm --dir desktop/frontend build` 零错误通过；全部手写源码与测试文件均严格 `<= 200` 行。
- 本地安装包：已执行 `task package:windows:alpha VERSION=v0.0.2-alpha.9` 生成内置官方 Google / Outlook OAuth 参数并完成 `CN=OmniMail` 代码签名的安装包。
- 关联文档：[构建与打包指南](../../../../../development/BUILD.md)、[架构概览](../../../../../architecture/OVERVIEW.md)、[当前状态](../../../../../plans/CURRENT.md)。

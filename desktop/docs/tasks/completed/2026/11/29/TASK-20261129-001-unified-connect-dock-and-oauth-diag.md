# TASK-20261129-001：打通 OAuth 2.0 / WorkBuddy / Muse 全链路缩小至 ConnectSyncDock 并重构 OAuth 协议失败诊断闭环

- **状态**：`Completed`
- **日期**：`2026-11-29`
- **实现提交**：`51fd2dc`（`feat(onboarding): 打通OAuth/WorkBuddy/Muse缩小至进度浮卡并重构OAuth协议失败诊断闭环`）
- **设计参考**：`OmniMail-redesign.fig` → `10 · 连接与首次同步`（`1123188272:7` 亮色 / `1123188272:291` 暗色）
- **关联文档**：[系统架构概览](../../../../../architecture/OVERVIEW.md)、[当前计划与状态](../../../../../plans/CURRENT.md)

## 1. 原始需求与根治缺陷

1. **OAuth（Gmail / Outlook）回调验证期锁死屏幕**：收到浏览器回调进入 `exchanging / verifying` 后立即自动关闭大弹窗并缩小至右下角 `ConnectSyncDock`，会话由全局 `oauthConnectBridge.ts` 托管，关窗不再误调 `cancelOAuthFlow`。
2. **WorkBuddy 与 Muse 智能体邮箱接入缩小浮卡**：点击「完成并接入」或「确认绑定并进入 / 验证并连接」立即关闭弹窗，由全局 `agentConnectRunner.ts` 驱动 `testing -> syncing -> done / connect-failed / sync-issue` 非阻塞闭环。
3. **OAuth 协议验证失败状态与按钮精准分流**：当 Token 已获取但四阶段协议探测（IMAP/SMTP）失败（`failurePhase: "probe"`）时，步骤 2 保持绿色「已授权」，渲染 4 步探测报告与对应服务商开启 IMAP / 管理主别名可执行外链按钮，隐藏误导性的「前往设置填写 Client ID」（仅 `failurePhase: "config"` 时展示）。
4. **Outlook OAuth 探测诊断增强与防跨空间写串**：
   - `imap_connect.go` 在 `oauth` 模式下使用 `newXOAuth2ClientTracked` 捕获并脱敏 `XOAUTH2` challenge（含 `Bearer <token>` 掩码）；
   - `conn_test_advice.go` 区分网络超时（返回 `apperr.CodeConnFailed`）与 `authMode == "oauth"` 的 Outlook / Gmail 开启 IMAP 指引，严禁在 OAuth 流程提示用户改用 OAuth；
   - `account_oauth_outlook.go` 补充 `classifyOAuthProbeAction`（识别 `outlook_enable_imap`、`outlook_manage_alias`、`gmail_enable_imap`）并在摘要中保留脱敏 IMAP 响应详情；
   - `account_oauth.go` 记录发起时的 `originProfileID`，回调入库与写 Vault 前复核当前活跃空间，防止跨工作空间写串。

## 2. 实际改动摘要

- **SQLite 约束**：保持 `schema_migrations` 最新版本 `version = 6` 不变，零数据库表结构或迁移改动。
- **Go 后端（`desktop/`）**：
  - `internal/events/events.go`：扩展 `AccountOAuthProgressPayload` 与 `AccountOAuthResultPayload`。
  - `internal/security/redact.go`：补充 `Bearer` 令牌脱敏并避免误吞 `NO LOGIN failed` 服务端状态词。
  - `internal/mailproto/imap_connect.go`、`conn_test_probe.go`、`conn_test_advice.go`：捕获脱敏 `XOAUTH2` challenge，升级 `ClassifyIMAPProbeError` / `imapAuthAdvice`。
  - `services/account_oauth.go`、`account_oauth_outlook.go`、`account_oauth_outlook_test.go`：空间一致性复核、`FailurePhase` / `ActionKind` 推断、探测报告透传与专项单元测试。
- **React 前端（`desktop/frontend/`）**：
  - `services/oauthEvents.ts`、`backendClient.ts`、`types/ui.ts`、`OverlayRouter.tsx`、`addAccountCatalog.ts`：同步 OAuth 事件类型与 `restoreTaskId` 恢复路由。
  - `state/accountConnectTasks.ts`、`accountConnectController.ts`、`accountConnectStarters.ts`、`accountConnectHelpers.ts`、`accountConnectSync.ts`、`oauthSessionTypes.ts`、`oauthConnectTaskTransitions.ts`、`oauthConnectBridge.ts`、`agentConnectRunner.ts`、`useAccountConnectStore.ts`、`useWorkBuddyStore.ts`（含拆分模块）、`useMuseMailStore.ts`、`AppContext.tsx`：全局纳管 5 类连接源与无明文密码恢复快照。
  - `components/onboarding/`（`OAuthFlowModal.tsx`、`useOAuthFlowSession.ts`、`OAuthStatusColumn.tsx`、`OAuthStepRows.tsx`、`oauthStatusDerived.ts`、`WorkBuddyConnectModal.tsx`、`MuseConnectModal.tsx`、`useMuseLoginAutoFlow.ts`、`ConnectSyncDockCard.tsx`、`ConnectSyncCardBody.tsx`、`connectSyncCardMeta.ts`）、`styles/connect-sync-dock*.css`、`i18n/{zh,en}/{connectDock,providerConnect}.ts`：对齐设计稿亮/暗双色视觉、进度徽章、协议外链动作、`prefers-reduced-motion` 与双语词条；所有手写源码文件均严格 `<= 200` 行。

## 3. 验证记录

- `task format`：通过（`gofmt` + `prettier` 全绿）。
- 行数、控件与存储审计：全部修改与新增 `.go` / `.ts` / `.tsx` / `.css` 手写文件均 `<= 200` 行；零原生 `<select>` / `<option>` / `checkbox` / `radio`；`desktop/internal/storage` 零变更。
- 前端门禁：`npm run typecheck` 通过；`node --experimental-strip-types --test` **154/154 通过**；`vitest run` **5 文件 14/14 用例通过**（含 `spec/oauth-flow-modal.spec.tsx`、`ConnectSyncDock.test.tsx`）；`npm run build` 生产构建通过。
- 后端与全量门禁：`go vet ./...`、`go test ./...`（23 个 Go 包全绿）、`task verify` **退出码 0 全部通过**。
- 本地 Alpha 安装包构建：已基于提交 `51fd2dc` 完成 `dist/release/v0.0.2-alpha.12/OmniMail-windows-Setup-v0.0.2.alpha.12.exe`（`PE=0.0.2.12`，`7.49 MB`，含 `CN=OmniMail` Authenticode 签名与 `SHA256SUMS.txt`：`368148eb341efaf7ab14172c82e72d2684cf8285a6987540d91766a5bc4e87ba`）。
- 未覆盖项：真实公网浏览器回调（Google / Microsoft / WorkBuddy / Muse 线上账号）手工端到端 GUI 冒烟需在桌面交互环境下结合真实账号复核。

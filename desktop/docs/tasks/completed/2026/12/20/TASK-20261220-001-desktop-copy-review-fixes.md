# 桌面端中文文案独立复审整改（第二轮）

- **状态**：Completed
- **日期**：2026-12-20
- **端**：desktop（桌面端）
- **关联复审报告**：`desktop_copy_independent_review.md`（会话产物）

## 原始需求

根据 3 个全新独立评审子任务对桌面端（前端、Go 后端与安装器、13 份产品与发版文档）进行的第二轮复审结果，执行 P0 / P1 及高价值 P2 问题整改，消除改稿回归、事实与设置路径错误、未收口的原始报错与枚举透传以及跨层体例割裂。

## 实际改动

### 1. 前端 `i18n/` 与 `data/`（28 个修改文件 + 1 个核对保留 + 1 个收尾修正）
- **`i18n/zh`**：
  - 修复 `settingsAdvanced.ts:25` `aiMemoryHint` 优先级反转，`:158` 改为 `稳定版`。
  - 修复 `settingsGeneral.ts:94` 为 `重命名邮箱`、`:96` 为 `编辑服务器设置`。
  - `workBuddy.ts` 统一 `授权已验证`、`1 封邮件`、`暂无已发送邮件`、`标为已读`、`邮箱账户`。
  - `translationAndAi.ts:147` 对齐硬拦截口径；`otp.ts:15` 改为 `Clairic · 官方服务不留存`；`commonAndShell.ts:30` 改为 `{year}年{month}月`；统一 `设置`、`GitHub 发布页`、`撤销`、`隐藏敏感信息`、`写信窗口`、`已通过`、`全天（按当地日期）`、`资金风险`、`代理地址或主机名`、`通过微软服务发件`、`HTML 表格 / 内联样式`；移除 `jmap.ts:43-45` 单句错误末尾句号。
  - `sensitiveGuard.ts:28` 为双句提示，为与英文 `:39` 保持句末标点对称而保留句号。
- **`i18n/providerCatalogEnPrimary.ts`**：`:41-45` 将 Gmail 步骤同步为浏览器 OAuth 三步流程。
- **`data/`**：
  - `legalDocsZh.ts` 统一 `“”`、`你`、`工作空间`、`登录信息`、`API 密钥`、`隐藏敏感信息`、`使用数据追踪`、`工作空间 PIN 锁`、`数据保存在本机`、`OmniMail 账号` 等用语，补齐 Linux 安装包形态并准确说明 AI 可发送字段；保留 `正式版 · V1.1`、`Windows DPAPI`、`macOS Keychain`、`Secret Service` 与 Google Limited Use 声明。
  - `providersAgent.ts`、`providersEnterprise.ts`、`providersJmap.ts`、`providersPrimary.ts`（含 `@yeah.net` 与 `Microsoft Entra`）、`providersSecondary.ts`、`settingsDefaults.ts` 统一引号、协议空格与标准术语。
  - `rulesAndDiagnostics.ts`（收尾修正）：将 6 处示例规则文案中的 `「」` 统一为 `“”`。
  - `data/mails/queueAndSecurity.ts:112` 为模拟钓鱼邮件正文示例，刻意保留 `您`。

### 2. 前端非 `i18n` 组件、服务与状态（8 个文件 + 1 个拆分辅助模块）
- `WorkBuddyConnectForm.tsx` 将状态枚举本地化；为满足 Prettier 后不超过 200 行的规范，将 `STATUS_LABELS` 与映射函数拆至同目录 `workBuddyMailboxStatus.ts`（`WorkBuddyConnectForm.tsx` 195 行，`workBuddyMailboxStatus.ts` 21 行）。
- `connectSyncCardMeta.ts` 按当前语言区分进度短标签，并修正 `muse` 失败提示为临时会话未保存。
- `sensitiveGuardState.ts` 主文案改为 `邮件正文可能包含验证码`（与 Go `privacy_guard.go:155` 字节级一致），新增 `LEGACY_REASON_ZH_MAP` 兼容旧版原因字符串并统一英文查表。
- `museMailApi.ts`、`workBuddyMailApi.ts`、`accountApi.ts`、`agentMockData.ts`、`mcpMockState.ts` 完成双语提示、内部参数去技术化与文案统一。

### 3. Go 后端（70 个并行修改文件 + 4 个收尾统一文件）
- **Part A（`internal/ai`、`internal/updater`、`services`、根目录 `*.go`、`internal/documentread`、`internal/rules`、`internal/security`、`internal/profilemgr`）**：
  - 修复 `translation_run.go` / `translation_worker.go` 双重包裹回归（消除 `。。` 与重复引导句），统一 `translation_parse.go`、`translation_errors.go`、`translation_engine.go`、`gateway.go` 错误收口；收尾同步 `translation_byok.go:48` 使用 `translationServiceFailure`。
  - `privacy_guard.go` 映射 `aiProviderDisplayName`、改全角冒号并统一 `:155` 为 `邮件正文可能包含验证码`；`privacy_redaction.go:26` 对齐私钥拦截文案；收尾同步 `mail_metadata.go:155` 为全角冒号，`providers.go:80` 与 `translation_engine.go:99` 将 `ms` 统一为 `毫秒`。
  - `updater/`、`updater_service.go`、`services/`、`documentread/` 改为经 `apperr.MessageOf` 收口，不再向 UI 透传原始 `err.Error()`；统一 `account_oauth_outlook.go:159` 为 `微软个人账号` 与 `主要别名`（与 `accounts/oauth_upsert.go:70` 一致）；修复 `calendar_rsvp.go:81` 中英文名拼接空格、`rules/types.go:84-103` `has_attachment` 与动作摘要、`notify_windows.go`、`notify_darwin.go`、`notify_platform.go`、`otp_service.go`、`profilemgr/`、`security/`。
- **Part B（`internal/syncer`、`internal/diagnostics`、`internal/mailproto`、`internal/outbox`、`internal/mailimport`、`internal/jmap`、`internal/musemail`、`internal/workbuddymail`、`internal/mcpserver`、`internal/accounts`、`internal/oauth`、`internal/sysproxy`）**：
  - 导出 `syncer.FriendlySyncReason` 并统一收口 `worker_connect.go`、`worker_reconnect.go`、`worker_jmap*.go`、`full_sync_*.go`、`imap_flush_result.go`，保留 `syncProblem.ts` 匹配的中文关键词。
  - 收口 `diagnostics`、`mailproto`（含 `imap_probe_detail.go` 全中文诊断与脱敏）、`outbox`、`mailimport`、`jmap`、`musemail`、`workbuddymail`（新增 `safeChineseServerMessage`）、`mcpserver`、`accounts`、`oauth`、`sysproxy` 术语与报错透传。

### 4. 安装器与元数据（4 个文件）
- `desktop/build/windows/installer/omnimail-lang.nsh` 与 `omnimail.nsi` 统一 `“”`、`你`、`工作空间`，新增 `APP_DISPLAY_TITLE_ZH` 输出全角 `（Beta 测试版）` / `（Alpha 开发版）`。
- `desktop/build/windows/info.json` 的 `0804.Comments` 对齐为 `本地优先的多源统一桌面邮件工作台`。
- `desktop/build/windows/installer/omnimail-assoc.nsh` 保留英文注册表 ProgID 值；第 95 行仅注释含 `「」`，未改动。

### 5. 产品与发版文档（13 个 Markdown 文件）
- 修复事实与路径错误：`PRD.md`（13 项细粒度权限、匹配数量与最多 5 封样例及近 7 天统计、`设置 → 通用 → 收件箱与阅读`、6 家企业邮箱预设、`离线保留邮件`、按 6 个功能域重构去重）、`INBOX_FOLDERS.md`（非法字符 `/`、`\`、`*`、`%`）、`calendar.md`（阅读器主题下方 AI 工具条内、快捷键标注）、`OUTLOOK_PST.md`、`mail-otp.md`。
- 统一 `desktop/docs/releases/README.md`、`v0.0.1.md`、`v0.0.2-beta.1.md`–`v0.0.2-beta.5.md` 与 `v0.0.2.md` 的升级通道名（`设置 → 关于 OmniMail`、`包含 Beta 测试版`）、模板结构、性能数据小数位与平实表述。
- 核对 13 个文件共 31 处相对链接与锚点，断链 0、断锚点 0。

### 6. 同步测试断言（15 个测试文件）
- **Go（8 个）**：`desktop/notify_windows_test.go`、`desktop/notify_queue_test.go`、`desktop/internal/ai/mail_metadata_test.go`、`desktop/internal/syncer/worker_connect_retry_test.go`、`desktop/internal/diagnostics/diagnostics_test.go`、`desktop/internal/mailproto/imap_command_failure_test.go`、`desktop/internal/mailproto/imap_probe_detail_test.go`（保留明文/编码令牌不泄漏校验，并将长度截断校验迁移到 `limitProbeDetail`）、`desktop/internal/workbuddymail/workbuddy_regression_test.go`。
- **前端（7 个）**：`tests/sensitive-guard.test.mjs`、`tests/workbuddy-mail.test.mjs`、`src/components/onboarding/ConnectSyncDock.test.tsx`、`spec/mcp-settings.spec.tsx`、`spec/sidebar-dual-tab-workbuddy.spec.tsx`、`src/components/mail/chat/ChatPhase2Polish.test.tsx`、`src/components/settings/mcp/McpKeyModal.test.tsx`。

## 跨端核对与静态检查

- `privacy_guard.go` 与 `sensitiveGuardState.ts` 全部 9 项敏感原因字节级一致。
- `account_oauth_outlook.go:159` 与 `accounts/oauth_upsert.go:70` 均使用 `微软个人账号` 与 `主要别名`。
- `i18n/zh`、`docs/product`、`docs/releases` 均已清零 `「`、`」`、`您`、`本地空间`；`i18n/en` 唯一中文字符为 `onboarding.ts:48` 的语言自名 `简体中文`；`i18n/zh` 与 `i18n/en` 仅存在 14 处英文 ICU plural 语法差异，无占位符缺失。
- `desktop/` 下已修改手写源码文件全部 `<= 200` 行（含 Prettier 后 `WorkBuddyConnectForm.tsx` 195 行）。

## 验证结果

- **Go**（在 `desktop/` 执行）：
  - `gofmt -l .`：0 个未格式化文件
  - `go vet ./...`：exit 0
  - `go test ./...`：全部内部与 `services` 包通过；根包 `omnimail` 修正 `notify_queue_test.go:66,83` 后 `go test .` 通过（`ok omnimail 3.592s`）
  - `go build -gcflags=all=-l -o bin/omnimail.exe .`：exit 0（仅生成开发程序，未启动应用、未打包、未提交 Git）
- **前端**（在 `desktop/frontend/` 设置 `$env:pnpm_config_pm_on_fail="ignore"` 执行）：
  - `prettier --check .`：初检 4 个文件需格式化，已执行 `prettier --write` 并复检通过；拆分 `workBuddyMailboxStatus.ts` 后再次复检两文件通过（exit 0）
  - `eslint .`：exit 0（拆分后复检两文件 exit 0）
  - `pnpm build:dev`（`tsc --noEmit` + `vite build --minify false --mode development`）：exit 0（拆分后复建通过，1799 modules）
  - `node --experimental-strip-types --test`：初跑 189/190，更新 `tests/workbuddy-mail.test.mjs:46` 后复跑 3/3（合计 190/190 通过）
  - `vitest run --config vitest.config.ts`：初跑 92/96 文件（217/222），更新 4 个文件后复跑 4/4（9/9）；拆分后复跑 `spec/workbuddy-enterprise-auth.spec.tsx` 与 `src/components/onboarding` 4/4（8/8）（合计 96/96 文件、222/222 通过）

## 未验证与保留说明

- **未执行 `task setup` / `task verify`**：本机 Corepack 配置要求 `pnpm 12.6.0`，当前环境为 `pnpm 11.25.0`，故通过等效的 Go 与前端命令（`$env:pnpm_config_pm_on_fail="ignore"`）完成验证；未重新生成 Wails TS bindings（本次无 RPC 签名变化）。
- **语义偏差备注**：`workBuddyMailApi.ts` 在 `en-US` 下抛出 `[ERR_WB_GATEWAY_FAILED]` 时，`errorParser.ts:106` 会以通用英文文案覆盖 `detail`，本次未扩大改动范围。
- **未改动项**：5 项非文案历史问题（`providers.go:120` 预设 ID、不可达的双扩展名分支、未使用常量/数据、stderr 截断与旧键名 `aiShareSenderAndAttachments`）、模拟钓鱼样本 `queueAndSecurity.ts:112` 与注释行 `omnimail-assoc.nsh:95`。
- 未启动桌面应用、未生成发布安装包、未创建 Git 提交。

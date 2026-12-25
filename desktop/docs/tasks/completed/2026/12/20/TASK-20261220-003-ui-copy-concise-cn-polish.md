# 桌面端已改代码界面文案精简、设置项说明优化与国内大众叫法统一

- **状态**：Completed
- **日期**：2026-12-20
- **端**：desktop（桌面端）

## 原始需求

1. 对所有修改过的桌面端代码中的界面文案做一轮精简、移除冗余/技术化表述，并优化为更贴近中国境内大众日常使用习惯的通用叫法。
2. 重点排查所有设置项的标题与描述文案：清理莫名其妙的长句和无必要文字，移除纯重复或无意义的提示块，确保每条说明都恰当、简明地介绍功能本身。

## 改动摘要

### 1. 直接移除设置页无必要/重复提示块（5 处组件改动）
- `desktop/frontend/src/components/settings/AccountIdentityFields.tsx`：移除保存栏左侧多余提示 `也可右键点击侧边栏中的邮箱，选择“重命名邮箱”`，与写信/自动回复保存栏样式对齐。
- `desktop/frontend/src/components/settings/ComposeTab.tsx`：移除与标题“新建邮件默认发件账户”完全同义重复的描述 `新建邮件时默认使用此邮箱`。
- `desktop/frontend/src/components/settings/ai/AiSharingSettings.tsx`：移除多余的 `更改会自动保存在当前工作空间` 提示条（同时清理未使用的 `Icon` 导入）。
- `desktop/frontend/src/components/settings/StorageTab.tsx`：移除“已用空间”下方与当前项无关的 `磁盘空间充足时，本地邮件可超过 50 GB` 描述。
- `desktop/frontend/src/components/settings/mcp/McpStatusCard.tsx`：移除启用开关下方重复堆叠的 `access.serviceScope` 说明行，合并要点至主开关说明中。

### 2. 设置项描述重写为准确、简短的功能介绍与国内大众叫法（37 个 `i18n/zh/` 文件）
- **通用与外观**（`settingsGeneral.ts`）：优化深色模式邮件背景说明，直接说明两种显示模式的区别。
- **邮箱账户与 OAuth**（`settingsGeneral.ts`、`mailImport.ts`、`networkProxy.ts`）：精简显示名/发件人姓名/默认回复地址、自定义 OAuth 客户端 ID、本地归档与移除账户说明，去除 `Microsoft Entra`、`或环境变量` 等内部术语。
- **写信与签名**（`settingsGeneral.ts`、`signatureSettings.ts`）：精简锁定原收件账户、撤销发送时长说明；将签名安全提示中的 `富文本排版与常见 HTML 表格 / 内联样式` 改为 `支持图文排版与表格，保存时自动过滤不安全代码`。
- **同步、历史邮件与代理**（`settingsGeneral.ts`、`fullSync.ts`、`networkProxy.ts`、`syncStatus.ts`）：补齐轮询间隔与离线保留的功能说明，精简历史同步及代理直连/异常暂停提示。
- **收件规则、智能归类、自动回复与自动化**（`settingsGeneral.ts`、`mailWorkflow.ts`、`automation.ts`、`workflow.ts`、`workflowActions.ts`）：清理技术化表达（`首次扫描建立基线`、`发送本机通知` → `发送桌面通知`），明确各项触发与优先级功能。
- **AI 助手、翻译、验证码与隐私**（`settingsAdvanced.ts`、`translationAndAi.ts`、`otp.ts`、`externalLink.ts`、`chatMemory.ts`、`omni.ts`、`agentCopilot.ts`）：
  - 重写 AI 启用、自动摘要、个性化记忆、问答记忆、确认弹窗、共享范围与本地资料库说明；移除 `系统环境变量（PATH）`、`HTML`、`Worker`、`Punycode`、`追踪像素` 等技术词。
  - 修正“默认拦截邮件外部图片”说明（从“关闭后如何”改为直接介绍开启后的隐私保护作用）；将“同时翻译主题”说明从“也可以在单封邮件里更改”改为“翻译正文时一并翻译邮件主题”。
  - 统一 `侧栏` → `侧边栏`、`拟回复` → `起草回复`、`发送回执` → `回复邀请`、`本机*` 复合词 → `本地*`。
- **MCP 与 API、存储与关于更新**（`access.ts`、`mcp.ts`、`agentTools.ts`、`codexUi.ts`、`updater.ts`、`updaterLinux.ts`）：
  - 统一 `业务资料` → `邮箱数据`、`工作台业务偏好` / `非安全类业务设置` → `常用设置`、`原信` → `原邮件`；移除 `dryRun`、`传 0` 等参数词。
  - 将自动更新说明中的实现细节 `启动 10 秒后检查一次，此后每 12 小时检查一次` 改为 `应用启动后及日常运行时自动检查新版本`。
- **其他已改 UI 文件**：`calendar.ts`、`commonAndShell.ts`、`contacts.ts`、`documentPreview.ts`、`enterprise.ts`、`folders.ts`、`mailAndSecurity.ts`、`museMail.ts`、`onboarding.ts`（`直接进入工作台` → `开始使用`）、`overlaysPrimary.ts`、`overlaysSecondary.ts`、`providerConnect.ts`、`toastsAndErrors.ts`（`TLS 证书` → `安全证书`）、`workBuddy.ts`。

### 3. Go 后端与 Windows 安装包文案同步
- `desktop/internal/mcpserver/tools_business.go`、`tools_settings_prefs.go`、`business_mail_catalog.go`：同步 MCP 摘要与提示词中的 `邮箱数据`、`常用设置`、`起草回复`。
- `desktop/build/windows/info.json`、`desktop/build/windows/installer/omnimail-lang.nsh`：`多源统一桌面邮件工作台` → `多账户桌面邮件客户端`，`加密凭据` → `登录信息`，精简安装与卸载引导文案。

### 4. 单测断言同步（12 个前端测试文件）
- 同步更新 `spec/account-proxy.spec.tsx`、`spec/ai-memory.spec.tsx`、`spec/ai-settings.spec.tsx`、`spec/automation-assistant.spec.tsx`、`spec/contact-backup.spec.tsx`、`spec/full-history-sync.spec.tsx`、`spec/mcp-access.spec.tsx`、`spec/mcp-quick-connect.spec.tsx`、`spec/mcp-settings.spec.tsx`、`spec/recipient-local.spec.tsx`、`src/components/settings/ai/OtpExtractCard.test.tsx`、`src/components/settings/mcp/McpKeyModal.test.tsx` 中的中文文案断言，未削弱任何行为或安全校验。

## 验证结果

- **手写源码 200 行规范**：检查全部 64 个涉及改动的手写源码文件，均 `<= 200` 行（0 项超限）。
- **前端校验**（`desktop/frontend/`，因本机 Corepack 预期 `pnpm 12.6.0` 与当前 `11.25.0` 不一致，使用 `$env:pnpm_config_pm_on_fail="ignore"` 执行）：
  - `pnpm format:check`：通过
  - `pnpm lint`：通过
  - `pnpm build:dev`（`tsc --noEmit` + `vite build --minify false --mode development`）：通过
  - `pnpm test`：`node --experimental-strip-types --test` 190/190 通过；`vitest run` 104/104 文件、249/249 用例全部通过
- **Go 校验**（`desktop/`）：
  - `gofmt -l`（针对本次修改的 3 个 Go 文件）：无格式差异
  - `go vet ./...`：通过
  - `go test ./internal/mcpserver/... ./internal/agentharness/... ./internal/mcpbridge/... .`：全部通过
  - `go build -gcflags=all=-l -o bin/omnimail.exe .`：通过
- **边界说明**：未运行 `task setup` / `task verify`（本地 pnpm 版本限制），未重新生成 Wails bindings，未触碰仓库内预存的未提交草稿文件，未启动应用、未打包安装包、未创建 Git 提交。

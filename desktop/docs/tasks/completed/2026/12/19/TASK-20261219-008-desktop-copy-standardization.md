# 桌面端中文文案标准化与通用化整改

- **状态**：Completed
- **日期**：2026-12-19
- **端**：desktop（桌面端）
- **关联审查报告**：`desktop_copy_audit_report.md`（会话产物）
- **提交状态**：未创建 Git 提交（按协作规则，未明确要求不提交）

## 原始需求

审查整个平台（后明确收窄为**仅桌面端 `desktop/`**）的文字用语，使其符合中国境内标准描述用语，避免口语化和专有化，表达通用、自然、易读（遵循 `/oil-tone` 规范），并执行全量整改。

## 范围

1. **优先硬伤**：语病（`calendar_rsvp.go`）、双重否定语义写反（`updater/security.go`）、漏标过滤后缀（`desktop_filepick.go`）、错误菜单路径（`privacy_redaction.go`）、语义歧义/写反（`key_policy.go`、`business_operations_catalog.go`、`deliver_helpers.go`、`tool_schemas_workspace_reads.go`、`providersPrimary.ts` Gmail 步骤、`settingsAdvanced.ts`）、量词与漏字错误、命令末尾中文句号、破坏双语切换的硬编码（`meetingPlatformDetect.ts`、`accountApi.ts`、`chatComposerHelpers.ts`、`ComposeAttachmentsBar.tsx`）、跨文档命令冲突与过期说明。
2. **桌面端中文语言包（`desktop/frontend/src/i18n/zh/` 全部 48 文件）**：按统一规范表收敛引号（`“”`）、全角括号 `（）` 与冒号 `：`、错误句末句号、核心术语（`工作空间`、`账号 / 账户`、`邮箱地址`、`文件夹`、`侧边栏`、`隐藏敏感信息 / 隐藏验证码`、`屏蔽发件人 / 加入黑名单`、`应用专用密码`、`发件箱 / 定时发送`、`原邮件`、`内嵌图片`、`智能体`、`Muse Mail`、`客户端 ID`、`写信窗口`、`毫秒 / 秒`、`你`、`加载` 等），并消除口语词、硬压简称与底层术语外泄。
3. **安装器与系统入口（`desktop/build/`）**：重写 `omnimail-lang.nsh` 中的底层实现词、夸大表述与双语不对等说明，统一 `omnimail-assoc.nsh`、`info.json` 与 Linux `.desktop.tmpl` 描述词序。
4. **前端非语言包文件**：改写 `legalDocsZh.ts` 与 `providers*.ts` 中的绝对化承诺与工程术语，处理 `sensitiveGuardState.ts`、`museMailApi.ts`、`workBuddyMailApi.ts`、`settingsDefaults.ts`、`accountDisplay.ts`、`agentMailFormat.ts`、`InviteScheduleInfo.tsx`、`duplicateSelection.ts`、`settingsNav.ts` 及浏览器 Mock 中可安全调整的用语。
5. **Go 后端用户可见文案**：清除面向用户接口中直接拼接的原始 `err.Error()` / `raw` / 协议代号（`agentharness`、`updater`、`mailimport`、`outbox`、`oauth`、`musemail`、`syncer`、`workbuddymail`、`jmap`、`mcpserver`、`providers*.go`、`privacy_guard.go`、`notify_*` 等），修复不自然、拗口与不一致表述。
6. **产品文档与发布说明（`desktop/docs/product/` 与 `desktop/docs/releases/`）**：消除工程黑话、宣传绝对词、超长要点与跨文档命名冲突。
7. **非文案问题暂不动**：`settingsAdvanced.ts:51` 键名映射核查、`providers.go:120` `"nevermail"` ID、`phishing.go:104-108` 不可达分支、`DIAGNOSTIC_STEPS` 死代码与 `login_helpers.go:186` stderr 截断仅记录备注，不越界改动业务逻辑。

## 实现原则

- 严格保留当前工作区已有的 207 个未提交改动，不回退、不覆盖无关逻辑。
- 所有手写源码文件保持 `<= 200` 行；避免修改内部正则、DB 迁移匹配键、错误码常量及 LLM 系统提示词。
- 若某测试断言了被规范化的旧中文文案，同步更新对应测试断言（并核对 `utils/syncProblem.ts`、`services/errorParser.ts` 正则兼容性）。
- 未明确要求时不启动应用、不打安装包、不创建 Git 提交。

## 预期验证

- 运行 `task verify`（含 `bindings`、`format:check`、`frontend:lint`、`frontend:build`、`frontend:test`、`go:vet`、`go:test`、`go:build`）。
- 核对修改后的 `i18n/zh` 引号/括号/术语扫描脚本结果与文档相对链接。

## 实际改动

- **桌面端中文语言包（`desktop/frontend/src/i18n/zh/` 48 文件）**：全部逐项整改；`直角引号 「」` 40 → 0（23 文件统一 `“”`、0 混用），中文值内半角 `(` 26 → 0，`工作区 / 本地空间 / 邮件地址 / 侧栏 / 左侧栏 / 打码 / 拉黑 / 应用密码 / 受控直发 / 发件队列 / 待发送队列 / 定时发送队列 / 定时队列 / Client ID / MuseMail / 原信 / 内联图 / 载入 / 本轮 / 单轮 / 回合 / 您 / ms` 全部清零；`errors` / `mcpErrors` / `museErrors` / `workbuddyErrors` 句末句号统一；`updaterLinux.ts` 移除命令末尾中文句号。
- **安装器与系统元数据（`desktop/build/` 4 文件）**：重写 `omnimail-lang.nsh` 并对齐中英文；统一 `omnimail-assoc.nsh`、`info.json` 与 Linux `.desktop.tmpl` 描述词序。
- **前端非语言包文件（26 文件）**：改写 `legalDocsZh.ts` 与 5 个 `providers*.ts`（修复 Gmail `steps` 残留密码流程）、`settingsDefaults.ts`、`accountDisplay.ts`、`agentMailFormat.ts`、`InviteScheduleInfo.tsx`、`meetingPlatformDetect.ts`、`formatters.ts`（补齐 `本地归档`）、`accountApi.ts`、`museMailApi.ts`、`workBuddyMailApi.ts`、`chatComposerHelpers.ts`、`sensitiveGuardState.ts`（与 Go 8 条拦截原因字节级对齐）、`ComposeAttachmentsBar.tsx`、`settingsNav.ts` 及浏览器预览 Mock。
- **Go 后端用户可见文案（两大批，覆盖全部问题子包）**：修复 `calendar_rsvp.go`（「已接受了 / 已婉拒了」）、`updater/security.go`（双重否定写反）、`desktop_filepick.go`（补 `*.bmp`）、`privacy_redaction.go`（`AI 配置` → `AI 助手`）、`key_policy.go`、`business_operations_catalog.go`、`deliver_helpers.go`、`tool_schemas_workspace_reads.go`、`tools_automation.go`、`rules/types.go`、`musemail/errors.go`、`agentharness/*` 驱动摘要、`updater/*`、`mailimport/*`、`outbox/*`、`oauth/*`、`syncer/*`、`workbuddymail/*`、`jmap/*`、`mcpserver/*`、`notify_*` 等处的语病、原始错误拼接与协议代号透传。
- **产品文档与发布说明（13 份 Markdown）**：统一 `/reply-with-library`（「只读资料库」，保留 `/reply-with-kb` 兼容说明），修正 `v0.0.2.md` 设置路径与「零留存」过宽表述、`releases/README.md` 三平台构建说明、`v0.0.1.md` WebView2 措辞，清理 `releases/v*.md` 工程黑话与绝对化词并核验全部相对链接与锚点。
- **测试断言同步**：更新 6 个 Go 测试文件（`notify_windows_test.go`、`chatview/chatview_test.go`、`jmap/probe_test.go`、`musemail/login_and_diag_test.go`、`syncer/worker_mailbox_resilience_test.go`、`oauth/token_mgr_test.go`）及 44 个前端测试文件（10 个 `node --test` + 34 个 `vitest` 文件），未减弱断言逻辑。

## 验证结果

- `gofmt -l .`：通过（0 未格式化）。
- `go vet ./...`：通过（0 问题）。
- `go test ./...`：全部 Go 测试包通过（其中 `musemail` 与 `oauth` 在更新断言后复跑通过）。
- `go build -gcflags=all=-l -o bin/omnimail.exe .`：通过（`exit=0`）。
- `prettier --check .`（格式化 13 个文件后）：通过。
- `eslint .`：通过（0 错误）。
- `pnpm build:dev`（`tsc --noEmit` + `vite build`）：通过。
- `node --experimental-strip-types --test`：190 / 190 通过。
- `vitest run`：96 / 96 文件、222 / 222 测试通过（`NetworkProxyCard.test.tsx` 在更新 `"18 毫秒"` 后复跑通过）。

## 未验证与后续备注

- `task verify` 入口因本机 Corepack `pnpm` 版本不匹配（项目配置 `12.6.0`、本机 `11.25.0`）在 `task setup` 中断，故改为逐项执行其下游校验；未重新生成 Wails TS 绑定（本次未改动任何 RPC 签名）。
- 未启动应用、未构建安装包、未创建 Git 提交。
- 为兼容 `legalDocs.test.ts:16-18` 断言，`legalDocsZh.ts:56` 暂保留 `Windows DPAPI`、`macOS Keychain`、`Secret Service`；`providers.go:120` `"nevermail"` ID、`phishing.go:104-108` 不可达分支、`settingsAdvanced.ts:51` 旧键名、`DIAGNOSTIC_STEPS` 死代码及 `login_helpers.go:186` stderr 截断本次按约定暂未改动。
- 后续可选小项：`en/providerCatalogEnPrimary.ts` 同步 Gmail OAuth 步骤与 `@yeah.net`、`components/onboarding/connectSyncCardMeta.ts:85` 硬编码 `["DNS", "TLS", "IMAP", "SMTP"]`、`WorkBuddyConnectForm.tsx:122` 原始 `mailboxStatus` 枚举中文化、`en/settingsAdvanced.ts:26-27` / `en/workBuddy.ts:90` 英文对照细节。

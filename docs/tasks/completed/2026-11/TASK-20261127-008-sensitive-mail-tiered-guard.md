# TASK-20261127-008 敏感邮件精准分级守卫与单封手动脱敏放行

- **状态**：Completed
- **日期**：2026-11-27
- **实现提交**：`a19a1a1`（分支 `feat/sensitive-mail-tiered-guard`，基于 `dev` 切出）

## 1. 原始需求
1. 解决技术周报/长文（如带 `List-Unsubscribe` 头、或正文仅概念性提及 `"verification codes"` / `"OTP"` 的 `AgentNews #39`）被误判为敏感邮件导致 AI 摘要与整封翻译同时锁死的问题；
2. 引入三级敏感邮件分类（`none` / `soft` / `hard`）与结构化错误码 `ERR_AI_SENSITIVE_SOFT_BLOCKED`，区分可单封手动放行的软拦截与不可放行的硬拦截；
3. 支持会话级单封手动脱敏放行（`AllowSensitiveOverride`）与一键撤销，Omni AI 侧栏与翻译横幅共享同一放行态即时联动，且放行时无视本机 Ollama 豁免强制将验证码替换为 `[REDACTED_CODE]`；
4. 对齐 `OmniMail-redesign.fig`（`14 · AI 授权与运行状态` 亮色 `726136698:7` / 暗色 `726136698:133`）重构侧栏软/硬拦截卡片、已脱敏放行微状态条、翻译横幅「仍要翻译」与双语文案。

## 2. 实际改动
- **Go 后端（`desktop/internal/apperr/`、`desktop/internal/ai/`）**：
  - `errors.go` 新增 `CodeAiSensitiveSoftBlocked = "ERR_AI_SENSITIVE_SOFT_BLOCKED"`；
  - `privacy_guard.go`、`sensitive_classifier.go`、`privacy_redaction.go` 实现 `SensitiveTier`、`SensitiveClassification`、`ClassifySensitiveMail`、`RedactOTPValues`、`PrepareMailContextWithOverride` 与兼容包装 `IsSensitiveMail`；
  - `types.go`、`gateway.go`、`mail_analysis.go`、`mail_translation.go` 在 `MailSummaryOptions`、`MailDraftOptions`、`AskMailRequest`、`TranslateMailRequest` 中新增 `AllowSensitiveOverride bool`，查询 `raw_headers` 列，自动摘要严禁绕过软拦截，放行翻译时保留原文片段 key 并在送入引擎前对副本执行 `redactOTPInSegments` + `RedactOutgoingPrompt`；
  - 重新生成 Wails TypeScript 绑定（`desktop/frontend/bindings/omnimail/internal/ai/models.ts`）。
- **前端状态、UI 与双语样式（`desktop/frontend/src/`）**：
  - `services/errorParser.ts` 注册 `ERR_AI_SENSITIVE_SOFT_BLOCKED` 并在中英文下均精准保留/本地化后端命中原因；
  - 新增 `state/sensitiveGuardState.ts`、`state/useSensitiveGuard.ts`、`state/aiActionRunner.ts` 并更新 `useAiStore.ts`、`useAiMailRequest.ts`、`useAppActions.ts`、`AiConsentModal.tsx`、`useAiMailOnOpen.ts`，维护内存会话态 `sensitiveBlocks` / `overriddenSensitiveIds`；
  - 更新 `translationStreamState.ts`、`translationSensitiveSync.ts`、`useTranslationRequests.ts`、`TranslationContext.tsx`、`TranslationBannerView.tsx`、`TranslationBanner.tsx`，实现翻译横幅软拦截「仍要翻译」、硬拦截锁定与已放行「撤销放行」双向即时联动；
  - 新增 `AiSensitiveGuardCard.tsx`、`AiPaneHeader.tsx`，更新 `AiPane.tsx`、`AiPrivacyBadge.tsx`；
  - 新增 `i18n/zh/sensitiveGuard.ts`、`i18n/en/sensitiveGuard.ts`（并合入 `zhCN.ts` / `enUS.ts`）以及 `styles/ai-sensitive-guard-tokens.css`、`styles/ai-sensitive-guard.css`、`styles/mail-translation-guard.css`（并在 `main.tsx` 引入）。
- **文档同步**：更新 `docs/architecture/OVERVIEW.md` 中保真翻译与 Omni AI 摘要的敏感邮件分级守卫说明。

## 3. 验证结果
- **Go 单元测试**：新增 `sensitive_classifier_test.go`、`sensitive_override_test.go`（覆盖 `TestClassifySensitiveMail_NewsletterNotBlocked`、`TestClassifySensitiveMail_RealOTPSoftBlockedAndOverrideRedacts`、`TestClassifySensitiveMail_HardBlockedCannotOverride`），更新 `ai_test.go`、`mail_auto_privacy_test.go`、`translation_bilibili_test.go`；`cd desktop && go test ./internal/ai/... ./services/...` 全量通过；
- **前端单测与构建**：新增 `desktop/frontend/tests/sensitive-guard.test.mjs`，`cd desktop/frontend && npm run typecheck && npm test && npm run build` 全部通过（135/135 用例通过）；
- **全仓门禁**：`task verify`（含绑定生成、`gofmt`、`prettier --check`、`eslint`、`frontend:build`、`frontend:test`、`go vet`、`go test ./...`、`go build`）全量通过，所有新增与改动的手写源码文件均严格 `<= 200` 行；
- **本地 Alpha 打包**：执行 `task package:windows:alpha VERSION=v0.0.2-alpha.1` 成功生成带 `CN=OmniMail` Authenticode 签名的安装程序 `dist/release/v0.0.2-alpha.1/OmniMail-windows-Setup-v0.0.2.alpha.1.exe`（7.41 MB）及 `SHA256SUMS.txt` 供本地安装实测；
- **未验证事项**：未自动启动桌面程序进行手工点击验证，待本地安装 `v0.0.2-alpha.1` 实测。

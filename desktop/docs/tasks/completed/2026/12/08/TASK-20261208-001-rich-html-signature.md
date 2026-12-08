# TASK-20261208-001：邮件签名支持富文本与 HTML（Issue #102）

- **状态**：Completed
- **日期**：2026-12-08
- **关联 Issue**：[#102 邮件签名支持富文本或者html](https://github.com/mibgb65-cloud/OmniMail-APP/issues/102)
- **分支 / Worktree**：`feat/issue-102-rich-html-signature`（`E:\go\new\OmniMail-APP-issue-102`，基于 `origin/dev`）
- **提交状态**：随本分支提交并向 `dev` 发起 PR（关联 `Closes #102`）

## 需求与范围（P0 + P1b）

1. **P0：富文本与 HTML 签名完整闭环**
   - SQLite 迁移 v22 新增 `accounts.signature_html` 字段，保留 `accounts.signature` 存放纯文本降级版本，兼容已有纯文本签名。
   - 后端新增 `security.SanitizeSignatureHTML` 与 `security.SignatureHTMLToPlainText`，在 `accounts.Update` 边界强制执行白名单清洗并自动同步纯文本降级字段。
   - 后端 `outbox.CreateDraft` 同步注入 `BodyHTML`（`data-omnimail-signature="1"` 容器）与 `Body`（纯文本），并在转发模式下将签名置于用户输入区与原始邮件引用之间。
   - 前端扩展 `composeRichHtml.ts` 清洗白名单（支持表格、安全内联样式与签名块内 `https:` 图片），正文普通外链图片仍保持拦截。
   - 抽离共用 `SignatureEditor`（富文本编辑 + HTML 源码 + 实时安全预览），统一接入 `ComposeTab` 与 `AccountDetailView`，并修复 `ComposeTab` 保存按钮原先未调用后端持久化的问题。
2. **P1b：切号同步签名与工具栏一键插删**
   - 写信切换发件账号且开启「自动附加邮件签名」时，自动替换正文中的签名块为新账号签名（无签名则移除原签名块）。
   - 写信工具栏新增一键插入/移除当前账号签名按钮（`ComposeSignatureButton`）。

## 实际改动

- **后端（Go）**
  - `desktop/internal/storage/signature_html_v22_migration.go`、`db.go`、`signature_html_v22_migration_test.go`
  - `desktop/internal/security/signature_sanitizer.go`、`signature_sanitizer_test.go`
  - `desktop/internal/accounts/types.go`、`repo_stats.go`、`repo_write.go`、`signature.go`、`signature_test.go`
  - `desktop/internal/outbox/drafts.go`、`drafts_mirror.go`、`draft_signature.go`、`draft_signature_test.go`
- **前端（React + TypeScript）**
  - `desktop/frontend/bindings/...`（通过 `wails3 generate bindings` 重新生成）
  - `desktop/frontend/src/types/account.ts`、`services/accountApi.ts`、`services/accountPresetMapper.ts`
  - `desktop/frontend/src/components/compose/composeRichHtml.ts`、`composeRichHtmlAttrs.ts`、`composeSignature.ts`、`ComposeHeaderFields.tsx`、`ComposeToolbar.tsx`、`ComposeSignatureButton.tsx`
  - `desktop/frontend/src/components/settings/SignatureEditor.tsx`、`SignatureRichToolbar.tsx`、`SignatureHtmlModePane.tsx`、`SignatureImageUrlPopover.tsx`、`signatureEditorCommands.ts`、`ComposeTab.tsx`、`AccountDetailView.tsx`、`AccountIdentityFields.tsx`
  - `desktop/frontend/src/styles/signature-editor.css`、`src/main.tsx`、`src/state/composeDraftHelpers.ts`
  - `desktop/frontend/src/i18n/zh/signatureSettings.ts`、`en/signatureSettings.ts`、`zh/compose.ts`、`en/compose.ts`、`zhCN.ts`、`enUS.ts`
  - `desktop/frontend/tests/compose-signature.test.mjs`

## 验证结果

- `task bindings`：通过（生成 14 Services / 158 Models）
- 源码行数规范检查：所有改动与新增手写源码文件均 ≤ 200 行
- `pnpm format:check`：通过
- `pnpm lint`：0 errors（仅有已有文件 `McpSettingsTab.tsx` 1 warning）
- `pnpm build:dev`（`tsc --noEmit && vite build`）：通过
- `pnpm test`：`node --test` 182/182 通过，`vitest` 55 个测试文件 101/101 通过
- `gofmt -l .`、`go vet ./...`、`go test ./...`、`go build`：全部通过

## 未验证事项

- 未实际启动桌面窗口执行手工界面交互验收（按仓库规范不自动启动应用）。
- 未包含 P1a（本地上传签名图片持久化的独立 `account_signature_images` 表，当前签名图片通过 `https://` URL 或剪贴板安全栅格图片支持）。

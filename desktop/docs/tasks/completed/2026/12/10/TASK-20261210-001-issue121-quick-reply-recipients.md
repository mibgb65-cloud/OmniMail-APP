# TASK-20261210-001 修复快速回复在回复地址无效时直到提交后才提示无有效收件人（#121）

- **状态**：Completed
- **创建日期**：2026-12-10
- **完成日期**：2026-12-10
- **关联议题**：GitHub Issue #121（`快速回复在回复地址无效时直到提交后才提示无有效收件人`）

## 原始需求与范围

- 用户反馈：在阅读器底部使用快速回复（`QuickReplyBox`）时，若原邮件缺少有效 `Reply-To` 且 `From` 发件人地址为空或无效，输入正文并点击发送后，直到后端 MIME 构建/发件入队阶段才报错“请至少填写一位有效收件人”。
- 范围（桌面端 `desktop/`）：
  1. 统一前后端回复目标地址解析（优先有效 `Reply-To`，无效或为空时回退至有效 `From`）及邮箱地址合法性校验。
  2. 后端在草稿入队发件箱之前同步执行收件人有效性前置校验，避免无效地址创建失败发件队列任务，并在快速回复发送/切换完整回复时保留用户显式编辑的收件人与正文。
  3. 升级阅读器 `QuickReplyBox` UI：展示当前解析出的回复目标地址、支持行内编辑收件人或携带已输入正文/收件人切换至完整回复窗口（`ComposeModal`）；无有效回复地址时在提交前内联告警并禁用发送。
  4. 同步补齐 `ComposeModal` / `RecipientInputRow` 统一邮箱校验、中英双语 i18n、Wails TS 绑定及前后端单测/组件测试。

## 根因与实际改动

1. **后端统一回复目标解析与入队前收件人校验**：
   - 新增 `desktop/internal/mailproto/recipient_validate.go` 与 `recipient_validate_test.go`：提供 `IsValidEmailAddress`、`ParseValidRecipients`、`ValidateOutgoingRecipients`、`ParseReplyToHeader`、`ResolveReplyTargets`、`FormatRecipientDisplay`、`FormatReplyTargetList`，严格验证 RFC5322 有效邮箱及点分域名，拒绝空地址、纯显示名（如 `System <>`）及无域名的 `noreply` 等字符串。
   - 更新 `desktop/internal/mailproto/mime_builder.go` 与 `mime_builder_helpers.go`：`BuildRFC5322` 与 `Reply-To` 头部统一复用 `ValidateOutgoingRecipients` / `ParseValidRecipients`。
   - 更新 `desktop/internal/outbox/drafts_helpers.go`、`drafts_mirror.go`、`queue_ops.go`、`scheduler.go` 并新增 `reply_recipients_test.go`：
     - 回复草稿生成改为调用 `mailproto.ResolveReplyTargets`（无效时不写入无效占位符，直接置空 `[]`），并在存在显式有效 `PrefillTo` 时保留编辑结果；`reply-all` 按邮箱去重并过滤无效地址。
     - `SendDraft` 在落盘和入队前调用 `prepareDraftForSend` 同步校验身份锁与 `ValidateOutgoingRecipients`，无有效收件人时立即返回 `ERR_INVALID_INPUT`，不创建 `outbox_jobs` 记录。
   - 更新 `desktop/internal/search/dto.go` 与 `detail.go`：在 `MailItemDTO` 增加解码后的 `ReplyTo` 字段，并重新生成 `desktop/frontend/bindings/`。
2. **前端共享解析/校验与 `QuickReplyBox` 体验升级**：
   - 新增 `desktop/frontend/src/utils/replyTarget.ts` 并修复 `recipientList.ts` 对裸邮箱与无效片段的误合并，实现与后端一致的 `isValidEmailAddress`、`validateRecipientTokens`、`resolveReplyTargets`。
   - 更新 `desktop/frontend/src/types/mail.ts` 与 `services/mailMapper.ts` 透传 `replyTo`；更新 `components/compose/ComposeCalendarCard.tsx`、`RecipientInputRow.tsx`、`state/browserDraftBuilders.ts`、`state/composeDraftHelpers.ts`、`state/useComposeStore.ts`、`state/useSendMailAction.ts`、`state/chatComposerHelpers.ts`，实现完整回复、快速回复与聊天回复的收件人解析/校验一致，并保留显式编辑后的 `to` 与 `body`。
   - 新增 `desktop/frontend/src/components/mail/reader/QuickReplyTargetBar.tsx`、`useQuickReplyTarget.ts`、`styles/quick-reply-target.css`（接入 `main.tsx`），更新 `QuickReplyBox.tsx` 及中英双语词条 `i18n/{zh,en}/readerRecipients.ts`、`i18n/{zh,en}/compose.ts`：
     - 展开态展示解析出的回复目标地址及 `Reply-To` / `已修改` 标记，支持行内修改、恢复默认与格式校验；
     - 无有效回复地址时提交前展示内联告警条、禁用发送按钮，并支持直接「填写收件人」或携带已写正文切入「完整回复」。

## 验证结果

- `wails3 generate bindings -ts -i -f "-tags=bindings" .`：通过
- `gofmt -l .` & `prettier --check .`：通过
- `CGO_ENABLED=0 go vet ./...` & `GOOS=darwin GOARCH=arm64 go vet -tags="production,purego" ./...`：通过
- `CGO_ENABLED=0 go build` & `CGO_ENABLED=0 go test ./...`：全部通过（含新增 `internal/mailproto/recipient_validate_test.go` 与 `internal/outbox/reply_recipients_test.go`）
- `eslint .` & `tsc --noEmit` & `vite build --minify false --mode development`：通过（0 错误）
- 前端测试：`node --experimental-strip-types --test` 193/193 通过（含新增 `tests/reply-target.test.mjs`），Vitest 62 文件 119/119 用例通过（含新增 `spec/issue121-quick-reply-recipients.spec.tsx`）
- 未验证事项：无

# TASK-20261201-001：联系人对话视图与聊天闭环（Issue #17）

- **状态**：`Completed`（代码已提交、自动化验证通过、Windows 本地 Alpha 21 已构建）
- **日期**：`2026-12-01`
- **分支**：`feat/contact-chat-view`（基线 `origin/dev` `6325345`）
- **实现提交**：`b3f5304`（`feat(mail): 支持联系人对话视图与聊天回复闭环`）；本地 Alpha 21 安装包仅用于本地覆盖升级测试，不随 PR 上传或触发线上发版。
- **关联需求**：[GitHub Issue #17](https://github.com/mibgb65-cloud/OmniMail-APP/issues/17)
- **设计稿基准**：`OmniMail-redesign.fig` · `33 · 联系人对话视图与聊天闭环规范`（亮色 `1458410573:28` / `1458410573:777`，暗色 `1458410573:932` / `1458410573:1399`）

## 1. 实际完成改动

1. **SQLite `v13` 参与者物化索引与发件会话串联**：
   - 新增 `desktop/internal/storage/chat_participants_migration.go`（`v13`）：创建 `message_participants` 表与双索引，通过 `trg_msg_part_ai` / `trg_msg_part_au` 触发器同步展开收发邮件的 `sender_email`、`to_json`、`cc_json` 并回填存量记录。
   - 新增 `desktop/internal/outbox/queue_reply_thread.go` 并接入 `queue_ops.go`：发件入队时自动解析回复父邮件，继承同账户 `thread_id`、`in_reply_to` 与 `references_json`。
2. **正文引用与签名剥离引擎**：
   - 新增 `desktop/internal/mailproto/quote_stripper.go`（`StripQuotedMailBody`）：确定性剥离中英文引用引导行、`>` 引用行、HTML 引用容器与尾部移动签名，当剥离后为空时安全回退全文。
3. **Go `chatview` 聚合查询与 `MailService` 绑定**：
   - 新增 `desktop/internal/chatview/`（`types.go`、`identity.go`、`classify.go`、`query_raw.go`、`list.go`、`detail.go`、`detail_bubble.go`、`detail_enrich.go`、`detail_suggest.go`、`read.go`）与 `desktop/services/mail_chat.go`：实现多邮箱别名自动合并（`contacts` + `contact_aliases`）、`>= 3` 人讨论自动升群与新增抄送提示、`noreply` / 退订头机器邮件自动收纳、共享附件去重聚合、待回复问题提取、多人协作建议与绑定新别名 RPC，并通过 `task bindings` 生成 Wails v3 TypeScript 强类型绑定。
4. **四栏沉浸式对话前端、亮暗双色 Token 与双语国际化**：
   - 新增 `src/types/chat.ts`、`src/services/{chatApi,chatMapper}.ts`、`src/data/chatDemo*.ts`、`src/state/{ChatViewContext,useChatPrefsState,useChatViewData,useChatComposerActions,chatComposerHelpers}.ts`。
   - 新增 `src/components/mail/chat/` 模块化组件（`MailViewModeSwitch`、`ChatWorkspaceView`、`ChatListPane`、`ChatVipStrip`、`ChatConversationRow`、`ChatStreamPane`、`ChatStreamHeader`、`ChatBubbleCard`、`ChatBubbleAttachments`、`ChatAiPendingCard`、`ChatComposerCapsule`、`ChatContextSidebar`、`ChatContextIdentitySection`、`ChatContextSharedAndPrefs`），接入收件箱顶栏与 `Alt+V` 无损切换。
   - 新增 `src/styles/chat-*.css`（8 个模块化样式文件）与 `src/i18n/{zh,en}/chat.ts`，全量手写文件均严格控制在 `<= 200` 行且零原生表单控件。

## 2. 验证与限制

- `task verify` 全量通过：`prettier --check`、`eslint`、`tsc --noEmit`、`vite build`、Node `162/162` 单测、Vitest `18/18` 套件 `36/36` 用例、`go vet ./...`、Go `27` 包全量单测与桌面开发构建全部为 0 错误。
- 全仓新增与修改手写源码文件逐一核验均满足 `<= 200` 行门禁。
- 相关文档：[产品范围](../../../product/PRD.md) · [架构概览](../../../architecture/OVERVIEW.md) · [测试与质量门](../../../development/TESTING.md)。

## 3. Windows 本地更新包（2026-12-01）

- 从实现提交 `b3f5304` 执行 `task package:windows:alpha VERSION=v0.0.2-alpha.21`；前端生产压缩构建、Windows amd64 纯 Go 编译和 NSIS 安装包打包均成功。
- 主工作区产物：`dist/release/v0.0.2-alpha.21/OmniMail-windows-Setup-v0.0.2.alpha.21.exe`（`8,140,448` 字节 / `7.76 MB`）；复核产品版本 `v0.0.2-alpha.21`、PE 数字版本 `0.0.2.21`。
- SHA-256：`38b9807d079dc957170fdef9931f2f0a96ac749bf8b5c8e55a6836a23e4a4164`；目标安装包与同目录 `SHA256SUMS.txt` 完全一致。
- 签名：沿用本机 `CN=OmniMail`（证书指纹 `9A7EA83575F5CDCA6D3B63EA697E199298E8789D`），带 DigiCert SHA-256 时间戳（`CN=DigiCert SHA256 RSA4096 Timestamp Responder 2026 1`）。
- 未自动启动应用或安装程序。本地覆盖更新前建议先退出系统托盘中的旧版 OmniMail 进程；升级后首次打开各本地空间将自动平滑执行 SQLite `v13`（`message_participants`）迁移与存量参与者回填。

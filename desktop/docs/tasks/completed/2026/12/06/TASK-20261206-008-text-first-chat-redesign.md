# 对话收件箱极简纯文本流与下挂小附件卡重构（Issue #68）

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev`）
- 原始需求：针对以人为中心的对话模式（Issue #68，对标 ChatInbox / 微信 / Telegram），先更新 `.fig` 高保真设计稿，再重构对话收件箱 UI 使之彻底聚焦在文字信息上：左侧不区分真人对话、多人讨论、通知订阅常驻页签，仅保留极简头像、名称、最新单句文本与蓝/灰双色未读数；右侧对话卡片内只留该封邮件文本（仅主题首次出现或变更时在气泡顶部轻量标出），图片与文件附件作为紧凑小矩形卡片挂在对话气泡正下方，默认收起右侧往来档案抽屉。
- 范围：
  - 设计稿：`E:\go\高保真设计图\OmniMail\OmniMail-redesign.fig`（画板 `33 · 联系人对话视图与聊天闭环规范` 浅/深双模三栏主视图与底部规范卡）。
  - Go 后端：[list.go](../../../../../../internal/chatview/list.go)、[classify.go](../../../../../../internal/chatview/classify.go)、[automated.go](../../../../../../internal/chatview/automated.go)、[detail.go](../../../../../../internal/chatview/detail.go)、[detail_page.go](../../../../../../internal/chatview/detail_page.go)、[detail_batch.go](../../../../../../internal/chatview/detail_batch.go) 及 `internal/chatview/*_test.go`。
  - React 前端与样式：[chat.ts](../../../../../../frontend/src/types/chat.ts)、[useChatPrefsState.ts](../../../../../../frontend/src/state/useChatPrefsState.ts)、[ChatViewContext.tsx](../../../../../../frontend/src/state/ChatViewContext.tsx)、[chatDetailMerge.ts](../../../../../../frontend/src/state/chatDetailMerge.ts)、[useChatRichControls.ts](../../../../../../frontend/src/state/useChatRichControls.ts)、[ChatListPane.tsx](../../../../../../frontend/src/components/mail/chat/ChatListPane.tsx)、[ChatListFilterMenu.tsx](../../../../../../frontend/src/components/mail/chat/ChatListFilterMenu.tsx)、[ChatConversationRow.tsx](../../../../../../frontend/src/components/mail/chat/ChatConversationRow.tsx)、[ChatVipStrip.tsx](../../../../../../frontend/src/components/mail/chat/ChatVipStrip.tsx)、[ChatStreamHeader.tsx](../../../../../../frontend/src/components/mail/chat/ChatStreamHeader.tsx)、[ChatStreamPane.tsx](../../../../../../frontend/src/components/mail/chat/ChatStreamPane.tsx)、[ChatBubbleCard.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleCard.tsx)、[ChatBubbleBodyContent.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleBodyContent.tsx)、[ChatBubbleHoverBar.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleHoverBar.tsx)、[ChatBubbleAttachments.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleAttachments.tsx)、[ChatBubbleFooter.tsx](../../../../../../frontend/src/components/mail/chat/ChatBubbleFooter.tsx)、[chat-list.css](../../../../../../frontend/src/styles/chat-list.css)、[chat-list-extras.css](../../../../../../frontend/src/styles/chat-list-extras.css)、[chat-bubbles.css](../../../../../../frontend/src/styles/chat-bubbles.css)、[chat-attachments.css](../../../../../../frontend/src/styles/chat-attachments.css)、[chat-pending.css](../../../../../../frontend/src/styles/chat-pending.css)。

## 实际改动

1. **高保真设计稿同步落盘**：
   - 更新 `OmniMail-redesign.fig` 画板 `33` 的浅色（`1458410573:28`）与深色（`1458410573:932`）主界面（默认三栏极简布局、无分类页签双行列表、双色未读胶囊、纯文本气泡、首封内联轻量主题、侧边悬浮工具条与气泡正下方紧凑小矩形附件卡）及浅深规范说明卡（`1458410573:777`、`1458410573:1399`），导出 PNG 视觉核验后保存。
2. **Go `internal/chatview` 后端纯文本与内联截图提取**：
   - `ListConversations` 空 `tab` 默认为 `"all"` 大一统时间倒序混排，新增 `matchesConvTab` 兼容 `"all"`、`"people"`（真人 + 多人讨论）、`"direct"`、`"group"`、`"automated"`；
   - `shouldPreferRichHTML` 默认返回 `false`，消除首屏 HTML 卡片噪音，同时保留 `HasBodyHTML` 供按需切换或纯海报邮件兜底展开；
   - `queryConversationAttachments` 除普通附件（`is_inline = 0`）外，自动提取正文内粘贴的有效截图（`is_inline = 1 AND kind = 'image' AND size_bytes >= 8192`，无文件名时默认命名为 `正文截图.<ext>`），过滤 `< 8KB` 签名装饰小图标。
3. **React 对话收件箱极简重构**：
   - 移除 `ChatTopicSubbar.tsx`、`ChatDigestBar.tsx`、左侧三栏分段页签与 `最近联系` 组头；新增 `ChatListFilterMenu.tsx` 顶栏降噪筛选浮层，精简 `ChatVipStrip` 为纯头像行，`ChatConversationRow` 收敛为「头像 + 名称/时间 + 单行纯文本（去信 `↑ ` 前缀）/ 蓝灰双色未读胶囊」；
   - `profileSidebarOpen` 默认设为 `false`；气泡移除常驻头尾栏与邮箱胶囊，仅在话题起始或变更气泡内首行展示轻量主题，群聊入站保留发件人名；新增 `ChatBubbleHoverBar` 侧边悬浮工具条收纳引用回复、翻译、展开折叠引用、图文原文切换与查看原邮件；附件与内联截图移出 `.chat-bubble-card` 本体，作为紧凑小矩形卡片（`~224px` 宽）挂在气泡正下方、外置时间戳上方。

## 验证结果

- `go test ./internal/chatview/...`：混排筛选、首屏纯文本默认策略、`>= 8KB` 内联图片提取与 `< 8KB` 签名小图过滤单测全部通过。
- `task verify`：Wails TS 绑定、`gofmt`、Prettier、ESLint（0 error）、TypeScript 类型检查与前端构建、178 项 Node 单测、44 个 Vitest 测试套件（85 项用例）、`go vet`、`go test ./...` 与 `go build` 全部通过，所有手写源码文件均 `<= 200` 行且无 UTF-8 BOM。
- 未验证事项：按工作区规范未主动启动桌面应用窗口。
- 关联文档：[产品范围](../../../../../product/PRD.md) · [当前状态](../../../../../plans/CURRENT.md)。

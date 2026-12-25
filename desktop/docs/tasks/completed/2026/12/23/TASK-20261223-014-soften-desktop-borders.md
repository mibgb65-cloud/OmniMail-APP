# 桌面端边框与快速回复聚焦态

状态：Completed（未提交）

用户反馈快速回复边框接近黑色，对比度过高。外框和收件人输入框聚焦时直接使用品牌强调色，收件人栏与账号标签又形成多层描边。

调整深浅主题的边框与焦点令牌，减轻快速回复、设置、账号、标签、通讯录等控件描边，检查未勾选开关与复选框的可见度。保留实心操作、状态提示与键盘焦点反馈。

用户进一步要求让回复区融入阅读纸面，减少内外边界。回复区沿用工作纸底色，收件人行只留底部分隔线，账号和快捷键采用行内文字。编辑地址时仅输入框显示焦点环，错误地址使用柔和提示底。正文支持滚动，隐藏原生拖拽角标。

## 实现与验证

发丝、默认、控件、强调边框的浅色透明度分别设为 5%、8%、10%、14%，深色为 6.5%、9.5%、12%、16%。选中边与焦点环在浅色下使用 26% 与 8%，深色使用 28% 与 11%。键盘焦点轮廓统一为柔蓝色。遵循[桌面端设计规范](../../../../../architecture/DESIGN_SPEC.md)。

- 前端改动文件通过 Prettier 检查，最长 197 行。快速回复样式分别为 161、132 行。前端全量 ESLint、Node 191 项、Vitest 126 个文件 321 项及 `pnpm exec vite build --minify false --mode development` 均通过。
- Chromium 156 在 1536 × 960 视口打开前端开发构建的演示收件箱。验证页面临时隐藏了遮住编辑按钮的演示审批浮层。深浅主题均实测快速回复展开、失焦、正文聚焦、编辑收件人、无效地址、长文本滚动、设置搜索、规则开关和 AI 设置复选框。验证范围为浏览器演示数据。
- 从截图边框取样，浅色常态、正文聚焦、地址聚焦、设置搜索聚焦依次为 #f5f5f6、#c7d7fa、#c1d2f8、#c1d4f8，深色依次为 #242b37、#364a64、#3a506c、#354c66。

## 样式文件清单

- [components/calendar/calendar-form.css](../../../../../../frontend/src/components/calendar/calendar-form.css)
- [components/conditions/conditions.css](../../../../../../frontend/src/components/conditions/conditions.css)
- [components/mail/reader/zoom/reader-zoom.css](../../../../../../frontend/src/components/mail/reader/zoom/reader-zoom.css)
- [components/onboarding/setup/setup.css](../../../../../../frontend/src/components/onboarding/setup/setup.css)
- [components/settings/ai/ai-settings.css](../../../../../../frontend/src/components/settings/ai/ai-settings.css)
- [components/settings/networkProxyCard.css](../../../../../../frontend/src/components/settings/networkProxyCard.css)
- [components/todo/todo.css](../../../../../../frontend/src/components/todo/todo.css)
- [components/todo/todoRows.css](../../../../../../frontend/src/components/todo/todoRows.css)
- [styles/account-naming.css](../../../../../../frontend/src/styles/account-naming.css)
- [styles/account-rename-popover.css](../../../../../../frontend/src/styles/account-rename-popover.css)
- [styles/add-account-directory.css](../../../../../../frontend/src/styles/add-account-directory.css)
- [styles/add-account-modal.css](../../../../../../frontend/src/styles/add-account-modal.css)
- [styles/agent-companion-desktop.css](../../../../../../frontend/src/styles/agent-companion-desktop.css)
- [styles/agent-companion.css](../../../../../../frontend/src/styles/agent-companion.css)
- [styles/agent-copilot-cards.css](../../../../../../frontend/src/styles/agent-copilot-cards.css)
- [styles/agent-copilot-composer.css](../../../../../../frontend/src/styles/agent-copilot-composer.css)
- [styles/agent-entry.css](../../../../../../frontend/src/styles/agent-entry.css)
- [styles/agent-mcp.css](../../../../../../frontend/src/styles/agent-mcp.css)
- [styles/agent-session-history.css](../../../../../../frontend/src/styles/agent-session-history.css)
- [styles/agent-thinking-motion.css](../../../../../../frontend/src/styles/agent-thinking-motion.css)
- [styles/agent-welcome.css](../../../../../../frontend/src/styles/agent-welcome.css)
- [styles/agent-workspace.css](../../../../../../frontend/src/styles/agent-workspace.css)
- [styles/ai-pane.css](../../../../../../frontend/src/styles/ai-pane.css)
- [styles/ai-provider-settings.css](../../../../../../frontend/src/styles/ai-provider-settings.css)
- [styles/chat-pending.css](../../../../../../frontend/src/styles/chat-pending.css)
- [styles/chat-phase2.css](../../../../../../frontend/src/styles/chat-phase2.css)
- [styles/compose-drop-zone.css](../../../../../../frontend/src/styles/compose-drop-zone.css)
- [styles/compose-inline-ai.css](../../../../../../frontend/src/styles/compose-inline-ai.css)
- [styles/compose-rich-editor.css](../../../../../../frontend/src/styles/compose-rich-editor.css)
- [styles/compose-rich-toolbar.css](../../../../../../frontend/src/styles/compose-rich-toolbar.css)
- [styles/compose.css](../../../../../../frontend/src/styles/compose.css)
- [styles/controls.css](../../../../../../frontend/src/styles/controls.css)
- [styles/datetime-picker.css](../../../../../../frontend/src/styles/datetime-picker.css)
- [styles/documents/controls.css](../../../../../../frontend/src/styles/documents/controls.css)
- [styles/drawers.css](../../../../../../frontend/src/styles/drawers.css)
- [styles/enterprise-directory.css](../../../../../../frontend/src/styles/enterprise-directory.css)
- [styles/enterprise/members.css](../../../../../../frontend/src/styles/enterprise/members.css)
- [styles/enterprise/sources.css](../../../../../../frontend/src/styles/enterprise/sources.css)
- [styles/fade-scroll.css](../../../../../../frontend/src/styles/fade-scroll.css)
- [styles/image-peek.css](../../../../../../frontend/src/styles/image-peek.css)
- [styles/interaction.css](../../../../../../frontend/src/styles/interaction.css)
- [styles/label-edit-popover.css](../../../../../../frontend/src/styles/label-edit-popover.css)
- [styles/label-popover.css](../../../../../../frontend/src/styles/label-popover.css)
- [styles/label-triggers.css](../../../../../../frontend/src/styles/label-triggers.css)
- [styles/mail-import.css](../../../../../../frontend/src/styles/mail-import.css)
- [styles/mail-question.css](../../../../../../frontend/src/styles/mail-question.css)
- [styles/mail-reader-extras.css](../../../../../../frontend/src/styles/mail-reader-extras.css)
- [styles/mail-reader-recipients.css](../../../../../../frontend/src/styles/mail-reader-recipients.css)
- [styles/mail-security-banner.css](../../../../../../frontend/src/styles/mail-security-banner.css)
- [styles/mail-translation-guard.css](../../../../../../frontend/src/styles/mail-translation-guard.css)
- [styles/mark-all-read.css](../../../../../../frontend/src/styles/mark-all-read.css)
- [styles/onboarding-theme-cards.css](../../../../../../frontend/src/styles/onboarding-theme-cards.css)
- [styles/quick-reply-target.css](../../../../../../frontend/src/styles/quick-reply-target.css)
- [styles/settings.css](../../../../../../frontend/src/styles/settings.css)
- [styles/sidebar-resize.css](../../../../../../frontend/src/styles/sidebar-resize.css)
- [styles/signature-editor.css](../../../../../../frontend/src/styles/signature-editor.css)
- [styles/switch.css](../../../../../../frontend/src/styles/switch.css)
- [styles/tokens/actions.css](../../../../../../frontend/src/styles/tokens/actions.css)
- [styles/tokens/surfaces.css](../../../../../../frontend/src/styles/tokens/surfaces.css)
- [styles/topbar.css](../../../../../../frontend/src/styles/topbar.css)
- [styles/translation-progress.css](../../../../../../frontend/src/styles/translation-progress.css)
- [styles/workbuddy-mail-list.css](../../../../../../frontend/src/styles/workbuddy-mail-list.css)

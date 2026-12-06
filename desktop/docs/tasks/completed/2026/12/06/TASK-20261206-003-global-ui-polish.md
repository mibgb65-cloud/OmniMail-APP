# 桌面端全站 UI/UX 四项精细化重设计（智能体协同中枢 / 去原生日期时间 / 对话防挤压 / 设置收口）

- 状态：Completed（实现提交 ec40b84，已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 37）
- 原始需求：用户要求自主检查全站可优化 UI，先设计再优化；经全仓 12 个模块走查与用户确认，一并落地 P1~P4 全部四项重设计并通过全量门禁合入 `dev`、打包 Alpha 37。
- 范围：
  - **P1 右侧智能体协同中枢**：[useAgentStore.ts](../../../../../../frontend/src/state/useAgentStore.ts)、[useAgentTurnStreamEvents.ts](../../../../../../frontend/src/state/useAgentTurnStreamEvents.ts)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[AgentCopilotHeader.tsx](../../../../../../frontend/src/components/ai/AgentCopilotHeader.tsx)、[AgentSessionPopover.tsx](../../../../../../frontend/src/components/ai/AgentSessionPopover.tsx)、[AgentEngineSwitcher.tsx](../../../../../../frontend/src/components/ai/AgentEngineSwitcher.tsx)、[AgentTurnList.tsx](../../../../../../frontend/src/components/ai/AgentTurnList.tsx)、[AgentEmptyWelcome.tsx](../../../../../../frontend/src/components/ai/AgentEmptyWelcome.tsx)、[AgentComposerBox.tsx](../../../../../../frontend/src/components/ai/AgentComposerBox.tsx)、[AgentSkillBar.tsx](../../../../../../frontend/src/components/ai/AgentSkillBar.tsx)、[agent-copilot.css](../../../../../../frontend/src/styles/agent-copilot.css)、[agent-copilot-cards.css](../../../../../../frontend/src/styles/agent-copilot-cards.css)、[agent-copilot-composer.css](../../../../../../frontend/src/styles/agent-copilot-composer.css)、[agent-copilot-extras.css](../../../../../../frontend/src/styles/agent-copilot-extras.css)。
  - **P2 去原生日期/时间与会议链接识别**：[DateTimePicker.tsx](../../../../../../frontend/src/components/common/DateTimePicker.tsx)、[DateTimeSlotBar.tsx](../../../../../../frontend/src/components/common/DateTimeSlotBar.tsx)、[datetime-picker.css](../../../../../../frontend/src/styles/datetime-picker.css)、[CalendarEventFields.tsx](../../../../../../frontend/src/components/calendar/CalendarEventFields.tsx)、[meetingPlatformDetect.ts](../../../../../../frontend/src/components/calendar/meetingPlatformDetect.ts)、[calendar-cards.css](../../../../../../frontend/src/components/calendar/calendar-cards.css)。
  - **P3 对话收件箱五栏防挤压与滚动统一**：[ChatContextSidebar.tsx](../../../../../../frontend/src/components/mail/chat/ChatContextSidebar.tsx)、[ChatStreamPane.tsx](../../../../../../frontend/src/components/mail/chat/ChatStreamPane.tsx)、[ChatStreamHeaderActions.tsx](../../../../../../frontend/src/components/mail/chat/ChatStreamHeaderActions.tsx)、[chat-context.css](../../../../../../frontend/src/styles/chat-context.css)、[chat-stream.css](../../../../../../frontend/src/styles/chat-stream.css)。
  - **P4 设置页三引擎与自动化规则收口**：[LocalAgentEnginesCard.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEnginesCard.tsx)、[RulesTab.tsx](../../../../../../frontend/src/components/settings/RulesTab.tsx)、[ui-polish-v37.spec.tsx](../../../../../../frontend/spec/ui-polish-v37.spec.tsx)、[calendar.spec.tsx](../../../../../../frontend/spec/calendar.spec.tsx)、[AgentCopilotPane.test.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.test.tsx)。

## 实际改动

1. **右侧「智能体协同中枢」高密度重设计（P1）**：
   - 顶栏标题与四引擎分段条接入 `@container` 窄宽自适应短标签（`< 380px` 自动切换 `Codex` / `Agy` 避免 `…` 截断）与引擎就绪绿点，新增 `AgentSessionPopover` 会话历史浮层与 `useAgentStore.selectSession` 按需懒加载会话轮次；
   - 新增空对话 `AgentEmptyWelcome` 品牌引导卡 + 2×2 高频场景一键指令卡，补齐首字节返回前的 `.agent-thinking-pulse` 脉冲思考动效；
   - 底部升级为单行横向滚动技能条 + 框内可移除 `/skill` 技能芯片 + `FadeTextarea` 自适应多行输入框（`Enter` 发送、`Shift+Enter` 换行，底部内嵌安全守卫条）。
2. **自定义日期时间选择器升级与会议平台智能识别（P2）**：
   - 修复 `DateTimePicker.tsx` 原硬编码 `2026-11-21` 今日高亮缺陷，扩展 `mode?: "datetime" | "date"` 与 48 格半小时（`00:00`–`23:30`）滚动时间槽；
   - 彻底移除 `CalendarEventFields.tsx` 内浏览器原生 `<input type="date" | "datetime-local">` 与原生 `<textarea>`，并新增飞书 / 腾讯会议 / Zoom / Google Meet / Teams / Webex 链接平台实时识别胶囊。
3. **对话收件箱五栏防挤压与 `FadeScroll` 统一（P3）**：
   - 当右侧 AI 侧栏停靠且窗口宽度 `< 1640px` 时，`ChatContextSidebar` 自动切换为浮层抽屉 `is-drawer` 保障对话流充裕阅读宽度；`ChatStreamHeaderActions` 窄宽自动收纳为带 `Tooltip` 的纯图标按钮，消息流与上下文侧栏统一接入 `FadeScroll`。
4. **设置页本地智能体引擎与自动化规则视觉收口（P4）**：
   - 对齐 OpenPencil `35.03` 为 `LocalAgentEnginesCard` 补齐单选指示圆点、激活态皇家蓝高亮卡、`当前激活` 胶囊、语义分色协议标签与浅灰圆角知识库信息框；`RulesTab` 补齐 0 规则空态引导卡、精简账号展示名 + `ProviderIcon` 与统一 `ToggleSwitch`。

## 验证结果

- `pnpm exec vitest run spec/ui-polish-v37.spec.tsx spec/calendar.spec.tsx src/components/ai/AgentCopilotPane.test.tsx src/components/settings/AiSettingsTab.agent.test.tsx src/components/mail/chat/ChatWorkspaceView.test.tsx`：5 个测试文件 8 项断言全部通过。
- `task verify`：Wails 绑定、`gofmt`、Prettier、ESLint（0 error）、Node 测试、Vitest 全量测试套件、`go vet` 与 `go test ./...` 全部通过，所有手写文件均 `<= 200` 行。
- 未验证事项：多屏高分屏缩放（150%/175%）下的窄栏像素级体感待实机日常使用观察。
- 关联文档：[当前状态](../../../../plans/CURRENT.md) · [日历与日程](../../../../product/calendar.md)。

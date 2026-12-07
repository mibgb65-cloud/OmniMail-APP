# 优化智能体思考摘要与 MCP 工具轨迹折叠开关平滑动画，并消除重复的工具调用回声轨迹

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 46）
- 原始需求：用户反馈智能体侧栏中的思考逻辑与「MCP 工具协同与界面遥控轨迹」折叠开关没有任何动画、切换生硬（截图同时显示同一 MCP 工具出现多条重复的 `Run mcp_omnimail_...` 冗余轨迹行）。
- 范围：
  - React 前端组件与动效样式：[AgentCollapsePanel.tsx](../../../../../../frontend/src/components/ai/AgentCollapsePanel.tsx)、[AgentTurnList.tsx](../../../../../../frontend/src/components/ai/AgentTurnList.tsx)、[AgentToolTraceCard.tsx](../../../../../../frontend/src/components/ai/AgentToolTraceCard.tsx)、[AgentCopilotPane.test.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.test.tsx)、[main.tsx](../../../../../../frontend/src/main.tsx)、[agent-copilot-cards.css](../../../../../../frontend/src/styles/agent-copilot-cards.css)、[agent-collapse-motion.css](../../../../../../frontend/src/styles/agent-collapse-motion.css)、[agent-collapse-motion.spec.tsx](../../../../../../frontend/spec/agent-collapse-motion.spec.tsx)。
  - Go 后端轨迹去重：[agy_events.go](../../../../../../internal/agentharness/agy_events.go)、[agy_events_test.go](../../../../../../internal/agentharness/agy_events_test.go)、[agent_service_helpers.go](../../../../../../services/agent_service_helpers.go)。

## 实际改动

1. **手风琴平滑高度/透明度过渡 + 箭头旋转 + 按压微交互**：
   - 新增 `AgentCollapsePanel` 与 `AgentCollapseChevron`（配 `agent-collapse-motion.css`）：废除原有的 `{open && (...)}` 条件卸载与两个 SVG 图标生硬替换，改为 DOM 常驻的 CSS Grid `grid-template-rows: 0fr -> 1fr`（`260ms cubic-bezier(0.22, 1, 0.36, 1)`）平滑高度过渡、内容轻位移渐隐（`opacity` + `translateY(-4px -> 0)`）以及单箭头 `0deg -> 90deg` 弹性旋转；
   - 收起态自动挂载 `inert`、`aria-hidden="true"` 与 `pointer-events: none`，杜绝键盘 Tab 误聚焦隐藏控件，并在 `@media (prefers-reduced-motion: reduce)` 下自动无动画降级；
   - 折叠标题补充悬停底色过渡、焦点环与 `:active` 轻按压缩放微反馈，思考完成自动收起时同样平滑过渡无跳变。
2. **消除 ACP `Run mcp_omnimail_*` 重复回声刷屏**：
   - `normalizeAgyToolName` 统一将 `Run mcp_omnimail_<tool>` 归一化至 `mcp__omnimail__<tool>`，交由内置 MCP 服务端输出带中文摘要与毫秒耗时的权威审计轨迹；前端 `normalizeDisplayTraces` 同步对历史已落库会话去重收敛。

## 验证结果

- 新增 `agent-collapse-motion.spec.tsx` 与 `agy_events_test.go` 单测通过。
- `task verify` 全量通过，全部修改与新增手写源码文件均严格控制在 `<= 200` 行以内。

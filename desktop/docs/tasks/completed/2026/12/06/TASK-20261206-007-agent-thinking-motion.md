# 智能体协同与 Omni AI 思考推理、工具执行与流式输出全链路动效升级

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 41）
- 原始需求：用户反馈 AI 工作过程中的「正在推理思考…」状态过于静态单调，希望补充思考、工具协同与流式生成动画以提升交互体验。
- 范围：
  - React 前端与样式：[agent-thinking-motion.css](../../../../../../frontend/src/styles/agent-thinking-motion.css)、[agent-copilot-cards.css](../../../../../../frontend/src/styles/agent-copilot-cards.css)、[main.tsx](../../../../../../frontend/src/main.tsx)、[AgentThinkingIndicator.tsx](../../../../../../frontend/src/components/ai/AgentThinkingIndicator.tsx)、[AgentTurnList.tsx](../../../../../../frontend/src/components/ai/AgentTurnList.tsx)、[AgentToolTraceCard.tsx](../../../../../../frontend/src/components/ai/AgentToolTraceCard.tsx)、[AgentCopilotHeader.tsx](../../../../../../frontend/src/components/ai/AgentCopilotHeader.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[useAiChatScroll.ts](../../../../../../frontend/src/components/ai/useAiChatScroll.ts)、[AiStatusPanel.tsx](../../../../../../frontend/src/components/ai/AiStatusPanel.tsx)、[agentCopilot.ts (zh)](../../../../../../frontend/src/i18n/zh/agentCopilot.ts)、[agentCopilot.ts (en)](../../../../../../frontend/src/i18n/en/agentCopilot.ts)。
  - 单测：[agent-thinking-motion.spec.tsx](../../../../../../frontend/spec/agent-thinking-motion.spec.tsx)、[agent-turn-dedup.spec.tsx](../../../../../../frontend/spec/agent-turn-dedup.spec.tsx)。

## 实际改动

1. **修复缺失动画关键帧并构建 GPU 合成（`transform` / `opacity`）全阶段动效**：
   - **等待首包与工具后思考接力卡（`AgentThinkingIndicator`）**：新增星芒呼吸光环（`.agent-thinking-orb`）、分阶段状态副文案（「正在连接智能体沙箱与工作区上下文…」→「正在深度分析邮件与协同工具…」）、`0.1s` 精度实时读秒徽章、右侧三阶错峰声波律动柱（`.agent-thinking-wave`）与底部流光扫光条（`.agent-thinking-sweep-bar`）；当 MCP 工具执行结束但最终正文尚未到达时自动接力展示，彻底消除等待空窗期的静态假死感；
   - **流式推理块与正文呼吸光标（`AgentTurnList`）**：推理流式更新时同步展示实时耗时、声波柱与末尾呼吸光标（`.agent-stream-caret`），正文流式输出时附带跟随光标并在完成后自动收敛；
   - **MCP 工具执行态与侧栏自动贴底跟随（`AgentToolTraceCard` + `AgentCopilotPane` + `AiStatusPanel`）**：`running` 工具行展示平滑旋转图标与高亮底框，侧栏顶栏状态点在运行态同步呼吸脉冲，消息流在用户未主动上滚时随流式增量自动贴底，`Omni AI` 处理卡片同步统一动效语言，且全量支持 `prefers-reduced-motion: reduce` 无障碍降级。

## 验证结果

- `vitest run spec/agent-thinking-motion.spec.tsx src/components/ai/AgentCopilotPane.test.tsx spec/agent-turn-dedup.spec.tsx`：全部通过。
- `task verify`：全绿通过，全部手写源码文件均 `<= 200` 行。
- 未验证事项：无。
- 关联文档：[当前状态](../../../../plans/CURRENT.md)。

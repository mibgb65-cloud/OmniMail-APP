# 修复 WorkBuddy `DeferExecuteTool` 权限拦截问题，并新增 OmniMail 侧栏内联工具运行授权闭环

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 47）
- 原始需求：
  1. 用户使用 WorkBuddy 智能体读取当前邮件时，返回提示 `omnimail MCP 工具只能通过 DeferExecuteTool 间接调用，而 DeferExecuteTool 被拒绝——当前运行在 dontAsk 模式`；
  2. 用户希望不仅打通邮件协同工具读取，当智能体需要运行额外工具权限时，可以直接在 OmniMail 界面内点击允许或拒绝。
- 范围：
  - Go 智能体驱动与权限网关：[types.go](../../../../../../internal/agentharness/types.go)、[permission_gate.go](../../../../../../internal/agentharness/permission_gate.go)、[stream_json_turn.go](../../../../../../internal/agentharness/stream_json_turn.go)、[codebuddy_turn.go](../../../../../../internal/agentharness/codebuddy_turn.go)、[claude_turn.go](../../../../../../internal/agentharness/claude_turn.go)、[agy_events.go](../../../../../../internal/agentharness/agy_events.go)、[agy_driver.go](../../../../../../internal/agentharness/agy_driver.go)、[agy_turn.go](../../../../../../internal/agentharness/agy_turn.go)、[codex_events.go](../../../../../../internal/agentharness/codex_events.go)、[codex_turn.go](../../../../../../internal/agentharness/codex_turn.go)、[sandbox.go](../../../../../../internal/agentharness/sandbox.go)、[login_helpers.go](../../../../../../internal/agentharness/login_helpers.go)、[permission_gate_test.go](../../../../../../internal/agentharness/permission_gate_test.go)、[mock_subprocs_test.go](../../../../../../internal/agentharness/mock_subprocs_test.go)。
  - Go 事件与服务层：[agent_events.go](../../../../../../internal/events/agent_events.go)、[agent_service.go](../../../../../../services/agent_service.go)、[agent_service_turns.go](../../../../../../services/agent_service_turns.go)、[agent_service_helpers.go](../../../../../../services/agent_service_helpers.go)、[agent_service_permissions.go](../../../../../../services/agent_service_permissions.go)。
  - React 前端与国际化：[agent.ts](../../../../../../frontend/src/types/agent.ts)、[agentApi.ts](../../../../../../frontend/src/services/agentApi.ts)、[agentEventDispatch.ts](../../../../../../frontend/src/state/agentEventDispatch.ts)、[useAgentPermissionPrompts.ts](../../../../../../frontend/src/state/useAgentPermissionPrompts.ts)、[useAgentTurnStreamEvents.ts](../../../../../../frontend/src/state/useAgentTurnStreamEvents.ts)、[useAgentStore.ts](../../../../../../frontend/src/state/useAgentStore.ts)、[AgentPermissionCard.tsx](../../../../../../frontend/src/components/ai/AgentPermissionCard.tsx)、[AgentTurnList.tsx](../../../../../../frontend/src/components/ai/AgentTurnList.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[agent-collapse-motion.css](../../../../../../frontend/src/styles/agent-collapse-motion.css)、[agentCopilot.ts (zh)](../../../../../../frontend/src/i18n/zh/agentCopilot.ts)、[agentCopilot.ts (en)](../../../../../../frontend/src/i18n/en/agentCopilot.ts)、[agent-permission-approval.spec.tsx](../../../../../../frontend/spec/agent-permission-approval.spec.tsx)。
  - 架构与产品文档：[ADR-004-multi-agent-copilot-mcp.md](../../../../../decisions/ADR-004-multi-agent-copilot-mcp.md)、[PRD.md](../../../../../product/PRD.md)。

## 实际改动

1. **彻底消除 WorkBuddy `DeferExecuteTool` 与 `dontAsk` 拦截**：
   - 将 WorkBuddy 切换至 `--permission-mode default`（Claude 同步开启 `--permission-prompt-tool stdio`）并在 `consumeStreamJsonTurn` 中保持 `stdin` 双向通道直至收到 `result`；
   - `EvaluateToolCallPermission` 自动解包 `DeferExecuteTool.input.toolName`，对所有 `omnimail` 内置 MCP 工具、`ToolSearch` 及工作目录只读检索毫秒级静默放行；
   - `isPoisonedNoToolSession` 自动识别并清空曾被 `DeferExecuteTool` / `dontAsk` 污染的历史 `RemoteSessionID`，用户无需手动新建会话即可直接恢复读取邮件。
2. **OmniMail 侧栏内联工具运行授权闭环（允许本次 / 本会话允许 / 拒绝）**：
   - 统一打通 `stream-json` `control_request`（WorkBuddy / Claude）、ACP `session/request_permission`（Antigravity）与 JSON-RPC 审批请求（Codex），在物理硬拦截 `secrets.vault` / `omnimail.db` 访问红线的前提下，将外部工具请求挂起并推送 `omnimail:agent:permission-request`；
   - 侧栏对话流实时展示 `AgentPermissionCard`（带风险分级胶囊与参数摘要），用户点击「允许本次」「本会话允许」或「拒绝」后经 `AgentService.ResolveToolPermission` 即时唤醒子进程继续执行。

## 验证结果

- 新增 Go 权限解包与双向审批单测（`permission_gate_test.go`）及前端内联审批卡片单测（`agent-permission-approval.spec.tsx`）全部通过。
- `task verify` 全量通过，所有修改与新增手写源码文件严格控制在 `<= 200` 行以内。

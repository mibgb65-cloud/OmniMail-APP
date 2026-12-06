# 智能体协同 MCP 工具审批拒止修复、外置 MCP 隔离与重复推理提示治理

- 状态：Completed（实现提交 194220f，已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 38）
- 原始需求：用户实机反馈右侧「智能体协同」（Codex）读取当前选中邮件时提示「我暂时无法读取你当前选中的邮件」，且界面同时出现两条「> 正在推理思考…」状态块。
- 范围：
  - Go 后端：[tool_schemas.go](../../../../../../internal/mcpserver/tool_schemas.go)、[tool_schemas_agent.go](../../../../../../internal/mcpserver/tool_schemas_agent.go)、[codex_config.go](../../../../../../internal/agentharness/codex_config.go)、[codex_driver.go](../../../../../../internal/agentharness/codex_driver.go)、[codex_events.go](../../../../../../internal/agentharness/codex_events.go)、[codex_turn.go](../../../../../../internal/agentharness/codex_turn.go)、[sandbox.go](../../../../../../internal/agentharness/sandbox.go)、[login_helpers.go](../../../../../../internal/agentharness/login_helpers.go)、[store.go](../../../../../../internal/agentharness/store.go)、[agent_service.go](../../../../../../services/agent_service.go)、[agent_service_turns.go](../../../../../../services/agent_service_turns.go)、[agent_service_helpers.go](../../../../../../services/agent_service_helpers.go)。
  - React 前端与测试：[agentTurnMerge.ts](../../../../../../frontend/src/state/agentTurnMerge.ts)、[useAgentStore.ts](../../../../../../frontend/src/state/useAgentStore.ts)、[useAgentTurnStreamEvents.ts](../../../../../../frontend/src/state/useAgentTurnStreamEvents.ts)、[useAgentUiBridge.ts](../../../../../../frontend/src/state/useAgentUiBridge.ts)、[useAgentRuntime.ts](../../../../../../frontend/src/state/useAgentRuntime.ts)、[AgentTurnList.tsx](../../../../../../frontend/src/components/ai/AgentTurnList.tsx)、[agentApi.ts](../../../../../../frontend/src/services/agentApi.ts)、[agent-turn-dedup.spec.tsx](../../../../../../frontend/spec/agent-turn-dedup.spec.tsx)、[drivers_test.go](../../../../../../internal/agentharness/drivers_test.go)、[ephemeral_tools_test.go](../../../../../../internal/mcpserver/ephemeral_tools_test.go)。

## 实际改动

1. **修复 Codex 0.173+ `MCP tool call requires approval, but approval policy is never` 拒止与工具名称不对齐**：
   - 在 `tool_schemas.go` 与 `tool_schemas_agent.go` 为全部 20 个本地 MCP 工具显式声明 `annotations`（只读查询工具标记 `readOnlyHint: true`、全部本地受控工具标记 `destructiveHint: false, openWorldHint: false`），并在 `codex_config.go` 设置 `mcp_servers.omnimail.default_tools_approval_mode="auto"`；
   - 修正 `sandbox.go` 系统指令中的邮件读取工具名为真实注册的 `get_thread`，补齐 `isolated` 模式回环 `NO_PROXY`，并在 `discoverExternalCodexMcpServers` 中自动将本机 `config.toml` 其他外部 MCP Server 设为 `enabled=false`（消除失效 OAuth 拖慢与外部工具串扰）；
   - 完善 `codex_events.go` 对 Codex v2 `item/started` / `item/completed` `mcpToolCall`（`item.tool`、`item.status=="failed"`）与 `summaryTextDelta` 的解析，并在 `agent_service_helpers.go` 对曾因该缺陷拒答的旧会话自动重置 `remote_session_id`。
2. **修复重复「正在推理思考…」状态块与工作区快照竞态**：
   - `SendTurn` 请求体携带前端实时 `workspaceContext` 快照，后端启动模型前原子刷新工作区焦点邮件 ID，杜绝 220ms 防抖空窗；
   - 前端新增 `mergeSubmittedTurnPair` 消除异步流式 `running` 事件先于 `sendTurn` RPC 返回到达导致的 `assistantTurn` 双重挂载，后端在打开空间/读取轮次/发起新轮次时自动收敛历史遗留 `running` 状态，并移除推理提示文案多余的 `>` 前缀。

## 验证结果

- `go test ./internal/agentharness/... ./internal/mcpserver/... ./services/...` 与 `vitest run spec/agent-turn-dedup.spec.tsx`：全部通过。
- `task verify`：Wails 绑定、`gofmt`、Prettier、ESLint（0 error）、Node 测试、Vitest 全量测试套件、`go vet` 与 `go test ./...` 全部通过，所有手写源码文件均 `<= 200` 行。
- 未验证事项：Antigravity / Claude Code 在极端大体积邮件线程（> 100 封）下的流式耗时待日常使用观察。
- 关联文档：[当前状态](../../../../plans/CURRENT.md)。

# 侧栏精简为「Omni AI | 默认外部助手」双段切换并接入腾讯 CodeBuddy / WorkBuddy 智能体

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 42）
- 原始需求：
  1. 侧栏顶部分段条仅保留「Omni AI」与「当前选中的 1 个外部智能体助手」双 Tab，其余外部智能体切换收纳进「设置 → AI」；
  2. 新增接入国内腾讯 WorkBuddy / CodeBuddy CLI（`codebuddy` / `cbc` / WorkBuddy 桌面内置 CLI）。
- 范围：
  - Go 后端：[types.go](../../../../../../internal/config/types.go)、[defaults.go](../../../../../../internal/config/defaults.go)、[agent_settings.go](../../../../../../internal/config/agent_settings.go)、[agent_kb_path.go](../../../../../../internal/config/agent_kb_path.go)、[codebuddy_driver.go](../../../../../../internal/agentharness/codebuddy_driver.go)、[codebuddy_turn.go](../../../../../../internal/agentharness/codebuddy_turn.go)、[codebuddy_paths.go](../../../../../../internal/agentharness/codebuddy_paths.go)、[model_discovery.go](../../../../../../internal/agentharness/model_discovery.go)、[login_helpers.go](../../../../../../internal/agentharness/login_helpers.go)、[agent_service.go](../../../../../../services/agent_service.go)、[agent_service_turns.go](../../../../../../services/agent_service_turns.go)。
  - React 前端与单测：[settings.ts](../../../../../../frontend/src/types/settings.ts)、[settingsDefaults.ts](../../../../../../frontend/src/data/settingsDefaults.ts)、[settingsMapper.ts](../../../../../../frontend/src/services/settingsMapper.ts)、[agentMockData.ts](../../../../../../frontend/src/services/agentMockData.ts)、[agentTurnMerge.ts](../../../../../../frontend/src/state/agentTurnMerge.ts)、[useAgentConfigActions.ts](../../../../../../frontend/src/state/useAgentConfigActions.ts)、[useAgentTurnStreamEvents.ts](../../../../../../frontend/src/state/useAgentTurnStreamEvents.ts)、[AgentEngineSwitcher.tsx](../../../../../../frontend/src/components/ai/AgentEngineSwitcher.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[LocalAgentEnginesCard.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEnginesCard.tsx)、[sidebar-dual-tab-workbuddy.spec.tsx](../../../../../../frontend/spec/sidebar-dual-tab-workbuddy.spec.tsx)、[drivers_test.go](../../../../../../internal/agentharness/drivers_test.go)。

## 实际改动

1. **侧栏双段 Tab 精简与设置页默认外部助手解耦**：
   - `AppSettings` 新增 `agentDefaultCliEngine`（默认 `"codex"`，支持 `"codex" | "codebuddy" | "claude" | "agy"`）与 `agentCodebuddyModel`；
   - `AgentEngineSwitcher` 从 4 列精简为 2 列（`Omni AI` | `● 智能体 · <主力外部助手>`），去掉工程术语 `· RPC` / `· ACP`；「设置 → AI」中的引擎列表专门管理全部 4 家外部智能体的默认绑定、一键登录与模型配置，侧栏实时联动。
2. **腾讯 WorkBuddy / CodeBuddy 驱动接入（`CodeBuddyDriver`）**：
   - 自动发现 PATH 下的 `codebuddy` / `cbc` / `codebuddy-code` 及本机 WorkBuddy 桌面内置 CLI；
   - 基于公开 `--input-format stream-json --output-format stream-json --strict-mcp-config --mcp-config <0600 temp json>` 只读沙箱与本地回环 MCP 协同，内置混元 `hy4-preview` / `hy3`、`deepseek-v4.1-flash`、`glm-5.3`、`kimi-k3` 模型预设及 `--acp` `authenticate` 登录授权。

## 验证结果

- `go test ./internal/config/... ./internal/agentharness/... ./services/...` 与 `vitest run spec/sidebar-dual-tab-workbuddy.spec.tsx`：全部通过。
- `task verify`：全绿通过，全部手写源码文件均 `<= 200` 行。
- 未验证事项：无。
- 关联文档：[当前状态](../../../../../plans/CURRENT.md)。

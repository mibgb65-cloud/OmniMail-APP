# 智能体协同三引擎（Codex / Claude Code / Antigravity）模型发现与可视化切换

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 39）
- 原始需求：用户反馈右侧「智能体协同」无法自主查看、选择或切换三家本地 CLI 智能体引擎（Codex / Claude Code / Antigravity）的模型。
- 范围：
  - Go 后端：[types.go](../../../../../../internal/config/types.go)、[agent_settings.go](../../../../../../internal/config/agent_settings.go)、[types.go](../../../../../../internal/agentharness/types.go)、[model_discovery.go](../../../../../../internal/agentharness/model_discovery.go)、[codex_driver.go](../../../../../../internal/agentharness/codex_driver.go)、[codex_config.go](../../../../../../internal/agentharness/codex_config.go)、[codex_turn.go](../../../../../../internal/agentharness/codex_turn.go)、[claude_driver.go](../../../../../../internal/agentharness/claude_driver.go)、[claude_turn.go](../../../../../../internal/agentharness/claude_turn.go)、[agy_driver.go](../../../../../../internal/agentharness/agy_driver.go)、[agy_events.go](../../../../../../internal/agentharness/agy_events.go)、[agent_service.go](../../../../../../services/agent_service.go)、[agent_service_turns.go](../../../../../../services/agent_service_turns.go)、[agent_service_kb.go](../../../../../../services/agent_service_kb.go)。
  - React 前端与测试：[agent.ts](../../../../../../frontend/src/types/agent.ts)、[settings.ts](../../../../../../frontend/src/types/settings.ts)、[useAgentConfigActions.ts](../../../../../../frontend/src/state/useAgentConfigActions.ts)、[useAgentStore.ts](../../../../../../frontend/src/state/useAgentStore.ts)、[AgentModelPicker.tsx](../../../../../../frontend/src/components/ai/AgentModelPicker.tsx)、[AgentModelPopover.tsx](../../../../../../frontend/src/components/ai/AgentModelPopover.tsx)、[agentModelChoices.ts](../../../../../../frontend/src/components/ai/agentModelChoices.ts)、[AgentComposerBox.tsx](../../../../../../frontend/src/components/ai/AgentComposerBox.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[OmniAiSingleMailSection.tsx](../../../../../../frontend/src/components/ai/OmniAiSingleMailSection.tsx)、[LocalAgentEnginesCard.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEnginesCard.tsx)、[LocalAgentEngineRow.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEngineRow.tsx)、[agent-model-picker.css](../../../../../../frontend/src/styles/agent-model-picker.css)、[agent-model-switcher.spec.tsx](../../../../../../frontend/spec/agent-model-switcher.spec.tsx)、[drivers_test.go](../../../../../../internal/agentharness/drivers_test.go)。

## 实际改动

1. **三引擎实时模型自动探测与按工作空间持久化覆写**：
   - 在 `AppSettings` / `AppSettingsPatch` 新增 `agentCodexModel`、`agentClaudeModel`、`agentAgyModel`（空字符串表示跟随各 CLI 当前默认模型；非空通过 `ValidateAgentModelID` 严格拦截超长、控制字符及前导 `-` 命令行参数注入）；
   - **Codex (`codex app-server`)**：`Probe` 阶段调用 `model/list` JSON-RPC 分页拉取全部可见模型与默认模型；`RunTurn` 同时将所选模型注入 `thread/start`、`thread/resume` 与 `turn/start`（支持在既有会话中途无缝切换模型）；
   - **Claude Code (`claude`)**：`Probe` 阶段解析对应 HOME 下 `.claude/settings.json` 的 `model`、`env.ANTHROPIC_MODEL`、`modelPicker.options` 并合并内置 `sonnet` / `opus` / `haiku` 选项；`RunTurn` 自动注入 `--model <id>`；
   - **Antigravity (`agy`)**：`Probe` 阶段执行 `agy models` 解析模型 ID 与展示名列表；`RunTurn` 在 `session/new` 或 `session/load` 之后调用 `session/set_model` JSON-RPC 切换会话模型。
2. **侧栏输入舱与设置页可搜索模型选择器 UI**：
   - 新增支持 100+ 模型关键词检索、自定义模型 ID 回车直用与一键恢复「跟随 CLI 默认」的 `AgentModelPicker` 浮层组件（`Portal` 顶层定位 `z-index: 130` + `FadeScroll`），同时接入右侧协同侧栏输入盒底部栏与「设置 → AI」三引擎行；
   - 在 `OmniAiSingleMailSection` 顶部补充当前 BYOK 模型快捷胶囊，点击直达 AI 服务商与模型设置页。

## 验证结果

- `go test ./internal/config/... ./internal/agentharness/... ./services/...` 与 `vitest run spec/agent-model-switcher.spec.tsx`：全部通过。
- `task verify`：Wails 绑定、`gofmt`、Prettier、ESLint（0 error）、Node 测试、Vitest 全量测试套件、`go vet` 与 `go test ./...` 全部通过，所有手写源码文件均 `<= 200` 行。
- 未验证事项：无。
- 关联文档：[当前状态](../../../../plans/CURRENT.md)。

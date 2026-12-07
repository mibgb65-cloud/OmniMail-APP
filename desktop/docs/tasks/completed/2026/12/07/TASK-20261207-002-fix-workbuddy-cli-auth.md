# 修复 WorkBuddy / CodeBuddy 智能体登录态假阳性、对齐官方独立 CLI 安装引导与一键扫码登录闭环

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 43）
- 原始需求：用户切换到 WorkBuddy 智能体后，侧栏一直显示「本机登录已复用」并进入对话界面，但每次发送消息甚至键入 `/login` 都报错 `Authentication required. Please use /login command to sign in to your account` 与 `WorkBuddy / CodeBuddy 尚未登录或登录态已过期，请点击登录授权后重试`。
- 范围：
  - Go 后端：[types.go](../../../../../../internal/agentharness/types.go)、[codebuddy_driver.go](../../../../../../internal/agentharness/codebuddy_driver.go)、[codebuddy_paths.go](../../../../../../internal/agentharness/codebuddy_paths.go)、[codebuddy_acp.go](../../../../../../internal/agentharness/codebuddy_acp.go)、[codebuddy_turn.go](../../../../../../internal/agentharness/codebuddy_turn.go)、[model_discovery.go](../../../../../../internal/agentharness/model_discovery.go)、[agent_kb_path.go](../../../../../../internal/config/agent_kb_path.go)、[agent_service.go](../../../../../../services/agent_service.go)、[drivers_test.go](../../../../../../internal/agentharness/drivers_test.go)、[mock_subprocs_test.go](../../../../../../internal/agentharness/mock_subprocs_test.go)。
  - React 前端与国际化：[agent.ts](../../../../../../frontend/src/types/agent.ts)、[agentApi.ts](../../../../../../frontend/src/services/agentApi.ts)、[agentMockData.ts](../../../../../../frontend/src/services/agentMockData.ts)、[AgentSetupGuideCard.tsx](../../../../../../frontend/src/components/ai/AgentSetupGuideCard.tsx)、[LocalAgentEngineRow.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEngineRow.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[useAgentStore.ts](../../../../../../frontend/src/state/useAgentStore.ts)、[useAgentTurnStreamEvents.ts](../../../../../../frontend/src/state/useAgentTurnStreamEvents.ts)、[agentCopilot.ts (zh)](../../../../../../frontend/src/i18n/zh/agentCopilot.ts)、[agentCopilot.ts (en)](../../../../../../frontend/src/i18n/en/agentCopilot.ts)、[sidebar-dual-tab-workbuddy.spec.tsx](../../../../../../frontend/spec/sidebar-dual-tab-workbuddy.spec.tsx)。

## 实际改动

1. **移除桌面端内部精简包回退并支持一键托管安装官方 CLI**：
   - WorkBuddy 桌面端内置的 `app.asar.unpacked/cli` 仅含宿主精简包 `codebuddy-lite-wb.mjs`（凭据 `workbuddy-desktop.info` 受桌面端宿主键保护，且不含 `AcpAgent` 与外部 CLI 登录能力）；
   - `codebuddy_paths.go` 改为严格解析官方独立 `@tencent-ai/codebuddy-code`（系统 `PATH`、全局 npm 目录或 `~/.omnimail/agent-runtimes/codebuddy`），并在本机具备 Node/npm（含复用 WorkBuddy 自带 Node 运行时）时标记 `CanAutoInstall: true`，支持点击「一键安装并扫码授权」自动完成托管安装与微信/腾讯云扫码登录。
2. **真实 ACP `session/new` 鉴权探测 + `_codebuddy.ai/authUrl` 扫码等待闭环**：
   - `Probe` 改为通过 `codebuddy --acp --strict-mcp-config` 执行 `initialize` + `session/new` 校验真实登录态，彻底消除 `workbuddy-desktop.info` 造成的未登录假阳性；
   - `StartLogin` 监听 `_codebuddy.ai/authUrl`（可信 `https://` 域名白名单校验）拉起浏览器扫码，且 `AgentService.StartEngineLogin` 等待授权完成后再返回，前端立即刷新进入对话态；
   - 过滤未登录原始英文报错文本（避免重复气泡），拦截聊天框键入 `/login` 直接触发浏览器登录，并在运行期登录过期时自动重探测切回授权引导卡片。
3. **对齐官方 CLI 真实模型 ID**：
   - 默认智能路由模型对齐为 `auto`（兼容 `deepseek-v3-2-volc`、`glm-5.1`、`glm-5.0-turbo`、`glm-5v-turbo`、`kimi-k2.5`、`minimax-m2.7`、`hy4-preview`、`hy3`）。

## 验证结果

- `task verify`：全量门禁通过，全部修改与新增手写源码文件均 `<= 200` 行。
- 未验证事项：无。
- 关联文档：[当前状态](../../../../../plans/CURRENT.md)。

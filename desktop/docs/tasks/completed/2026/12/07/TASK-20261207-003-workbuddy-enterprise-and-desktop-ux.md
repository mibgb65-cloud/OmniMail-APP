# 完善 WorkBuddy 企业版（企微/专属域名私有化/iOA/国际版）全模式登录支持与本机桌面端识别引导优化

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 44）
- 原始需求：
  1. 用户反馈本机已安装 WorkBuddy 桌面端时，显示「未检测到 WorkBuddy / CodeBuddy」容易产生误解；
  2. 用户要求无论普通版还是办公企业版（企微/腾讯云企业版、专属域名/私有化部署版、腾讯 iOA 版、海外国际版）均统一兼容并优化到位。
- 范围：
  - Go 配置与校验：[types.go](../../../../../../internal/config/types.go)、[defaults.go](../../../../../../internal/config/defaults.go)、[agent_settings.go](../../../../../../internal/config/agent_settings.go)、[agent_codebuddy.go](../../../../../../internal/config/agent_codebuddy.go)、[agent_settings_test.go](../../../../../../internal/config/agent_settings_test.go)。
  - Go 智能体驱动：[types.go](../../../../../../internal/agentharness/types.go)、[codebuddy_paths.go](../../../../../../internal/agentharness/codebuddy_paths.go)、[codebuddy_env.go](../../../../../../internal/agentharness/codebuddy_env.go)、[codebuddy_acp.go](../../../../../../internal/agentharness/codebuddy_acp.go)、[codebuddy_driver.go](../../../../../../internal/agentharness/codebuddy_driver.go)、[codebuddy_turn.go](../../../../../../internal/agentharness/codebuddy_turn.go)、[model_discovery.go](../../../../../../internal/agentharness/model_discovery.go)、[codebuddy_enterprise_test.go](../../../../../../internal/agentharness/codebuddy_enterprise_test.go)、[mock_subprocs_test.go](../../../../../../internal/agentharness/mock_subprocs_test.go)。
  - React 前端与国际化：[settings.ts](../../../../../../frontend/src/types/settings.ts)、[agent.ts](../../../../../../frontend/src/types/agent.ts)、[settingsDefaults.ts](../../../../../../frontend/src/data/settingsDefaults.ts)、[settingsMapper.ts](../../../../../../frontend/src/services/settingsMapper.ts)、[agentApi.ts](../../../../../../frontend/src/services/agentApi.ts)、[useAgentConfigActions.ts](../../../../../../frontend/src/state/useAgentConfigActions.ts)、[WorkBuddyAuthFields.tsx](../../../../../../frontend/src/components/ai/WorkBuddyAuthFields.tsx)、[AgentSetupGuideCard.tsx](../../../../../../frontend/src/components/ai/AgentSetupGuideCard.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[LocalAgentEnginesCard.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEnginesCard.tsx)、[LocalAgentEngineRow.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEngineRow.tsx)、[agentCopilot.ts (zh)](../../../../../../frontend/src/i18n/zh/agentCopilot.ts)、[agentCopilot.ts (en)](../../../../../../frontend/src/i18n/en/agentCopilot.ts)、[workbuddy-enterprise-auth.spec.tsx](../../../../../../frontend/spec/workbuddy-enterprise-auth.spec.tsx)。

## 实际改动

1. **四类认证环境与企业专属域名持久化及安全校验**：
   - `AppSettings` 新增 `agentCodebuddyAuthMode`（`internal` 国内微信/企微/腾讯云企业版 | `selfhosted` 企业专属域名/私有化部署 | `ioa` 腾讯办公网 iOA | `external` 国际版）与 `agentCodebuddyEndpoint`；
   - `NormalizeCodebuddyEndpoint` 支持裸域名自动补全 `https://`，严格拦截非 HTTPS、内嵌账密、查询串与控制字符。
2. **全链路 `--settings` + `CODEBUDDY_INTERNET_ENVIRONMENT` 透传与企业 SSO 放行**：
   - `Probe`、`StartLogin`、`RunTurn` 统一按当前工作空间注入对应环境变量与 `0600` 临时 `enterpriseEndpoint` 配置文件（退出即销毁），并在企业专属域名模式下放行企业自建 OIDC/SAML/CAS、企微、飞书或钉钉非回环 `https://` 授权跳转；
   - 补齐企业云托管与私有化常见模型预设（`hunyuan-2.0-instruct`、`codewise-chat`），默认 `auto` 不强制透传 CLI 参数以兼容私有化默认模型。
3. **本机 WorkBuddy 桌面端识别引导优化与随时切换账号**：
   - 新增 `desktopDetected` 探测：当本机已安装 WorkBuddy 桌面端但尚未安装独立 CLI 组件时，展示「已检测到本机 WorkBuddy · 需启用协同组件」与「待启用组件」徽章；
   - 侧栏引导卡与「设置 → AI」WorkBuddy 行均内嵌紧凑 `WorkBuddyAuthFields`（自定义下拉 + 条件展开企业域名输入框 + 点击登录前自动落盘防丢）及已登录态「切换账号」按钮。

## 验证结果

- `task verify`：全量门禁通过，全部修改与新增手写源码文件均 `<= 200` 行。
- 未验证事项：无。
- 关联文档：[当前状态](../../../../../plans/CURRENT.md)。

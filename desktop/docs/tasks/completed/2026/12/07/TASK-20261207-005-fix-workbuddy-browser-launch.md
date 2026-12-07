# 修复 WorkBuddy 登录点击后未弹出浏览器且按钮无限挂起问题，补齐超时自动重试、手动打开/复制链接与取消闭环

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 45）
- 原始需求：用户安装 `v0.0.2-alpha.44` 后点击 WorkBuddy「一键登录授权」，按钮一直停在「等待浏览器完成登录…」，系统浏览器未弹出且无法取消。
- 范围：
  - Go 后端：[desktop_extras.go](../../../../../../desktop_extras.go)、[agent_events.go](../../../../../../internal/events/agent_events.go)、[codebuddy_paths.go](../../../../../../internal/agentharness/codebuddy_paths.go)、[codebuddy_bootstrap.go](../../../../../../internal/agentharness/codebuddy_bootstrap.go)、[codebuddy_acp.go](../../../../../../internal/agentharness/codebuddy_acp.go)、[codebuddy_login_flow.go](../../../../../../internal/agentharness/codebuddy_login_flow.go)、[sandbox.go](../../../../../../internal/agentharness/sandbox.go)、[login_helpers.go](../../../../../../internal/agentharness/login_helpers.go)、[codebuddy_enterprise_test.go](../../../../../../internal/agentharness/codebuddy_enterprise_test.go)、[agent_service.go](../../../../../../services/agent_service.go)、[agent_service_login.go](../../../../../../services/agent_service_login.go)。
  - React 前端与国际化：[agentApi.ts](../../../../../../frontend/src/services/agentApi.ts)、[agentEventDispatch.ts](../../../../../../frontend/src/state/agentEventDispatch.ts)、[useAgentLoginState.ts](../../../../../../frontend/src/state/useAgentLoginState.ts)、[useAgentConfigActions.ts](../../../../../../frontend/src/state/useAgentConfigActions.ts)、[AgentLoginPendingActions.tsx](../../../../../../frontend/src/components/ai/AgentLoginPendingActions.tsx)、[AgentSetupGuideCard.tsx](../../../../../../frontend/src/components/ai/AgentSetupGuideCard.tsx)、[AgentCopilotPane.tsx](../../../../../../frontend/src/components/ai/AgentCopilotPane.tsx)、[LocalAgentEngineRow.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEngineRow.tsx)、[LocalAgentEnginesCard.tsx](../../../../../../frontend/src/components/settings/ai/LocalAgentEnginesCard.tsx)、[agentCopilot.ts (zh)](../../../../../../frontend/src/i18n/zh/agentCopilot.ts)、[agentCopilot.ts (en)](../../../../../../frontend/src/i18n/en/agentCopilot.ts)、[workbuddy-login-fallback.spec.tsx](../../../../../../frontend/spec/workbuddy-login-fallback.spec.tsx)。

## 根因定位

1. **CLI 首屏缓存刷新竞态与 `AcpAgent.authenticate` 吞错挂起**：`@tencent-ai/codebuddy-code` `2.189.0` 在 `ACP Agent.initialize()` 返回约 150ms 后才完成 `ProductManager` 本地存储缓存刷新；若在 `initialize()` 后立即发送 `authenticate` 且本地存储残留不可达网关缓存或瞬时网络异常，`AuthenticationManager.signIn()` 内部捕获并吞掉异常，既不返回 JSON-RPC 错误，也不下发 `_codebuddy.ai/authUrl`，导致进程常驻且 `StartEngineLogin` 永久阻塞。
2. **Windows `nvm\.nodejs\codebuddy.exe` 多级垫片链与 Node 版本切换风险**：`exec.LookPath` 优先命中的 `nvm\proxy.exe` 会再派生 `cmd.exe /c codebuddy.cmd` → `node.exe`（异常退出时子进程易持续持有管道句柄），且切换 `nvm-desktop` 当前 Node 版本后易出现垫片找不到全局包的报错。
3. **缺少取消入口与手动打开/复制授权链接兜底**：原登录等待态未暴露「取消」按钮，也未在后台已拿到授权 URL 但系统拦截前台焦点时提供「手动打开登录页 / 复制登录链接」快捷操作。

## 实际改动

1. **直连 Node + 入口脚本解析（绕过 `nvm\proxy.exe` 与 `cmd.exe`）**：
   - `resolveStandaloneCodeBuddyCLI` 优先扫描托管目录、`%LOCALAPPDATA%\Author Software\nvm\installs\<ver>\` 与全局 npm 目录，直接以 `<node.exe>\x00<.../bin/codebuddy>` 启动单进程 Node CLI。
2. **两阶段超时（12s 取链接自动重试 1 次 + 5m 扫码上限）与原生浏览器兜底**：
   - 新增 `codebuddy_login_flow.go` 异步帧通道读取：12 秒内未收到 `_codebuddy.ai/authUrl` 立即回收子进程并自动重试 1 次（消除首屏缓存刷新竞态），仍未收到则立即返回清晰的中文诊断错误；
   - 新增 `agent_service_login.go`：新一轮登录前自动清理同引擎旧登录进程；收到 `authUrl` 时同步向前端广播 `omnimail:agent:login-url` 事件，并在 `app.Browser.OpenURL` 失败时回退系统原生命令（`rundll32 url.dll,FileProtocolHandler` / `open` / `xdg-open`）拉起浏览器；`CancelEngineLogin` 支持按 `loginId` 或引擎名即时中断。
3. **前端取消按钮 + 手动打开/复制登录链接条**：
   - 侧栏引导卡与「设置 → AI」引擎行在等待登录期间展示「取消」按钮，并在收到 `omnimail:agent:login-url` 后展示「手动打开登录页」与「复制登录链接」兜底操作。

## 验证结果

- 新增 Go 超时挂起防护单测（`MOCK_CBC_HANG_AUTH`）与前端登录取消/手动打开链接单测（`workbuddy-login-fallback.spec.tsx`）均通过。
- `task verify` 全量通过，全部修改与新增手写源码文件严格控制在 `<= 200` 行以内。

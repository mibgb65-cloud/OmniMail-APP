# 顶栏控件减负精简与 Codex MCP 配置兼容性修复

- 状态：Completed（实现提交 $sha，已通过全量门禁验证，提 PR 合入 `dev` 并同步构建 Alpha 35）
- 原始需求：用户实机安装 Alpha 34 后反馈 52px 顶栏（TopBar）堆叠元素过多导致同步状态被挤压并存在功能入口重复，确认移除顶栏左侧 `MCP 临时会话已连接` 胶囊、将右侧 `智能体 · <Engine> Ctrl+J` 缩为紧凑图标按钮（引擎名与快捷键放入悬浮提示）、并将顶栏「简体中文 / English」下拉缩为紧凑地球图标按钮保留一键中英切换；同时排查修复实机截图中 Codex 未能读取当前选中邮件的问题。
- 范围：
  - 前端顶栏与样式：[TopBar.tsx](../../../../../../frontend/src/components/shell/TopBar.tsx)、[TopBarAgentControls.tsx](../../../../../../frontend/src/components/shell/TopBarAgentControls.tsx)、[agent-copilot.css](../../../../../../frontend/src/styles/agent-copilot.css)、[topbar-update.css](../../../../../../frontend/src/styles/topbar-update.css)、[platform-topbar.spec.tsx](../../../../../../frontend/spec/platform-topbar.spec.tsx)。
  - 本地智能体 MCP 连接增强：[codex_driver.go](../../../../../../internal/agentharness/codex_driver.go)、[codex_events.go](../../../../../../internal/agentharness/codex_events.go)、[codex_turn.go](../../../../../../internal/agentharness/codex_turn.go)、[jsonrpc_stdio.go](../../../../../../internal/agentharness/jsonrpc_stdio.go)、[sandbox.go](../../../../../../internal/agentharness/sandbox.go)、[drivers_test.go](../../../../../../internal/agentharness/drivers_test.go)。

## 实际改动

1. **顶栏横向密度减负**：
   - 从 `TopBar` 左侧移除冗余的 `TopBarMcpLiveChip`（`MCP 临时会话已连接 · <Engine>`），完整释放同步状态胶囊与中央搜索框宽度；
   - 将右侧 `TopBarAgentToggle` 收窄为与设置齿轮等高的 `32×32` 紧凑图标按钮（会话活跃时展示右上角微绿点，侧栏展开时点亮紫色激活态，引擎名与 `Ctrl+J / ⌘J` 收纳进悬浮 `Tooltip`）；
   - 将顶栏语言切换按钮收窄为 `32×32` 紧凑地球图标按钮，悬浮提示展示目标切换语言，保留一键中英切换。
2. **修复实机 Codex MCP 握手与首轮工具发现**：
   - 实测定位 `codex-cli 0.173+` 将 `-c mcp_servers={omnimail=...}` 解析或合并异常，且 `mcpServerStatus` 在 `initialized` 后异步连接 MCP Server（若立即调用 `turn/start` 首轮尚未挂载 `omnimail` 工具）；
   - `codexTurnArgs` 改为标准点分键 `-c mcp_servers.omnimail.url=...` 与 `-c mcp_servers.omnimail.bearer_token_env_var=...`，`codexEnsureThread` 使用符合 `ThreadStartParams` 规范的 `config` 字段，并在 `RunTurn` 初始化后同步调用 `mcpServerStatus/list` 等待工具就绪；
   - `BuildSanitizedEnv` 强制将 `127.0.0.1,localhost,::1` 注入 `NO_PROXY` / `no_proxy` 防外部代理劫持回环请求，并将 `stdioRPC` 单行缓冲上限提升至 `8 MiB` 以兼容含多组全局 MCP Schema 的响应帧；系统指令补充读取当前选中邮件优先调用 `get_workspace_context` + `get_message`。

## 实际验证

- `task verify` 全链路格式化、ESLint、TypeScript、前后端单测与构建零错误通过；全部改动手写文件严格 `<= 200` 行。
- **未验证事项**：待用户安装最新 Alpha 35 后实机视觉复核顶栏布局并在 Codex 侧栏复测当前选中邮件问答。

关联：[ADR-004](../../../../../decisions/ADR-004-multi-agent-copilot-mcp.md) · [产品范围](../../../../../product/PRD.md) · [架构概览](../../../../../architecture/OVERVIEW.md)

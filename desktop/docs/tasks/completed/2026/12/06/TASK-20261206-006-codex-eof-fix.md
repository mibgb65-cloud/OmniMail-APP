# 修复智能体协同 Codex 启动报 EOF（`invalid transport in mcp_servers.<ext>`）与错误诊断透传

- 状态：Completed（已通过全量门禁验证与本机真实 `codex.exe` 端到端冒烟验证，合入 `dev` 并构建 Alpha 40）
- 原始需求：用户安装 Alpha 39 后在右侧「智能体协同」（Codex）点击「总结当前邮件」报错 `执行未完成：EOF`。
- 范围：
  - Go 后端与单测：[codex_config.go](../../../../../../internal/agentharness/codex_config.go)、[codex_turn.go](../../../../../../internal/agentharness/codex_turn.go)、[codex_events.go](../../../../../../internal/agentharness/codex_events.go)、[agy_turn.go](../../../../../../internal/agentharness/agy_turn.go)、[claude_turn.go](../../../../../../internal/agentharness/claude_turn.go)、[jsonrpc_stdio.go](../../../../../../internal/agentharness/jsonrpc_stdio.go)、[login_helpers.go](../../../../../../internal/agentharness/login_helpers.go)、[drivers_test.go](../../../../../../internal/agentharness/drivers_test.go)。

## 实际改动

1. **根因修复（消除 `Error: invalid transport in mcp_servers.<ext>` 启动即退）**：
   - 在 Codex `v0.173.0+` 中，命令行 `-c mcp_servers.<name>.enabled=false` 及 `thread/start` `config.mcp_servers.<name>={"enabled": false}` 会在合并 `config.toml` 前先做独立反序列化，因缺失 `url` / `command` 传输字段导致 `codex.exe` 启动瞬间向 `stderr` 打印 `Error: invalid transport` 并退出（退出码 1）；
   - 将 `codexTurnArgs` 改为单条内联 TOML 表 `-c mcp_servers={omnimail={url="...",bearer_token_env_var="...",default_tools_approval_mode="auto"}}`，`codexEnsureThread` 的 `config.mcp_servers` 同步仅声明 `omnimail`，并移除启动线程前多余的全局 `mcpServerStatus/list` 调用（避免唤醒本机无关外部 MCP 服务）。
2. **子进程 `stderr` 与 JSON-RPC 错误脱敏透传（彻底告别裸露 `EOF`）**：
   - 在 `login_helpers.go` 新增 4KB 上限的 `limitedDiagBuf` 与 `wrapSubprocessError`（自动抹除临时 Bearer Token 并过滤非致命 WebSocket 重试噪音），接入 Codex / Claude Code / Antigravity 三引擎 `RunTurn`；
   - 在 `jsonrpc_stdio.go` 与 `codex_events.go` 解析并透传 JSON-RPC `error.message` 及 `turn/completed` `status=="failed"` 的具体失败原因。

## 验证结果

- 本机真实 `codex.exe (v0.173.0)` + `gpt-6.2-sol(OpenAI)` + 本地回环 HTTP MCP 端到端冒烟验证：成功调用 `get_workspace_context` 并流式返回「邮件通知你，Apple 账户审核已完成，现在可以重新尝试购买。」。
- `task verify`：全绿通过，全部手写源码文件均 `<= 200` 行。
- 未验证事项：无。
- 关联文档：[当前状态](../../../../plans/CURRENT.md)。

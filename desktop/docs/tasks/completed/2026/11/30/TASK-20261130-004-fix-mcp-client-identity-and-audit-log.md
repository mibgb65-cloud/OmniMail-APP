# TASK-20261130-004：修复 MCP 客户端真实身份识别（DeepSeek Harness 等）与工具调用审计记录

- **状态**：`Completed`
- **日期**：`2026-11-30`
- **分支**：`feat/local-http-mcp-server`（提交 `cd808b1`）
- **验证**：`task verify` 全绿（161 项 Node 测试 + 9 个 Vitest 套件共 21 项用例 + Go 全包通过）

## 1. 问题根因

1. **忽略 MCP `initialize` 协议握手上报的真实 `clientInfo` 身份**：`protocol.go` 处理 `initialize` 时仅解析了 `protocolVersion`，丢弃了客户端上报的 `params.clientInfo.name` / `version`（及 `User-Agent` 兜底），导致用户使用 **DeepSeek Harness** 接入此前默认命名为 `Claude Code` 的密钥时，`已授权客户端` 与 `最近调用审计` 始终硬编码记录静态密钥名 `Claude Code`。
2. **预设列表缺少 `DeepSeek Harness` 且未持久化实测接入客户端**：`mcp_clients` 无 `detected_client` 字段，预设列表无 `DeepSeek Harness`。
3. **检索类工具审计摘要缺失查询条件**：`search_messages` / `search_contacts` 仅记录返回封数（如 `检索邮件元数据（返回 10 封）`），无法区分搜了 `is:unread` 还是搜了 `验证码` 及打码封数。
4. **审计状态列与筛选胶囊计数口径不一致**：`McpAuditLogCard` 对已结单的 `pending_approval` 行右侧误显示绿色 `已放行`；顶部 `守卫/脱敏` 筛选胶囊读取 `hardBlockedTodayCount`（仅含 `blocked_sensitive` 显示 `0`），但点击筛选时包含 `redacted` 记录导致计数与列表不符。

## 2. 实际改动摘要

- **SQLite v9 迁移与真实客户端身份持久化**（`mcp_migration.go`、`db.go`、`peer_identity.go`、`guard.go`、`protocol.go`）：新增幂等 v9 迁移 `ALTER TABLE mcp_clients ADD COLUMN detected_client TEXT NOT NULL DEFAULT ''`；`initialize` 解析 `params.clientInfo.name` / `version`（并在无握手会话时提取非通用 `User-Agent` 兜底），同步写入内存会话映射与 SQLite `detected_client`，记录 `initialize` 握手审计并广播状态更新。当密钥名称为未改动的默认预设名（如 `Claude Code`）时，审计日志与发信审批单直接采用实测客户端名（如 `deepseek-harness`）；若用户填写了自定义备注名则记录为 `实测客户端 · 备注名`。
- **新增 DeepSeek Harness 预设与增强工具审计摘要**（`store.go`、`tools_read.go`、`tools.go`、`mcpSnippets.ts`、`McpKeyEditorDialog.tsx`、`McpCreatedKeyView.tsx`）：前后端预设与一键 JSON 片段新增 `deepseek`（`DeepSeek Harness`）；`search_messages` 与 `search_contacts` 在审计摘要中记录经 OTP 脱敏截断后的查询词与打码计数（如 `检索邮件「验证码」· 返回 10 封（1 封摘要已脱敏）`），并兼容 `account_id` / `page_size` / `limit` / `thread_id` / `mail_id` 等参数别名。
- **授权卡片与审计列表一致性修复**（`McpClientsCard.tsx`、`McpAuditLogCard.tsx`、`McpSettingsTab.tsx`、`store_audit.go`）：`McpClientsCard` 自动将实测接入客户端主显并附原密钥备注提示；`ServerStatusDTO` 新增 `guardedTodayCount` 对齐 `守卫/脱敏` 筛选胶囊计数；`McpAuditLogCard` 精确区分 `握手` / `已结单` / `已脱敏放行` / `已阻止` / `已放行`；`McpSettingsTab` 挂载时主动刷新。

## 3. 验证结果

- `task verify` 全绿：Wails 绑定重生成、`format:check`、`frontend:lint`、`frontend:build`、`frontend:test`（161 项 Node 测试 + 9 个 Vitest 套件共 21 项测试全部通过）、`go:vet`、`go:test`、`go:build`，全部手写文件 `<= 200` 行。
- 专项单测：`TestMcpMigrationV8UpgradeIdempotentAndCascade`（含 v8 + v9 幂等校验）与 `TestStreamableHTTPProtocolSensitiveGuardAndApprovalFlow`（新增 `Claude Code` 默认密钥接入 `deepseek-harness` 时的 `DetectedClient` 与审计 `ClientName` 断言）全部通过。

## 4. 关联文档

- [当前状态](../../../../../plans/CURRENT.md)
- [MCP 弹窗排版修复记录](TASK-20261130-003-fix-mcp-modal-and-settings-ui.md)

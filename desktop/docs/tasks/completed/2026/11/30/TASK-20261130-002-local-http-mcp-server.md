# TASK-20261130-002：实现本地 HTTP MCP 服务与 Agent 授权闭环

- **状态**：`Completed`
- **日期**：`2026-11-30`
- **分支**：`feat/local-http-mcp-server`（基于 `dev` `752588b`）
- **实现提交**：`92b5d87`（`feat(mcp): 实现本地 Streamable HTTP MCP 服务与 Agent 发信审批闭环`）
- **验证**：`task verify` 全绿（161 项 Node 测试 + 8 个 Vitest 测试套件共 19 项用例 + Go 全部 23 个包编译与单测通过），并完成 `v0.0.2-alpha.14` 本地 Windows 安装包构建与签名校验

## 1. 背景与目标

为 OmniMail 桌面端内置纯 Go 标准库 `net/http`（零 CGO）的本地 **Streamable HTTP MCP Server**，替代外部 `himalaya` CLI，让本机外部 Agent（Claude Code、Codex、Cursor、OpenClaw 等）在空间隔离与最小权限守卫下安全复用 OmniMail 已接入的 OAuth2 / IMAP / SMTP / Outlook Graph 收发能力、本地 FTS5 检索与敏感邮件分级守卫，闭环查信、拟草稿、桌面唤起写信窗及发信三态审批。

## 2. 实际改动摘要

- **SQLite v8 迁移与配置 / 错误码 / 事件扩展**
  - 新增 `desktop/internal/storage/mcp_migration.go` 并在 `db.go` 追加 version `8` 迁移 `migrateMcpTables`，幂等创建 `mcp_clients`、`mcp_send_approvals`（含外键 `ON DELETE CASCADE` 与 `idx_mcp_approvals_state_exp`）、`mcp_audit_logs`（含 `idx_mcp_audit_created` 与 500 条滚动上限）。
  - `config` 新增空间级 `mcpEnabled`（默认 `false`）、`mcpPort`（默认 `42891`，`1024~65535`）、`mcpPaused`（默认 `false`）；`apperr` 新增 11 个 `ERR_MCP_*` 错误码；`events` 新增 `omnimail:mcp:status-changed`、`omnimail:mcp:approval-updated`、`omnimail:mcp:audit-appended`、`omnimail:mcp:open-draft`。
  - `outbox` 新增 `MinUndoSeconds`，保证 MCP 发信在空间撤销窗口设为 `5s` 时仍强制保留不少于 `10s` 的撤销缓冲。
- **本地 HTTP MCP 核心包 `desktop/internal/mcpserver/` 与 Wails `McpService`**
  - `guard.go` / `server.go`：强制仅绑定 `127.0.0.1:<port>`，严格校验 `Host` 与 `Origin` 头防 DNS Rebinding，限制单请求体 `1 MiB`；以 `subtle.ConstantTimeCompare` 校验空间绑定的 `SHA-256` 密钥哈希，在空间非活跃（`409`）、PIN 锁屏（`423`）或紧急暂停（`503`）时立即拒绝，并在会话关闭时无锁重入安全停服。
  - `protocol.go` / `tools*.go`：实现 MCP Streamable HTTP（`POST /mcp`、`DELETE /mcp`，兼容 `2025-03-26` 与 `2024-11-05`）及 14 个 V1 工具（`list_accounts`、`list_folders`、`search_messages`、`get_thread`、`search_contacts`、`create_draft`、`update_draft`、`list_drafts`、`get_draft`、`delete_draft`、`open_draft_in_app`、`send_draft`、`get_outbox_status`、`cancel_outbox_job`），严格排除 `MuseMail` 内存会话与本地路径挂附件，仅输出净化纯文本并执行 `ClassifySensitiveMail` 与 `RedactOTPValues`。
  - 新增 `desktop/services/mcp_service.go` 与 `desktop/mcp_runtime.go`，在 `desktop/main.go` 注册第 12 个 Wails Service 并接入窗口唤醒与无正文隐私系统通知。
- **React 19 + TS 前端设置页、密钥弹窗、右下角审批卡与双语样式**
  - 在 `"translation"` 与 `"privacy"` 之间新增 `"mcp"` 设置页（`McpSettingsTab`、`McpHeaderControls`、`McpStatusCard`、`McpClientsCard`、`McpAuditLogCard`）及两步式 `McpKeyModal`（支持 Claude Code / Codex / Cursor / 通用 HTTP 四类 JSON 片段一键复制与一次性明文 Token 展示）。
  - 新增右下角非模态 `McpSendApprovalDock`（支持 `1 / N` 多条切换、10 分钟实时倒计时、「拒绝」「在写信窗编辑」「批准并入队发送」及 `240ms` / `180ms` / `prefers-reduced-motion: 120ms` 动效），补齐 `zh-CN` / `en-US` 双语词条。
- **测试与文档**
  - 新增 `mcp_migration_test.go`、`guard_test.go`、`tools_test.go`、`mcpApi.test.ts`、`McpSendApprovalDock.test.tsx`，同步更新 `PRD.md`、`OVERVIEW.md`、`CURRENT.md` 与 `TESTING.md`。所有手写前后端与样式文件均严格控制在 `<= 200` 行。

## 3. 验证结果

- `task verify` 全绿：`setup` → `bindings`（12 Services / 161 Methods / 115 Models）→ `format:check` → `frontend:lint` → `frontend:build` → `frontend:test`（161 项 Node 测试 + 8 个 Vitest 测试文件共 19 项用例全部通过）→ `go:vet` → `go:test`（`omnimail` 及全部子包通过）→ `go:build`。
- 专项单测：`go test -count=1 -v ./internal/storage`（含 `TestMcpMigrationV8UpgradeIdempotentAndCascade`）与 `go test -count=1 -v ./internal/mcpserver`（含 `TestGuardLoopbackHostOriginTokenLockAndPause`、`TestStreamableHTTPProtocolSensitiveGuardAndApprovalFlow`）均通过。
- 本地 Windows Alpha 安装包构建：`task package:windows:alpha VERSION=v0.0.2-alpha.14` 成功生成 `dist/release/v0.0.2-alpha.14/OmniMail-windows-Setup-v0.0.2.alpha.14.exe`（`7,944,592` 字节 / `7.58 MB`，PE `0.0.2.14`，产品版本 `v0.0.2-alpha.14`）与 `SHA256SUMS.txt`（SHA-256：`ab570d2e86f4e8529f29b3f765c500c9966292867b755784c24e2a8c1cf44410`，独立复算一致），主程序与安装包均已签入 `CN=OmniMail`（`9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）及 DigiCert 时间戳。
- 未验证事项：尚未在本机执行安装包覆盖安装或启动真实桌面 GUI 进程，外部真实 Claude Code / Cursor 客户端连入桌面窗口的手工联调留待本地更新安装后实测。

## 4. 关联文档

- [产品范围](../../../../../product/PRD.md)
- [架构概览](../../../../../architecture/OVERVIEW.md)
- [当前状态](../../../../../plans/CURRENT.md)
- [测试与质量门](../../../../../development/TESTING.md)

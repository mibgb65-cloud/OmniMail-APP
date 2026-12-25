# 桌面端 MCP 业务功能与重要设置补齐及防幻觉说明增强

- **状态**：Completed
- **日期**：2026-12-20
- **端**：desktop（桌面端）

## 原始需求

检查平台现有功能和重要业务功能设置是否已提供 MCP 工具给智能体使用；补齐缺失的高频业务能力与重要业务设置接口，同时完善 MCP 使用方式与参数说明，降低模型幻觉调用。

## 实际改动

### 1. 补齐 `read_business_data` 只读业务资料（新增 6 类资源 + 扩展 `preferences`）
- `desktop/internal/mcpserver/business_mail_catalog.go`、`business_operations_catalog.go`、`business_access.go`、`business_enterprise.go`、`tools_business.go`：
  - 新增 `imap_folders`（需 `read_folders`，返回真实 `imap:...` `folderId` 与目录树属性）、`reply_reminders`（需 `read_meta`）、`smart_filing`（需 `read_folders`）、`automations`（需 `read_business`，返回任务 `id` 与 `revision`）、`automation_runs`（需 `read_business`）、`enterprise_contacts`（需 `read_contacts`，适配 `WITHOUT ROWID` 的 263 企业通讯录偏移分页）。
  - 扩展 `preferences` 只读业务设置摘要（含外观/列表/写信/通知/同步/AI 偏好/翻译/验证码/安全开关及 `knowledgeDirBound` 布尔标志，不暴露本机绝对路径或密钥）。

### 2. 补齐 9 个业务操作与重要业务设置 MCP 工具（新增 2 项权限，共 16 项权限、42 个工具）
- **新增权限**（`types.go`、`key_policy.go`、`tool_routes.go`、`agent_catalog.go`）：
  - `manage_mail`（邮箱级授权）：`update_messages`（1–50 封批量标已读/标星/归档移动/贴标/推迟，严禁永久删除，支持后台自动化并经 `SetSyncTrigger` 触发 IMAP 同步与 `MailDelta`）、`set_reply_reminder`（设置 1–365 天或传 0 取消未回复提醒，支持后台自动化）。
  - `manage_settings`（工作空间级授权，须 `AllAccounts=true`，后台自动化禁调）：`upsert_inbox_rule`（支持 `dryRun=true` 预览与严格动作白名单）、`upsert_label`、`upsert_contact`（不含删除/拉黑）、`configure_auto_reply`（休假自动回复）、`configure_smart_filing`（支持 `previewOnly=true`）、`update_business_preferences`（17 项非安全类业务偏好严格白名单，严禁未知或安全/凭据/代理/MCP 字段）。
- **现有 `write_calendar` 权限补齐**：`set_calendar_completed`（标记本地日程/待办已完成或恢复未完成，支持后台自动化）。
- 同步在 `desktop/mcp_runtime.go` 与 `desktop/main.go` 注入 `syncTrigger` 回调，使邮件整理操作即时刷新未读并唤醒同步。

### 3. 防幻觉调用加固（协议、Schema、提示词与手册）
- **MCP `initialize.instructions`**：新增 `protocol_instructions.go` 并在 `protocol.go` 握手响应返回按当前客户端可见工具动态生成的调用规范（ID 来源表、前置发现顺序、分页/续读、不可信数据隔离与审批/预览规则）。
- **全量 42 工具 Schema 加固**（`tool_schema_helpers.go`、`tool_schemas.go`、`tool_schemas_agent.go`、`tool_schemas_business.go`、`tool_schemas_workspace_reads.go`、`tool_schemas_manage.go`、`tools_automation.go`、`tools_run_automation.go`）：统一添加 `additionalProperties: false`、精确 `enum`、`minimum`/`maximum`、`minItems`/`maxItems`、条件必填说明；`read_business_data.resource` 按客户端实际权限动态注入 `enum`。
- **修复既有提示词幻觉**：修正 `desktop/internal/agentharness/sandbox.go` 第 24 行指向未接入的 `read_automations`/`configure_automation` 的问题，改为已注册的 `read_business_data(resource="automations")` 与 `propose_automation`，并补充新工具防幻觉指引；同步升级 `desktop/internal/mcpbridge/marketplace.go` 的 Codex 插件 `SKILL.md`。
- **前端与文档同步**：更新 `types/mcp.ts`、`mcpPermissions.ts`、`agentMcpApi.ts`、`catalogGroups.ts`、`mcpMockCatalog.ts`、`i18n/{zh,en}/{mcp,agentTools,access}.ts`；新增完整参考手册 `desktop/docs/development/MCP_TOOLS_REFERENCE.md` 并同步 `LOCAL_INTEGRATIONS.md` 与 `PRD.md`。

## 验证结果

- **行数与链接**：本次新增及修改的 42 个手写源码文件全部 `<= 200` 行；文档相对链接 0 断裂。
- **Go**（`desktop/`）：
  - 本次改动 Go 文件 `gofmt -l` 为 0；`go vet` 退出 0；`go build -gcflags=all=-l -o bin/omnimail.exe .` 退出 0。
  - `go test ./internal/mcpserver/...`（含新增 `tools_manage_test.go` 与更新后的 `agent_catalog_test.go`）、`./internal/agentharness/...`、`./internal/mcpbridge/...`、`.` 全部通过。
- **前端**（`desktop/frontend/`，附 `$env:pnpm_config_pm_on_fail="ignore"`）：
  - `prettier --check .` 退出 0；`eslint .` 退出 0；`pnpm build:dev` 退出 0。
  - `node --experimental-strip-types --test` 全量通过；`vitest` 102/102 文件（242/242 用例）通过（更新 `spec/mcp-access.spec.tsx` 与 `spec/mcp-quick-connect.spec.tsx` 后复跑 2/2 文件 9/9 通过）。

## 未验证与备注

- 本机 Corepack 配置要求 `pnpm 12.6.0`（当前为 `pnpm 11.25.0`），未直接通过 `task setup`/`task verify` 运行，改用等效 Go 与前端命令完成验证；本次无 Wails RPC 方法签名变更，未重新生成 bindings。
- 工作树中存在用户此前未提交的 `desktop/internal/mcpserver/tools_assistant_automation.go`（定义了尚未接入路由的 `read_automations`/`configure_automation`）及 `internal/omniagent/` 未格式化文件，本次未擅自改动。
- 未启动桌面应用、未生成发布安装包、未创建 Git 提交。

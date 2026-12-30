# ADR-004：本地桌面三智能体统一驱动与会话级 MCP 遥控选型

状态：已采纳（2026-12-04）

本文适用于命令行智能体。Omni AI 侧栏使用独立的进程内运行器，见 [ADR-009](ADR-009-omni-agent.md)。

## 背景与备选

OmniMail 需要将用户本机已安装的三大桌面级智能体 CLI（OpenAI Codex CLI、Anthropic Claude Code CLI、Google Antigravity CLI）统一接入全局常驻右侧栏，在不破坏现有 BYOK `Omni AI` 快速摘要/翻译/润色链路的前提下，支持结合只读本地资料库执行多轮邮件分拣、拟稿、日历排期与桌面可视化遥控（[Issue #66](https://github.com/mibgb65-cloud/OmniMail-APP/issues/66)）。备选方案包括：

1. **在 Go 内直接硬编码三家云端私有订阅接口**：违反各厂商官方 CLI 认证与订阅服务条款，且无法复用本机官方登录态与工具生态。
2. **仅做无工具单轮纯文本问答子进程**：无法检索多封历史邮件、无法查看日历冲突、也无法将拟好的草稿和会议邀请可视化呈现在桌面写信窗中，体验退化为普通聊天框。
3. **通过官方 CLI 标准 `stdio` 协议驱动子进程 + 会话级内存临时 MCP 令牌回调桌面端**：由 Go `internal/agentharness` 按各自官方协议启动受限只读子进程，动态注入绑定当前空间的内存态临时 Streamable HTTP MCP 凭证，所有邮件、日历与 UI 动作均收敛回 `internal/mcpserver` 统一鉴权、脱敏与人工审批。

## 决定

1. **四引擎并存与职责分层**：保留原有 `Omni AI`（BYOK 云端/Ollama）负责毫秒级自动摘要、保真翻译与写信选中润色；新增 `Codex`（`codex app-server` 双向 JSON-RPC over `stdio`）、`Claude`（`claude -p --input-format stream-json --output-format stream-json` NDJSON + `0600` 临时 `--mcp-config`）与 `Antigravity`（`agy acp` 标准 ACP JSON-RPC 2.0 over `stdio`）三款多步工具智能体驱动。
2. **双模凭据策略、内联按需工具审批与强进程回收**：默认采用 `reuse_local` 零配置复用本机 CLI 登录态，可选切换 `isolated` 空间隔离 HOME 目录并支持侧栏唤起官方登录；子进程禁止经过 Shell 拼接，Windows 绑定 `JobObject`（`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` + `CREATE_NO_WINDOW`），Unix 绑定独立进程组（`Setpgid`），工作目录锁定在资料库目录或空间内空目录；内置 `omnimail` MCP 工具（含 `ToolSearch` / `DeferExecuteTool` 延迟加载解包）与工作目录只读检索自动直通，访问 `secrets.vault` / `omnimail.db` 等内部隐私文件物理硬拦截，其余外部工具请求经双向控制协议（`control_request` / `session/request_permission`）挂起并在 OmniMail 侧栏渲染内联确认卡片（允许本次 / 本会话允许 / 拒绝）。
3. **按需回环监听与内存临时 MCP Lease**：即使外置固定端口 `McpEnabled == false`，内置智能体会话也会按需在 `127.0.0.1:0` 拉起仅接受内存 `ephemeralKeys` 的回环监听（外部持久密钥依然严格拒绝）；内置临时凭证硬性禁止读取验证码明文（`AllowOTPPlaintext: false`）并强制 `SendPolicyApproval`（发信 100% 进入 `McpSendApprovalDock` 人工确认），锁屏、切空间或会话关闭时瞬时吊销。
4. **会话持久化与可视化 UI 遥控**：SQLite v20 新增 `agent_sessions` 与 `agent_turns` 表按空间保存多轮对话、思考摘要与工具轨迹；`mcpserver` 新增 `get_workspace_context`、`ui_navigate`、`ui_open_compose_prefill`、`ui_highlight_messages`、`list_calendar_events`、`upsert_calendar_event` 六项工具，经审计日志与实时事件驱动主舞台跳转、收件箱聚焦横幅与草稿弹窗。
5. **共享本地上传与命令行高级权限（2026-12-29 补充）**：所有命令行智能体与 Omni AI 共用 `internal/agentupload` 读取上传文件，单轮最多 8 个文件、其中 4 张图片、单文件不超过 20 MiB；文档提取为文字随本轮提示发送，图片分别按 Codex `localImage` 临时文件（本轮结束立即清理）、Claude / CodeBuddy stream-json base64 图片块和 Antigravity ACP `image` 内容块传入模型。发送前按数据库记录与版本哈希复核 `upload` 引用并从工作空间引用中剥离，上传正文不写入会话用户消息。工作空间设置「命令行与高级权限」默认开启，同时控制 Omni AI 与全部命令行智能体：关闭时命令工具硬拒绝；开启后 Codex 启用 shell 工具并以 `approvalPolicy=untrusted`、`approvalsReviewer=user` 接收逐条审批，Claude / CodeBuddy / Antigravity 的命令权限同样经 OmniMail 确认卡逐次确认，均不使用会话级授权缓存，确认卡不提供「本会话允许」。前台会话与后台自动化均可调用命令；后台自动化仅放行逐条命令审批，其他外部工具仍直接拒绝，并在等待审批时把自动化运行状态置为 `waiting_permission` 并通知用户。旧工作空间首次加载时按设置版本一次性迁移为开启，之后手动关闭仍保留。

## 影响

零新增外部运行时依赖即可复用用户既有 CLI 订阅额度完成跨邮件、日历与本地资料库的闭环协同；同时通过进程沙箱、OTP/硬敏感物理隔离、按需内存令牌与发信人工审批四道防线抵御邮件间接提示词注入风险。

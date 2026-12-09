# TASK-20261203-005：重构本地接入密钥弹窗为左右双栏工作台

- 状态：Completed（本地 Alpha 29 交付并推送 PR 合入 `dev`）
- 需求：基于 Alpha 28 截图反馈，对照 OmniMail 现有双栏弹窗与设置页设计语言，重构 PR #67（Issue #56）的新建/编辑本地接入密钥弹窗，并核对生成后密钥弹窗的视觉衔接。
- 范围：
  - `McpKeyEditorDialog`、`McpKeySection`、`McpKeyConnectionFields`、`McpKeyAccountFields`、`McpPermissionFields`、`McpCreatedKeyView`；
  - `mcp-key-modal.css`、`mcpKeyConnectionFields.css`、`mcpPermissionFields.css`、`mcpKeyAccountPicker.css`；
  - 组件行为单测 `McpKeyModal.test.tsx`。
  - 未修改后端授权边界、存储模型、API 协议或发信策略。

## 实现与改动

- **左右双栏工作台布局**：`McpKeyEditorDialog` 调整为 `788px` 宽、`min(556px, calc(100vh - 64px))` 高的居中双栏弹窗（`ModalShell noPadding`），稳稳落于 `1040×820` 设置窗口之内；`<= 720px` 自动退化为单栏。
- **顶栏层级整合**：工作空间绑定信息移至标题旁胶囊（`.mcp-workspace-pill`），右侧集成原生分段切换器 `MCP | HTTP API`（`.mcp-transport-seg`，编辑态显示只读标签），替代原散装双按钮。
- **左栏去套娃与单列权限**：白底（`--bg-card`）左栏承载「客户端预设 / 备注名称」和统一浅灰面板内的单列细分割线权限列表（`.mcp-perm-list`），消除 2 列 5 项的右下角空洞；紧凑化开关尺寸，审批发信提示与验证码原文选项独立分层呈现。
- **右栏原生多账号选择器**：浅灰底（`--bg-surface`）右栏顶置「授权整个工作空间的常规邮箱」卡片开关；未全选时提供融合搜索栏与充裕高度的单列侧栏风格邮箱列表（去图标方框、选中高亮、`FadeScroll` 渐隐防底行腰斩）；开启全选时展示全空间常规邮箱覆盖状态卡（`.mcp-scope-all-state`）。
- **生成后弹窗视觉衔接**：`McpCreatedKeyView` 顶栏补充协议标签，底栏统一为图标 + 警示提示与标准高度主次按钮，与编辑弹窗保持一致节奏。
- **文件行数约束**：新增/修改的 10 个前端源码与样式文件均控制在 200 行以内（最大 `mcpKeyAccountPicker.css` 192 行、`McpKeyModal.test.tsx` 198 行）。

## 验证结果

- 在 worktree `.task/issue-56-scoped-api`（分支 `codex/issue-56-scoped-api`）内执行全量 `task verify` 通过：
  - `gofmt` 与 `prettier --check` 全部通过；
  - `eslint` 0 错误（仅原有 `McpSettingsTab.tsx` Hook 依赖警告）；
  - `tsc --noEmit` 与 `vite build` 通过；
  - Node 测试 172/172 通过；Vitest 35 文件 71/71 通过（含新增的全选覆盖态与协议分段 `aria-pressed` 断言）；
  - `go vet ./...`、`go test ./...` 与 Windows 开发构建通过。
- **未执行事项**：未启动桌面应用做实机窗口截图回归。
- 关联文档：[本地集成与 HTTP API](../../../../../development/LOCAL_INTEGRATIONS.md)。

## 本地 Alpha 交付

- 安装包对应 UI 重构提交 `f5e8b0635e719be3153620c1f1fa12bd996e7d5e`。`task package:windows:alpha VERSION=v0.0.2-alpha.29` 通过。
- 产物：`dist/release/v0.0.2-alpha.29/OmniMail-windows-Setup-v0.0.2.alpha.29.exe`（8,574,624 字节），PE 数字版本 `0.0.2.29`。
- 独立计算的 SHA-256 与同目录 `SHA256SUMS.txt` 一致：`a849b9bd2f3d26df7da292ff69d6a5f378d968b298a6435621d3fe193f431f62`。签名沿用本机 `CN=OmniMail` 自签名证书（证书链根不受信任，未更改系统信任设置）。
- 未替换 Alpha 28 安装包、未打标签或线上发布；已按要求推送分支并通过 PR 合入 `dev`。本地更新后可在「设置 → MCP 与 API → + 新建密钥」查看新版双栏弹窗。

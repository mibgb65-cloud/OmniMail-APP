# TASK-20261130-005：对齐全局设置卡片风格简化 MCP 服务页与密钥弹窗（V2 渐进折叠版）

- **状态**：`Completed`
- **日期**：`2026-11-30`
- **分支**：`feat/local-http-mcp-server`（提交 `e966c6b`）
- **设计稿基准**：`OmniMail-redesign.fig` · `14 · AI 授权与运行状态`（亮色 `1599875673:32` / 暗色 `1599875673:360`）

## 1. 背景与目标

V1 版「MCP 服务」设置页包含顶栏双按钮（`紧急暂停` + `+ 新建客户端 Key`）、4 枚红黄监控胶囊、每行客户端 4~5 枚彩色标签、常驻展开且左右重复状态标签的审计列表，以及新建密钥弹窗中重复叠加的「权限快捷模板 + 对外发信策略」双层选择，视觉密度高于「通用 / AI 助手 / 邮件翻译 / 关于」等标准 `settings-card` 页面。本次按用户确认保存的 V2 设计规范完成极简重构。

## 2. 实际改动摘要

1. **净化设置模态窗顶栏与侧栏运行指示**（`SettingsModal.tsx`、`SettingsSidebarNav.tsx`、`McpHeaderControls.tsx`）：移除顶栏冗余操作按钮，统一为「标题 + 状态徽章 + 关闭图标」；侧栏 `MCP 服务` 导航项在运行/暂停时展示轻量状态圆点与文字。
2. **标准双行服务开关卡片**（`McpStatusCard.tsx`）：取消 4 枚数字监控胶囊，改用标准 `.settings-card` 双行结构（`SwitchRow` 启用开关 + 本地接入端点复制胶囊、端口输入与 `暂停接收` / `恢复接收` 按钮）。
3. **单枚策略胶囊客户端密钥卡片**（`McpClientsCard.tsx`）：将 `+ 新建密钥` 主按钮收归卡片右上角；每行仅展示「实测真实客户端身份（如 `deepseek-harness`）+ 中性掩码前缀 + 单枚策略胶囊」与单行灰字摘要（权限范围 · 邮箱范围 · 验证码打码状态 · 最近调用时间）。
4. **按需折叠的单状态调用记录卡片**（`McpAuditLogCard.tsx`）：无待审批请求时默认收起为单行摘要栏（点击 `查看记录` 展开，存在待审批发信请求时自动展开），去除左侧重复状态胶囊，仅在行尾保留单一状态标识或 `待审批 · 前往处理 →` 快捷跳转。
5. **三选一授权模式与折叠高级安全选项弹窗**（`McpKeyModal.tsx`、`McpKeyEditorDialog.tsx`、`McpPolicyAndScopeFields.tsx`）：合并双层模板为直观 3 选 1 授权模式卡片（`只读查信` / `读写草稿` / `桌面审批发信（推荐）`），将 14+ 邮箱双列 `FadeScroll` 白名单、免弹窗受控直发配额与验证码原文开关收入默认折叠的「高级安全选项」面板，保持 `document.body` Portal 置顶挂载与 `Escape` 独立关闭。
6. **双语文案、样式收敛与单测更新**（`zh/mcp.ts`、`en/mcp.ts`、`settingsGeneral.ts`、`mcp-*.css`、`McpKeyModal.test.tsx`）：`zh-CN` / `en-US` 词条 100% 对齐，所有手写源码文件严格控制在 `<= 200` 行以内。

## 3. 验证与本地 Alpha 16 安装包

- **质量门禁**：`task verify` 全绿通过（Wails 绑定重生成、`gofmt` + Prettier、ESLint React 19 Compiler、TypeScript 校验、Vite 生产构建、161 项 Node 测试、9 个 Vitest 套件共 21 项组件测试、`go vet`、`go test ./...`）。
- **本地 Windows Alpha 安装包（`v0.0.2-alpha.16`）**：
  - 产物路径：`dist/release/v0.0.2-alpha.16/OmniMail-windows-Setup-v0.0.2.alpha.16.exe`
  - 体积与版本：`7,954,368` 字节（`7.59 MB`），PE 版本 `0.0.2.16`，产品版本 `v0.0.2-alpha.16`
  - 数字签名：`CN=OmniMail`（`9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）+ DigiCert SHA256 时间戳
  - `SHA-256`：`539fbde09781e9343fcd40522103e60c0793560cb37712d2cc3851b215b78651`

## 4. 关联文档

- [当前状态](../../../../../plans/CURRENT.md)
- [MCP 客户端真实身份与审计修复记录](TASK-20261130-004-fix-mcp-client-identity-and-audit-log.md)

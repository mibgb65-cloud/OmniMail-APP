# TASK-20261130-003：修复 MCP 客户端密钥弹窗定位裁切与多账号设置页排版问题

- **状态**：`Completed`
- **日期**：`2026-11-30`
- **分支**：`feat/local-http-mcp-server`
- **实现提交**：`7e4590f`（`fix(ui): 修复 MCP 密钥弹窗 Portal 挂载裁切与多账号设置页排版`）
- **验证**：`task verify` 全绿（161 项 Node 测试 + 9 个 Vitest 测试文件共 21 项用例 + Go 全包通过），并完成 `v0.0.2-alpha.15` 本地 Windows 安装包构建与签名校验

## 1. 问题根因

1. **嵌套弹窗被设置页动画容器捕获导致顶部裁切**：`McpKeyModal` 原先直接渲染在 `SettingsModal` 内部的 `.settings-tab-stage`（含 `transform` 过渡动效）下，`ModalShell` 的 `position: fixed; inset: 0` 被局限在右侧滚动视口内，遮罩无法覆盖设置左侧栏与顶栏，且在 14 个邮箱账号场景下弹窗上半部分（标题栏、预设、名称、快捷模板）向上溢出被直接裁切不可见。
2. **多邮箱白名单列表无高度约束且名称重复**：14 个邮箱单列平铺撑高约 400px，且直接拼接 `{acc.name} · {acc.email}` 导致旧自动命名账号出现 `QQ 邮箱 · 1915992742 · 1915992742@qq.com` 冗余前缀。
3. **顶栏副标题挤压截断与关闭键紧贴**：顶栏操作按钮组与 `×` 关闭键无分隔，副标题过长产生省略号。
4. **新建默认模板与发信策略不一致及长 Token 展示体验**：新建态原默认 `tpl="drafts"`（不含 `send_mail`）却高亮 `approval` 发信策略；生成密钥弹窗缺少独立明文 Token 框且长串易触发横向滚动。

## 2. 实际改动摘要

- **顶层 Portal 挂载与 `Escape` 隔离**（`McpKeyModal.tsx`、`McpKeyEditorDialog.tsx`、`McpCreatedKeyView.tsx`、`mcp-key-modal.css`）：`McpKeyModal` 改用 `createPortal(..., document.body)` 挂载至全局视口并设置 `.mcp-key-modal-backdrop { z-index: 95 }` 完整覆盖 `SettingsModal`（`z-index: 60`）；捕获阶段拦截 `Escape`（`stopImmediatePropagation`），仅关闭密钥弹窗而不误关底层设置窗。
- **14+ 多账号双列 `FadeScroll` 限高与去重展示**（`McpPolicyAndScopeFields.tsx`）：接入 `ProviderIcon` 与 `resolveSidebarAccountTitle` 消除重复前缀，采用双列网格 + `max-height: 156px` `FadeScroll` 容器，顶部增加「默认全部 N 个邮箱 / 已限定 X / N 个」状态标签与「恢复全部」快捷清空按钮。
- **默认模板与发信策略双向同步**：新建密钥默认同步激活 `读信 + 草稿 + 发信（默认）`（含 `send_mail`）与 `桌面一键审批（默认）`，切换只读/仅草稿或禁用发信时双向联动更新。
- **生成密钥页、顶栏与审计列表排版优化**（`McpCreatedKeyView.tsx`、`McpHeaderControls.tsx`、`McpAuditLogCard.tsx`、`mcp-audit.css`、`zh/en` 词典）：新增独立一次性明文密钥折行展示框并开启代码块 `pre-wrap`；精炼中英文顶栏副标题并在操作按钮与关闭键间增加分隔线；审计列表接入 `max-height: 260px` `FadeScroll` 与摘要弹性缩略。
- **回归单测**：新增 `McpKeyModal.test.tsx` 校验 `document.body` Portal 脱离 `transform` 容器、14 账号去重与恢复全部、`Escape` 隔离关闭及模板策略联动。所有手写源码与样式文件均 `<= 200` 行。

## 3. 验证结果

- `task verify` 全绿：`format:check`、`frontend:lint`、`frontend:build`、`frontend:test`（161 项 Node 测试 + 9 个 Vitest 文件 21 项测试全部通过）、`go:vet`、`go:test`、`go:build`。
- 本地 Windows Alpha 安装包构建：`task package:windows:alpha VERSION=v0.0.2-alpha.15` 成功生成 `dist/release/v0.0.2-alpha.15/OmniMail-windows-Setup-v0.0.2.alpha.15.exe`（`7,949,104` 字节 / `7.58 MB`，PE `0.0.2.15`，产品版本 `v0.0.2-alpha.15`）与 `SHA256SUMS.txt`（SHA-256：`9494da683ca7027285a0c27c0c57e64134c41771d7ffa83047e0da8b250e92e8`，独立复算一致），已签入 `CN=OmniMail`（`9A7EA83575F5CDCA6D3B63EA697E199298E8789D`）及 DigiCert 时间戳。
- 未验证事项：留待本机双击覆盖升级至 `v0.0.2-alpha.15` 后目视复核 14 账号弹窗排版与 Agent 实测。

## 4. 关联文档

- [本地 HTTP MCP 服务任务记录](TASK-20261130-002-local-http-mcp-server.md)
- [测试与质量门](../../../../../development/TESTING.md)

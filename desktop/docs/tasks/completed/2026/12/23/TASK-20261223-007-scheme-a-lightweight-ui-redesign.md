# TASK-20261223-007：桌面端 Scheme A（云雾琉璃悬浮白纸）全站轻盈视觉升级

- 状态：`Completed`
- 完成日期：`2026-12-23`
- 所属端：`desktop/`
- 关联规范：[DESIGN_SPEC.md](../../../../../architecture/DESIGN_SPEC.md)
- 过程工作区：`.oil-ui/lightweight-redesign-20261223/`（含视觉探索原型、5 份分域方案与总契约、v2/v3 实机渲染截图）

## 原始需求

参考轻盈通透的现代桌面邮件客户端（透明柔雾顶栏与开放侧栏 + 悬浮纯白大纸合并列表与阅读区 + 发丝分隔与去套框），用户从多套交互对比原型中选定 **方案 A（云雾琉璃悬浮白纸）**，要求：
1. 开启多个 GPT 并行完成覆盖全部通用组件与全部页面的详细落地方案；
2. 汇总校准后由多个 GPT 按共享基座优先、分域并行落实代码实现；
3. 完成后由 Gemini 基于真实渲染截图进行独立视觉审查，并结合用户提出的「克制选中光效与阴影、减少黑色边框、追求轻盈」直接意见完成全站精修闭环。

## 实施摘要

### 阶段 1：多 GPT 分域详细设计与总契约校准
- 5 个并行 GPT 设计子任务分别产出 `plan-01` 至 `plan-05`，完整盘点并核对了桌面端前端 5 大功能域的文件、令牌、行数预算与交互约束；
- 汇总校准生成 `master-contract.md`，统一了跨模块 CSS 变量命名、`.workspace-sheet` / `.sheet-pane` / `.floating-surface` / `.segmented` 共享容器契约、互斥文件所有权矩阵与高风险回归边界。

### 阶段 2：多 GPT 分层落地（Wave 2A → Wave 2B）
- **Wave 2A（共享基座）**：新增 `styles/tokens/{surfaces,feedback,actions}.css`、`workspace-sheet.css`、`shared-surfaces.css`，升级 `WorkspaceStageSlot.tsx`、透明顶栏、无框柔雾侧栏与通用基础控件（62 个文件）。
- **Wave 2B（4 域并行落地）**：
  - 邮件列表、阅读器、读信 AI、对话收件箱与写信编辑器；
  - AI 协同侧栏、独立协作窗、WorkBuddy / Muse 与全局悬浮 Dock；
  - 日历与日程、待办、通讯录与 263 企业目录、云端文件夹与归类；
  - 设置中心（14 个页签）、首次启动引导、添加邮箱向导、命令面板、文档阅读器与图片灯箱。
- 同步更新 2 个依赖旧硬编码色值的静态 CSS 单测（`tests/provider-connect-modal.test.mjs`、`tests/sensitive-guard.test.mjs`），改为断言语义令牌映射。

### 阶段 3：Gemini 独立盲审与用户轻盈精修闭环
- 使用 Chromium 真实渲染采集 26 张双模/多尺寸/弹窗/Dock 截图（v2），交由独立 Gemini 视觉审查员盲审；
- 结合用户直接反馈（「克制住选中光效和阴影，现在有点太夸张了，然后边框减少黑色颜色，要轻盈」）与 Gemini 盲审问题，完成全站精修：
  - **去黑边框**：将 `--border-control` 由深灰 `#778496` / `#8595af` 调整为轻盈浅灰 `#d5dee9` / `rgb(219 232 255 / 16%)`，悬停边框改用 `--border-strong`（移除深色 `--text-secondary`），同步修正未勾选开关轨道对比度（`switch.css`）；
  - **克制阴影与光效**：移除导航选中胶囊投影（`--shadow-nav-active: none`），整体收敛工作纸/浮层/弹窗/遮罩投影与 `--focus-ring` 透明度；移除输入框三重叠加蓝环、命令面板顶部粗蓝线、外观预览卡粗蓝光晕、对话锚点气泡蓝框与顶栏 Codex 紫光；
  - **深色导航锚点优化**：将深色 `--nav-active-bg` 由刺眼亮白蓝 `#e3efff` 调整为静谧雾蓝 `#273549` 配 `#f1f5fb` 文字（对比度 >11:1）；
  - **盲审缺陷修复**：修复对话禁用态发送按钮可读性与重复 `· Gmail` / `Re:` 拼接、修复通讯录分组列字符裁切并去框化往来邮件记录、移除日历顶栏孤立 `G C` 字符、将桌面端 `.mail-card-more` 收敛为纯触控媒体查询、收敛 MCP 审批浮卡色相、提升 `<11px` 细字至 `11px`。
- 重新采集 v3 实机截图并经独立 Gemini 复核通过，同步更新 `desktop/docs/architecture/DESIGN_SPEC.md`。

## 验证结果

- **前端格式 / Lint / 类型 / 构建**：`pnpm format:check`、`pnpm lint`、`tsc --noEmit`、`vite build --minify false --mode development`（1861 模块）全部通过；
- **前端全量单测**：Node 测试 `191/191` + Vitest `123 文件 / 312/312` = **503/503 全部通过**；
- **200 行规范检查**：本次全部改动与新增前端源码文件最大物理行数 **200 行**（`over200=0`）；
- **Go 端与 Diff 校验**：`git diff --check`、`gofmt -l desktop`、`task go:vet`、`task go:test`、`task go:build` 全部通过；
- **设计规范校验**：`check_design_md.py desktop/docs/architecture/DESIGN_SPEC.md` 通过；
- **视觉验收**：26 张 v3 实机截图通过 Gemini 独立复核（无阻塞交付瑕疵）。

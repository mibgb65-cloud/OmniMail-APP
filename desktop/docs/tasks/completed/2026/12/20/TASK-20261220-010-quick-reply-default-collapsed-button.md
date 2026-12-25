# 阅读区快速回复默认折叠为单按钮

日期 2026-12-20 · Completed · 未提交

## 需求与现状

反馈截图中，桌面宽屏阅读邮件时底部快速回复框默认始终展开（`viewport === "wide"` 强制 `isOpen = true` 且不显示「收起」按钮），占据较大阅读区域；窄屏下也显示一整条输入栏。

需求：将快速回复默认折叠为一个符合桌面端 UI 设计的按钮，默认不展开回复区。

## 范围与方案

- 新增 `QuickReplyTrigger` 组件（复用 `components/ui/button` 与共享 `Icon`），展示「快速回复 / Quick reply」按钮，悬停 Tooltip 显示原收件账号锁定提示。
- 扩展 `ZoomableReader` 支持可选 `footerStart` 插槽：在 `MailReaderPane` 中，快速回复收起态时将「快速回复」按钮放在底栏左侧，与右侧正文缩放条共用一行紧凑底栏，消除双层底栏留白并保持三断点左对齐；Muse 与 WorkBuddy 面板不受影响。
- 修改 `QuickReplyBox` 与 `QuickReplyHeader`：所有视口默认不展开回复框；点击按钮后展开并自动聚焦正文输入框，头部在无草稿且未编辑收件人时显示「收起」按钮，同时支持空正文按 `Esc` 收起；切换邮件或工作空间时自动恢复默认折叠；当 AI 拟回复插入内容导致 `quickReplyText` 非空时自动展开。
- 拆分 `useReaderScroll` 以保持 `MailReaderPane` 与全部手写源码文件在 200 行以内，补充中英双语词条（`reader.quickReplyBtn`）与明暗主题/窄宽防溢出/减弱动效样式。

## 验证计划

- 更新 `desktop/frontend/spec/issue121-quick-reply-recipients.spec.tsx` 并新增 `desktop/frontend/spec/quick-reply-collapse.spec.tsx`，覆盖默认折叠、宽屏展开与收起、`Esc` 收起、切信复位、AI 草稿自动展开及英文文案。
- 运行 `task verify` 核对格式、ESLint、前端构建、前端全量测试、Go 检查/测试与开发构建，检查文件行数与 `git diff --check`。

## 完成情况

- 已完成 `QuickReplyTrigger.tsx`、`useReaderScroll.ts`、`MailReaderPane.tsx`、`QuickReplyBox.tsx`、`QuickReplyHeader.tsx`、`ZoomableReader.tsx`、`reader-zoom.css`、`mail-reader-extras.css`、`motion-theme.css`、`responsive-laptop.css`、`responsive.css` 与中英双语词条改动；涉及的所有手写源码与测试文件均控制在 200 行以内。
- `task verify` 全量通过：Go `gofmt` / `go vet` / `go test` / 开发构建全部通过，前端 Prettier / ESLint / TypeScript 类型检查 / 开发构建通过，Node 测试 `190/190` 通过，Vitest `105` 文件 `252/252` 用例通过（含更新的 `issue121-quick-reply-recipients.spec.tsx` 与新增的 `quick-reply-collapse.spec.tsx`）。
- 未启动桌面原生应用做手工点击验收，未创建 Git 提交。

关联文档见 [桌面端产品范围](../../../../../product/PRD.md) 与 [编码规范](../../../../../development/CODING_RULES.md)。

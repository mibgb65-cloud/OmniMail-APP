# TASK-20261208-004 修复 AI 侧栏 Markdown 表格等 GFM 语法未解析问题

- **状态**：Completed
- **创建日期**：2026-12-08
- **完成日期**：2026-12-08
- **实现提交**：`5252725`（`feat/issue-107-ui-copy-and-gfm`，全量 `task verify` 通过）

## 实际改动

- **依赖**：在 `desktop/frontend/package.json`（与 `pnpm-lock.yaml`）新增 `remark-gfm@4.0.1`。
- **渲染配置**：`desktop/frontend/src/components/ai/aiMarkdownOptions.ts`（29 行）接入 `remarkPlugins: [remarkGfm]`，自动覆盖 `AiMarkdown` 与 `AgentTurnList` 两处 AI 输出视图；新增 `table` 外层横向滚动包裹容器 `.ai-markdown-table-wrap` 与自定义只读任务复选框标记 `.ai-md-task-box`，同时保留 `skipHtml: true` 与 `a`/`img` 安全降级策略。
- **样式**：`desktop/frontend/src/styles/ai-markdown.css`（142 行）补充表格、表头、列分隔线、横向滚动、水平分隔线、删除线与任务列表在窄侧栏与浅/深主题下的样式。
- **测试**：新增 `desktop/frontend/spec/ai-markdown-gfm.spec.tsx`，验证 GFM 表格、删除线、任务列表渲染及不输出 `<a>`、`<img>`、`<script>` 与原生 `<input>`。

## 验证结果

- `prettier --check .`：通过
- `tsc --noEmit`：通过
- `eslint .`：通过（0 errors）
- `vitest run --config vitest.config.ts spec/ai-markdown-gfm.spec.tsx`：1/1 通过
- `vite build --minify false --mode development`：通过

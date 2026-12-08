# TASK-20261208-001: 桌面端写信富文本编辑器升级（Issue #104）

## 状态
Completed（2026-12-08）— 已于 `feat/issue-104-rich-mail-editor` 提交并向 `dev` 发起 PR。

## 原始需求
- 来源：[GitHub Issue #104 — 增强邮件编辑功能](https://github.com/mibgb65-cloud/OmniMail-APP/issues/104)
- 需求描述：升级桌面端邮件正文编辑器，完善富文本编辑能力，支持文字样式调整、列表、对齐、插入链接、图片等常用邮件排版功能（本次仅更新桌面端，不改动 Android / iOS）。

## 实际改动
1. **架构决策与依赖**：
   - 新增 [ADR-005：桌面端写信富文本编辑器采用 Headless TipTap v3（ProseMirror）](../../../../../decisions/ADR-005-compose-tiptap-rich-editor.md) 并登记至 [决策目录](../../../../../decisions/README.md)。
   - 在 `desktop/frontend/package.json` 锁定引入 `@tiptap/react`、`@tiptap/pm`、`@tiptap/starter-kit`、`@tiptap/extension-text-style`、`@tiptap/extension-text-align`、`@tiptap/extension-image`（`3.35.1`，通过 `minimum-release-age` 供应链门禁）。
2. **安全 HTML 清洗与内联样式白名单**：
   - 新增 `desktop/frontend/src/components/compose/composeStyleSanitizer.ts`，升级 `composeRichHtml.ts`：在继续拦截 `<script>`、`<style>`、`on*`、`url()`、`expression()`、`position:fixed` 及不安全协议的基础上，放行邮件排版必需的内联样式（`text-align`、`color`、`background-color`、`font-size`、`font-family`、图片安全 `width`）与扩展语义标签。
3. **TipTap 富文本编辑器核心与内嵌图缩放**：
   - 拆分实现 `editor/composeEditorTypes.ts`、`editor/composeInlineImageNode.ts`、`editor/composeExtensions.ts`、`editor/composeEditorActions.ts`、`editor/useComposeTipTap.ts`、`editor/useComposeImageOverlay.ts`、`editor/ComposeImageToolbar.tsx` 与 `editor/useComposeLinkPopoverState.ts`，重构 `ComposeRichEditor.tsx` 与 `ComposeModal.tsx`，并移除废弃的 `execCommand` 实现文件。
   - 兼容 `draft.body` / `draft.bodyHtml` 双轨同步、本地 `/omnimail-cid/` 内嵌图（含点击选中 25%/50%/75%/100% 宽度切换与删除）、粘贴图片/富文本清洗、弹窗拖拽上传、AI 行内助写只读锁及 `Ctrl+Enter` / `Ctrl+K` 快捷键。
4. **工具栏与交互浮层**：
   - 拆分 `toolbar/ComposeToolbarDefs.ts`、`toolbar/ComposeToolbarMenus.tsx`、`toolbar/ComposeColorAlignMenus.tsx`、`toolbar/ComposeInsertGroup.tsx`，升级 `ComposeToolbar.tsx`、`ComposeToolbarIcons.tsx` 与 `ComposeLinkPopover.tsx`，补齐撤销/重做、正文/标题（H1–H3）、字号、文字颜色与背景高亮色板、段落对齐（左/中/右/两端）、加粗/斜体/下划线/删除线、无序/有序列表、引用块、行内代码/代码块、分隔线、清除格式、插入/编辑/移除超链接、插入内嵌图与附件。
   - 同步更新 `compose-rich-editor.css`、新增 `compose-rich-toolbar.css` / `compose-rich-overlays.css` 及中英双语 i18n（`zh/compose.ts`、`en/compose.ts`）。
5. **测试覆盖**：
   - 扩展 `desktop/frontend/tests/compose-rich-html.test.mjs` 与更新 `compose-inline-ai.test.mjs`。
   - 新增 Vitest 组件测试 `desktop/frontend/src/components/compose/ComposeRichEditor.test.tsx`（并接入 `vitest.config.ts`）。
   - 新增 Go MIME 样式往返单测 `desktop/internal/mailproto/mime_rich_styles_test.go`。

## 验证结果
- `pnpm install --frozen-lockfile`：通过（供应链策略与锁文件一致）。
- `task bindings`：通过（Wails v3 TypeScript 绑定生成成功）。
- `pnpm format:check` & `gofmt -l .`：通过（0 格式问题）。
- `pnpm lint`：通过（0 error）。
- `pnpm build:dev`（含 `tsc --noEmit` + `vite build`）：通过。
- `pnpm test`：通过（Node tests `180/180` 通过，Vitest `56/56` 文件、`104/104` 用例全部通过）。
- `go vet ./...`、`go test ./...`（含 `-count=1 ./internal/mailproto ./internal/security ./internal/outbox`）与 `go build`：全部通过。
- 源码行数核查：所有新增与修改手写源码文件均严格控制在 200 行以内。

## 未验证项
- 未启动桌面 GUI 应用做手工视觉点验与真实外部邮局收信排版实测（按协作规则未主动启动应用）。

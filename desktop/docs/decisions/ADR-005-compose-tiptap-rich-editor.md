# ADR-005：桌面端写信富文本编辑器采用 Headless TipTap v3（ProseMirror）

- **状态**：Accepted（2026-12-08）
- **关联需求**：[Issue #104 增强邮件编辑功能](https://github.com/mibgb65-cloud/OmniMail-APP/issues/104)

## 背景
桌面端早期写信富文本编辑器采用手写 `contentEditable` + `document.execCommand` 方案，仅支持基础加粗、斜体、下划线、删除线、列表、引用块、行内代码、链接与内嵌图。随着用户对邮件排版提出更高要求（标题层级、字号、文字颜色与高亮、段落对齐、代码块、分隔线、链接编辑、图片宽度调整与可靠的撤销/重做栈），手写 `execCommand` 面临以下结构性问题：

1. `document.execCommand` 已被 Web 标准废弃，在嵌套列表、对齐、颜色/字号、粘贴外部富文本与撤销栈方面存在浏览器行为不一致与脏 DOM 问题。
2. 受控回写 `innerHTML` 与光标选区难以稳定协同，扩展复杂块级节点（如带缩放宽度属性的内嵌图片、代码块、链接编辑）维护成本高。

## 备选方案
1. **继续在手写 `contentEditable` 上增量修补**
   - 优点：零新增依赖。
   - 缺点：对齐/字号/颜色/撤销栈和粘贴清洗极易出错，长期难以演进（如富文本签名复用、后续表格支持）。
2. **引入自带重 UI 的富文本框架（如 Quill / CKEditor / TinyMCE）**
   - 优点：开箱自带工具栏。
   - 缺点：主题样式与 OmniMail Design Token / 深浅色模式冲突，体积大，且部分框架存在许可证或自定义弹窗集成障碍。
3. **引入 Headless TipTap v3（ProseMirror 内核）**
   - 优点：原生支持 React 19、MIT 开源、完全 Headless 可无缝复用现有 UI 组件与样式变量；基于结构化文档模型（ProseMirror Schema），对撤销/重做、选区、Markdown 快捷输入、粘贴清洗、对齐、字号/颜色、自定义内嵌图节点（保留 `/omnimail-cid/` 与 `data-cid`）均有一流支持，且天然便于按模块拆分为 ≤ 200 行文件。
   - 缺点：引入 `@tiptap/*` 与 `prosemirror-*` 依赖，略微增加前端构建体积。

## 决定
桌面端写信正文编辑器采用 **Headless TipTap v3**（`@tiptap/react`、`@tiptap/pm`、`@tiptap/starter-kit`、`@tiptap/extension-text-style`、`@tiptap/extension-text-align`、`@tiptap/extension-image`）：

- 保持 `draft.body`（纯文本）与 `draft.bodyHtml`（安全清洗后的内联样式 HTML）双轨同步契约不变，兼容现有 Go 后端 `/omnimail-cid/` 内嵌图存储与 `multipart/related` / `multipart/alternative` MIME 组装链路。
- 升级前端白名单 HTML 清洗器，严格仅放行邮件排版必需的内联 CSS 属性（`text-align`、`color`、`background-color`、`font-size`、`font-family` 与安全图片 `width`），继续拦截所有脚本、事件处理器、外联 `url()` 与破坏性定位样式。
- 工具栏与弹层全部沿用 OmniMail 自研按钮、Tooltip 与自定义 Popover，遵循无原生 `<select>` 的 ESLint 规范与深浅色主题一致性。

## 影响
- `desktop/frontend/package.json` 与 `pnpm-lock.yaml` 新增 `@tiptap/*` 依赖。
- `desktop/frontend/src/components/compose/` 下的编辑器与工具栏按职责拆分至 `editor/` 子目录，确保单文件 ≤ 200 行，同时为后续富文本签名（Issue #102）等场景预留清晰扩展基础。

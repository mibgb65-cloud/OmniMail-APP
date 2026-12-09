# TASK-20261207-011 修复日历面板 CSS 级联覆盖导致零留白贴边与侧栏图层视觉打磨

- 状态：Completed（已通过全量门禁验证，提 PR 合入 `dev` 并构建 Alpha 50）
- 原始需求：用户上传「日历与日程」左侧栏「日历图层与来源 / 待确认邀请队列」零留白死贴面板左右边框的截图，询问：「这个部分的UI是啥情况？」
- 范围：
  - 全局基础样式与入口级联：[main.tsx](../../../../../../frontend/src/main.tsx)、[fade-scroll.css](../../../../../../frontend/src/styles/fade-scroll.css)。
  - 日历左侧栏与样式：[CalendarSidebar.tsx](../../../../../../frontend/src/components/calendar/CalendarSidebar.tsx)、[calendar-sidebar.css](../../../../../../frontend/src/components/calendar/calendar-sidebar.css)、[calendar-details.css](../../../../../../frontend/src/components/calendar/calendar-details.css)。
  - 单元测试：[calendar-sidebar-cascade.spec.tsx](../../../../../../frontend/spec/calendar-sidebar-cascade.spec.tsx)。

## 根因总结

1. **入口 CSS 级联顺序倒置吞没了日历所有滚动容器的内边距与间距**：
   - `main.tsx` 中 `import App from "./App"` 原先排在 `fade-scroll.css` 与 `buttons.css` 之前；由于 ES Module 深度优先求值，`CalendarWorkspace.tsx` 组件内引入的 `calendar-*.css` 在打包后的 CSS 中被排在了 `fade-scroll.css` 和 `buttons.css` **前面**。
   - 后加载的 `.fade-scroll { --scroll-padding: 0; --scroll-gap: 0; }` 与 `.cal-side-scroll` / `.cal-details-scroll` / `.cal-week-scroll` 等同为 `(0,1,0)` 选择器权重，直接把日历左栏的 `--scroll-padding: 11px 13px 13px` 和 `--scroll-gap: 12px` 覆盖清零，导致截图中标题、计数、虚线框全部死贴面板左右边缘，分组顶部分割线也紧贴上方最后一行复选框；同理 `buttons.css` 的 `.btn-secondary` 也会覆盖日历详情页的定制按钮配色。
2. **侧栏视觉层次噪音**：
   - 所有图层均已勾选时，右上角仍常驻显示不可点的浅灰「全部开启」；多邮箱折叠条与待确认空态框同为虚线框且紧挨 `AI 邮件提取日程 / 本地新建日程`，缺少分组呼吸感。

## 实际改动

1. **根治全局 CSS 导入级联与 `FadeScroll` 变量回退权重**：
   - 在 `main.tsx` 中将全部全局基础样式移至 `import App from "./App"` **之前**（仅响应式与平台覆盖层保留在最后），确保任意组件级导入的 CSS 始终优先于通用基类。
   - 在 `fade-scroll.css` 中将默认变量声明降为零特异性的 `:where(.fade-scroll)`，并在 `.fade-scroll-content` 中使用 `var(--scroll-padding, 0)` / `var(--scroll-gap, 0)`，从根源上杜绝任何打包顺序下覆盖业务类的滚动内边距。
2. **打磨日历左侧图层与待确认邀请队列视觉层次**：
   - 「全部开启」改为仅在存在已隐藏图层（`hidden.length > 0`）时浮现品牌蓝可点动作按钮；
   - 普通邮箱图层与底部固定图层（`AI 邮件提取日程` / `本地新建日程`）之间新增轻量虚线分隔，弱化 `0` 计数的视觉干扰，将多邮箱折叠按钮与空队列提示卡收敛为柔和实线浅底卡片并补齐折叠箭头旋转过渡。

## 验证结果

- 新增 `calendar-sidebar-cascade.spec.tsx` 验证入口级联顺序、`:where(.fade-scroll)` 零权重守护以及日历侧栏图层交互，全部通过。
- 执行 `task format` 与 `task verify` 全链路门禁通过，所有手写源码文件严格控制在 `<= 200` 行以内。

# ADR-006 桌面端采用 shadcn/ui 源码组件与现有主题变量

日期 2026-12-15，状态 已采用

## 背景

工作台已有三档视口、深浅配色、Heroicons、可调宽导航、AI 抽屉及多层浮窗。各页面反复组合控件类名，样式入口与业务代码都要记住相同的尺寸、状态和层叠顺序。草稿及 AI 状态变化也会触发列表和图标重复渲染。

## 方案与取舍

- 沿用分散的页面写法，接入成本低，但各业务仍需维护重复的控件组合。
- 使用成套预设主题库，表单覆盖面广，需要重做紧凑布局、焦点反馈与桌面浮层适配。
- 采用 [shadcn/ui](https://ui.shadcn.com/docs) 的源码分发模式，在仓库内维护组件和变体，按需使用 Radix 原语。团队负责审核后续的上游更新，换取对 DOM、动画、键盘操作和外观的控制。

## 决定

- [components.json](../../frontend/components.json) 配置组件、工具函数和样式路径。[基础组件](../../frontend/src/components/ui/) 使用 React 19、Radix、CVA 和 cn。按钮默认具有普通按钮语义，表单提交显式指定 type。工作台特有图标、富文本、带搜索的下拉框和浮层出入场由现有组合组件管理。
- [主题适配](../../frontend/src/styles/ui.css) 只扫描组件库目录，按需编译 Tailwind v4 工具类，沿用应用已有的元素重置。颜色由 [tokens.css](../../frontend/src/styles/tokens.css) 提供，控件字号和尺寸由 ui.css 管理。新增组件核对主题映射及深色状态后再接入。
- [样式入口](../../frontend/src/main.tsx) 按基础、业务、平台与断点管理依赖顺序。业务样式由 [分组清单](../../frontend/src/styles/groups/) 引入，日历维持局部样式。多处使用的样式收敛到控件和语义变量。
- [邮件行](../../frontend/src/components/mail/MailRows.tsx) 按邮件对象和状态复用视图，事件读取最近一次提交的回调。更新邮件数据时须生成新对象。写信窗口按需加载 [编辑器](../../frontend/src/components/compose/LazyComposeEditor.tsx)，首次打开需要加载独立的本地脚本。

## 验证

运行 `task verify`。前端 [回归测试](../../frontend/spec/ui-library.spec.tsx) 覆盖复用行的回调和局部刷新、混合勾选、禁用开关、表单提交。浏览器复核主题、三档窗口、菜单、弹窗和草稿恢复。性能比较使用相同构建模式、演示数据及操作序列。

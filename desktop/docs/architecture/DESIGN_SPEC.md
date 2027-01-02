# OmniMail 桌面端设计规范

更新：2026-12-31

## 方向

采用「云雾琉璃悬浮白纸（Scheme A）」的轻盈现代原生桌面风格：顶栏与左侧导航融于清透低饱和柔雾底板（`--bg-shell-mist`），右侧主业务区域合装于一整张悬浮纯白/深墨工作纸（`.workspace-sheet`），用留白、发丝分隔线（`--border-hairline`）与克制的表面层级代替嵌套硬边框、深黑描边与夸张光晕阴影（用户确认）。首次配置在全画布雾底展示四步进度，左侧介绍功能，右侧承载当前设置。窄窗口改用单栏滚动布局（用户确认，2026-12-23）。

## 品牌资产与展示

- 品牌标志由 `desktop/frontend/src/components/common/BrandLogo.tsx` 统一展示。开屏与顶栏使用浅深色品牌图标的 `#flight` 纸飞机图层，直接显示在背景上。顶栏左上角的纸飞机与 OmniMail 字样共用一枚半透明胶囊，点击可返回收件箱（用户确认，2026-12-23）。
- 品牌名：`OmniMail`，搭配项目既有浅/深双模主色调与无衬线字体体系（用户确认）。

## 语义角色

基础令牌定义在 `desktop/frontend/src/styles/tokens.css` 及 `desktop/frontend/src/styles/tokens/{surfaces,feedback,actions}.css`，圆角档位在 `desktop/frontend/src/styles/corners.css`，控件字号与高度在 `desktop/frontend/src/styles/ui.css`。本节只写职责边界，具体色值与像素以令牌文件为准。

- 画布与工作纸：`--bg-shell-mist` 用于窗口柔雾底板与无框侧栏承载；`--bg-sheet`（映射 `--bg-card`）用于主工作区一整张悬浮白纸与弹窗内容纸面；`--bg-rail` 用于设置/接入向导的柔雾侧栏；`--bg-surface` 与 `--bg-subtle` 用于轻底分段、次级容器与柔和悬停；`--topbar-glass-bg` 用于透明顶栏内的玻璃搜索框与轻量状态入口（用户确认）。
- 导航与列表选中：`--nav-active-bg` / `--nav-active-fg` 作为全窗口唯一的强锚点（浅色用克制深炭、深色用静谧雾蓝底配高对比浅字，且零投影 `--shadow-nav-active: none`）；`--list-selected-bg` / `--list-selected-fg` 用于邮件/对话/联系人等列表的柔和选中底，零描边零光晕，与账户筛选和主导航区分表达（用户确认）。
- 文字与对比：`--text-ink` 用于标题与选中项；`--text-body` 用于正文与次级可点击出口；`--text-secondary` 用于分区标签与辅助说明；`--text-muted` / `--shell-muted` 仅用于最弱提示；14px 以下小字与行内错误提示须满足 `>= 4.5:1` 对比度，且可见正文与标签不低于 11px（Agent 推断）。
- 主色与状态：`--brand-primary` 只用于页面或弹窗的唯一实心主按钮与外观卡片选中标记；`--action-hover` / `--action-pressed` 用于主按钮交互态；`--brand-accent` 用于内联文字链接与未读点；`--brand-ai` / `--ai-icon` 用于 AI 语义图标与摘要标识；`--status-success` / `--status-warning` / `--status-danger` 及其柔色背景仅用于明确状态提示（Agent 推断）。
- 边界、阴影与焦点：`--border-hairline` 用于工作纸内分栏与分区发丝线；`--border-default` / `--border-control` 保持轻柔浅灰/低透明冷白，禁止使用偏黑高对比边框；`--shadow-sheet` / `--shadow-float-soft` / `--shadow-popover` / `--shadow-modal` 保持轻盈微扩散；`--focus-stroke` / `--focus-ring` 保持克制柔和的 2px 轻量焦点反馈，绝不叠加多重粗蓝框或强烈发光（用户确认）。
- 展开侧栏和导航抽屉的分组分割线采用半透明细线与淡亮边，两端渐隐、向内缩进，随浅深主题融入雾色底板（2026-12-23）。
- 字体与排印：正文与界面统一使用 `--font-sans`，仅路径/时间数字/技术标识用 `--font-mono`；中文协议行及含书名号的连续提示开启 `font-feature-settings: "halt" 1` 消除书名号外多余空隙（Agent 推断）。
- 形状与动效：圆角一律引用 `--corner-*` / `--radius-*` 变量（含 `--radius-sheet`、`--radius-nav`、`--radius-list-row`、`--radius-control`、`--radius-popover`、`--radius-modal`）；过渡与入场统一使用 `--dur-instant`、`--dur-fast`、`--dur-emphasis`、`--dur-route-enter` 及 `--ease-standard`、`--ease-spring`，并在 `@media (prefers-reduced-motion: reduce)` 下关闭位移动画（Agent 推断）。

## 可用组件

- 基础控件体系：禁止在业务组件中编写原生 `<button>`、`<select>`、`<input>`、`<label>`（由 `desktop/frontend/eslint.config.mjs` 强制约束），统一从 `desktop/frontend/src/components/ui/button.tsx`、`desktop/frontend/src/components/common/Checkbox.tsx`、`desktop/frontend/src/components/common/CustomSelect.tsx`、`desktop/frontend/src/components/common/Icon.tsx`（Heroicons 24 outline）复用（用户确认）。弹窗与浮层内的表单走「白纸行式」：白纸上不铺整块灰底、不给每个控件套四边框。多字段主表单（如新建本地日程弹窗，用户 2026-12-31 选定）采用行式分组：标签居左、控件居右、行间用 `--border-hairline` 发丝线分隔，行内控件聚焦时铺 `--bg-surface` 浅柔底并加 2px `--focus-ring`；紧凑浮层与弹窗内其余输入、文本域、下拉、日期触发器只保留发丝下划线作为字段边界，聚焦转 `--border-selected` 并 1px 补线（`desktop/frontend/src/styles/modals.css`、`desktop/frontend/src/components/calendar/calendar-form-rows.css`）。
- 外壳与共享工作纸：`desktop/frontend/src/components/shell/WorkspaceStageSlot.tsx` 与 `desktop/frontend/src/styles/workspace-sheet.css`、`desktop/frontend/src/styles/shared-surfaces.css` 提供稳定的 `.workspace-sheet` 单张工作纸、`.sheet-pane` / `.sheet-divider-end` / `.sheet-divider-start` 无缝分栏、`.floating-surface` 浮层、`.hairline-divider` 发丝分隔线与 `.segmented` 通用分段控件；`desktop/frontend/src/components/shell/WindowControls.tsx` 与 `desktop/frontend/src/styles/windows.css`、`desktop/frontend/src/styles/macos.css`、`desktop/frontend/src/styles/topbar.css` 负责 Windows 11 右上角 46px 贴边三键与 macOS 左侧红绿灯避让；弹窗统一使用 `desktop/frontend/src/components/common/ModalShell.tsx`（用户确认）。弹窗与浮层右上角关闭按钮统一使用无边框浅灰图标按钮（`variant="icon"`，图标 15px，悬停柔和底色），不再套方框描边；浮层表面统一复用 `--bg-popover` / `--border-popover` / `--radius-popover` / `--shadow-popover`（无边框轻浮层如工作空间切换、阅读区问答除外）。
- 设置弹窗左侧的分类入口保留图标。右侧分区标签和设置项使用纯文字，每个分组上方显示标题。正文依次呈现页面标题、分组、缩进选项与辅助说明，常用选项直接显示。默认以简短用途展示 MCP 接口，用户可切换详细说明。
- 偏好与引导组件：`desktop/frontend/src/components/onboarding/OnboardingAppearancePicker.tsx` 与 `desktop/frontend/src/components/onboarding/ThemePreviewArt.tsx` 提供引导页的三态外观预览卡与两段式语言切换。通用设置使用文字分段选择主题、语言和圆角；弹窗内多文档切换复用 `desktop/frontend/src/styles/settings-groups.css` 中的 `.settings-choice` 分段样式，避免与底栏蓝色主按钮争抢焦点（Agent 推断）。

## 样板页面

- 邮件主工作台与阅读器：`desktop/frontend/src/components/shell/WorkspaceStageSlot.tsx`、`desktop/frontend/src/components/mail/MailListPane.tsx`、`desktop/frontend/src/components/mail/reader/MailReaderPane.tsx`（配套 `desktop/frontend/src/styles/workspace-sheet.css`、`desktop/frontend/src/styles/sidebar.css`、`desktop/frontend/src/styles/topbar.css`、`desktop/frontend/src/styles/mail-card-row.css`、`desktop/frontend/src/styles/mail-reader.css`）：Scheme A 轻盈桌面主样板，透明柔雾外壳承托单一纯白工作纸、发丝分隔与克制浮层（用户确认）。
- `desktop/frontend/src/components/onboarding/OnboardingScreen.tsx`（配套 `desktop/frontend/src/styles/pages.css`、`desktop/frontend/src/styles/onboarding-theme-cards.css`、`desktop/frontend/src/styles/onboarding-theme-preview.css`）：桌面端首次启动四步配置样板页，涵盖双模、中英、最小窗口 `960×640`、邮箱连接重试、本机邮件导入和 AI 渠道。导入步骤与设置共用来源列表、进度和结果。点击“开始导入”留在当前步骤，用户主动选择“下一步”或跳过才进入 AI 配置。从邮箱补齐 Foxmail 邮件时单独显示核对进度。结果按来源展示邮件数量、已取回的完整邮件和仍缺少的内容，当前页可见时省略重复的完成提醒。IMAP 账户可选择同步，缺少文件夹时集中列出路径并询问是否创建。窄窗下目标邮箱移到来源下方。
- `desktop/frontend/src/components/onboarding/LegalDocModal.tsx`：共享条款弹窗样板，支持欢迎页「关闭 + 同意并勾选」与设置页「我已知晓」两种底栏形态（用户确认）。

## 用户取舍

- 2026-12-31：日程弹窗表单在并排小样中选定「白纸行式分组」：标题独立一行，时间与详情按行对齐（标签左、值右），用发丝分隔线建立章法，不靠描边框或灰底块（用户确认）。
- 2026-12-23：全站主工作区、通用控件、对话、日历、待办、通讯录、AI 协同侧栏及设置/弹窗统一采用方案 A（云雾琉璃悬浮白纸）：无框雾底侧栏 + 透明顶栏 + 合并悬浮白纸 + 单一深炭导航锚点（深色为静谧雾蓝） + 柔和冰蓝列表选中态（用户确认）。
- 2026-12-23：严格克制选中光效、焦点光晕与投影阴影，取消导航选中胶囊下方阴影与输入框三重叠加焦点环；全面去除偏黑高对比控件描边，输入框、下拉、卡片与分割线统一采用浅灰/低透明轻盈描边（用户确认）。
- 2026-12-20：首次启动配置采用主流原生桌面居中单栏结构，去掉左侧营销功能卡、版本号徽章、数据目录路径与“仅供查看”状态条、重复的“可在设置中更改”说明及右上角孤立入口（用户确认）。
- 2026-12-20：外观改用浅色 / 深色 / 跟随系统微缩三栏预览卡，语言改用两段式切换；未勾选协议采用复选框就地持久警示并自动移交焦点（不弹底部 Toast），且在条款弹窗提供「同意并勾选」快捷闭环（用户确认）。

## 不要做

- 不要在选中项、输入框或浮层上叠加夸张阴影、3px+ 强发光圈或偏黑硬描边；避免出现同时叠加 `outline`、`border` 与粗 `box-shadow` 的多重光环（用户确认）。不要在弹窗关闭按钮外再套方形描边，也不要为浮层单独硬编码浅色背景或更重的阴影。
- 不要在弹窗白纸里给多字段表单逐控件套框或铺整块灰底；优先用行式对齐、留白与发丝线分组（用户确认，2026-12-31）。
- 不要在深色模式导航栏使用刺眼亮白/亮蓝高亮块，也不要在普通状态或按钮组中混用过多竞争色相（用户确认）。
- 不要在首次启动或空态引导页暴露底层路径（如 `%LOCALAPPDATA%`）、“仅供查看”等工程诊断标签、内部默认开关说明或重复版本号（用户确认）。
- 不要在已有卡片容器内继续层层套框；优先使用留白、对齐与细分割线分组，仅对可点击选项卡片和真正需要浮起的浮层加边框（用户确认）。
- 不要在跨平台微缩示意图里混入特定操作系统符号（如在 Windows 窗口内画 macOS 三圆点），微缩分屏预览切缝须对齐真实栏隙，不硬劈中间栏（Agent 推断）。
- 不要用屏幕底边悬浮 Toast 承担当前表单项的必选校验反馈，避免在 `960×640` 最小窗口下遮挡底部操作入口或重复堆叠（Agent 推断）。
- 不要在同一弹窗底栏同时放置两个蓝色主按钮（例如左侧文档切换页签与右侧确认主操作）；页签切换一律使用中性分段样式（Agent 推断）。

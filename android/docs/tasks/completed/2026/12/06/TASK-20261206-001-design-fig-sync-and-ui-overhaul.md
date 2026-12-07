# TASK-20261206-001：对齐并更新 OmniMail-Mobile.fig 设计稿与全端 UI 高保真重构

- **状态**：Completed
- **日期**：2026-12-06
- **分支 / Worktree**：`feat/android-ui-design-alignment`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **实现提交**：`d82069c`
- **关联文档**：[`PRD.md`](../../../../../product/PRD.md) · [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 背景与设计差异根因

对比 `E:\go\高保真设计图\OmniMail\OmniMail-Mobile.fig`（画板 `00` ~ `14`）与原有 Android 实现，定位并消除全部视觉粗糙与风格割裂点：

1. **后端新增能力先行沉淀进 `.fig` 设计稿**：前期新增的五档历史分段回填、账户级三态独立代理路由、接入向导代理策略与 People Chat 按联系人服务器补齐原本缺少 `.fig` 原生规范，现已先在 OpenPencil 中完成画板更新并保存落盘。
2. **原子组件全面对齐 `00.02` 与 `03.01`**：
   - 新增 [`ProviderBrandBadge.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/ProviderBrandBadge.kt) 多色矢量品牌徽标（Gmail 四色 `M`、Outlook 双层蓝标、QQ 信封、网易红印、iCloud、WorkBuddy 等），升级 [`OmniLogoTile.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/OmniLogoTile.kt) 与 [`SearchAndBrandPills.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/SearchAndBrandPills.kt)；
   - 重构 [`WorkspaceHeader.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/WorkspaceHeader.kt)（`统一收件箱` 主标题 + 轻量圆底下拉箭头 + 绿点同步状态 + `本地加密` 阴影胶囊 + 深板岩圆形空间头像）；
   - 重构 [`MailRowItem.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/MailRowItem.kt) 与 [`MailRowChips.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/MailRowChips.kt)：未读实心头像 / 已读浅底描边头像、来源色标胶囊、蓝色未读时间、无多余常驻高度的按需附件/AI 胶囊、「更早 · 已读信件」分组栏以及保留品牌头像的批量圆勾选动效。
3. **全仓彻底清零粗糙 `OutlinedTextField` 方框（`0` 残留），统一升级为高保真无边框卡片体系**：
   - 新增跨页面复用 [`GroupedFormWidgets.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/GroupedFormWidgets.kt)（`OmniSectionCaption`、`OmniGroupedCard`、`OmniSegmentedTrack`、`OmniInlineInputRow`）；
   - **读信页（`04.01`）**：[`MailDetailScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/detail/MailDetailScreen.kt) 支持 `< 收件箱` 胶囊顶栏 + 4 枚圆形操作按钮、画布层大标题与来源/DKIM 胶囊、过滤追踪链接的端侧 AI 摘要卡、双列彩色格式标附件卡，以及底部毛玻璃悬浮双胶囊（`快捷回复...` + `AI 拟稿`）点击平滑展开内联回复坞；
   - **写信抽屉（`05.01`）与待发送队列（`05.05`）**：[`ComposeMailScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/compose/ComposeMailScreen.kt) 采用 `26.dp` 圆角模态抽屉、`取消 / 新邮件 / [发送 | 定时]` 顶栏、无边框内联行、竖线签名块与底部悬浮 `[T B •≡ 📎] + [✨ AI 助写]` 双胶囊工具坞；
   - **文件夹（`06.01`）与 Omni AI（`07.01`）**：[`FoldersHubScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/folders/FoldersHubScreen.kt) 实现 3 列指标卡 + `2×2` 彩色圆角 Bento + 分组信箱 + 双列垃圾/回收站 + `#标签/智能体邮箱`；[`OmniAiHubScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/ai/OmniAiHubScreen.kt) 实现无边框提问中枢卡 + 今日晨间简报待跟进列表 + `2×2` 高频智能指令 Bento + 可展开多语气拟稿台；
   - **设置中心（`08.01 / 08.03 / 08.05 / 08.11`）、接入向导（`02.03`）与 People Chat（`11.01 / 11.03`）**：实时过滤设置搜索栏、叠放品牌徽标账户卡、多色圆角图标单行设置项、双列隔离空间选择卡、五档历史窗口与断点回填进度盒、无边框内联代理抽屉及白底联系人顶栏 + 悬浮圆角气泡回复坞。

## 2. 门禁与实机验收结果

- **`.fig` 设计稿同步**：已在 `OmniMail-Mobile.fig` 更新 `02.03`、`08.03`、`08.05`、`11.03` 并新增 `08.11 · 账户独立代理与防泄漏路由抽屉`，导出 PNG 复核通过并执行 `save_document` 落盘，同步更新 [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md)。
- **工程红线核查**：`android/` 下全部 `180` 个手写源码文件严格控制在 `<= 200` 行（`0` 超限、`0` UTF-8 BOM、`0` `OutlinedTextField` 残留）。
- **构建与单测门禁**：`$env:JAVA_HOME="D:\Java21"` 下 `:core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:lintDebug :app:assembleDebug` 全部一次通过（`0` 编译警告与错误）。
- **模拟器全屏高保真走查**：已在 Android 15 模拟器（`emulator-5554`）逐屏安装截图复验浅色/深色双模、读信内联回复展开态、模态写信抽屉、文件夹 Bento、Omni AI 工作台、设置与代理抽屉、`02.03` 接入表单、People Chat 气泡流及 `>=600dp` 折叠屏双栏（`2208x1840`），并在走查后恢复默认视口与浅色模式。

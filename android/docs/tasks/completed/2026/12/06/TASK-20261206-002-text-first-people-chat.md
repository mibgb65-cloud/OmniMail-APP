# TASK-20261206-002：People Chat 极简纯文本流与下挂小附件卡对齐重构（Issue #68）

- **状态**：Completed
- **日期**：2026-12-06
- **分支 / Worktree**：`feat/issue-68-text-first-chat`（`E:\go\new\wails3-v\newui\OmniMail-APP\.task\issue-68-text-first-chat`）
- **实现提交**：随 `feat/issue-68-text-first-chat` 提 PR 合入 `dev`
- **关联文档**：[`PRD.md`](../../../../../product/PRD.md) · [`DESIGN_SPEC.md`](../../../../../architecture/DESIGN_SPEC.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 实际改动

1. **`.fig` 设计稿先行更新落盘**：
   - 更新 `E:\go\高保真设计图\OmniMail\OmniMail-Mobile.fig` 画板 `11 · 对话收件箱与聊天闭环` 中的 `11.01`（浅色极简双行对话列表）、`11.02`（深色极简双行对话列表）与 `11.03`（纯文本气泡流 + 首封内联主题 + 下挂紧凑小矩形附件卡），导出 PNG 视觉核验后执行 `save_document` 保存落盘。
2. **People Chat 极简双行列表与双色未读降噪**：
   - 拆分新增 [`PeopleChatListRows.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/people/PeopleChatListRows.kt) 并重构 [`PeopleChatListScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/people/PeopleChatListScreen.kt)：移除顶部常驻四枚分类胶囊行，在搜索栏右侧提供轻量降噪 `DropdownMenu`（`全部对话 / 仅看未读 / 仅真人与多人讨论 / 仅通知与订阅`），VIP 常驻栏精简为无多余标题的紧凑头像栏，会话行统一为「头像 + 名称/时间 + 单行纯文本 + 未读胶囊」（真人/群聊未读为 `brandAccent` 品牌蓝，通知订阅未读为 `bgSubtle` 静音灰）；
   - 更新 [`PeopleChatAggregator.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/service/PeopleChatAggregator.kt) 生成干净单行摘要（为空时回退邮件主题），并为我方去信自动附加 `↑ ` 前缀，同步补充 [`PrivacyAndBusinessTest.kt`](../../../../../../core/data/src/test/kotlin/app/omnimail/core/data/PrivacyAndBusinessTest.kt) 单元测试。
3. **纯文本对话气泡与气泡下挂小附件卡**：
   - 重构 [`PeopleChatBubbleItems.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/people/PeopleChatBubbleItems.kt) 与 [`PeopleChatDetailScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/people/PeopleChatDetailScreen.kt)：气泡内部仅保留剥离引用后的纯文本（群聊入站保留发件人昵称，仅在话题首次出现或变更时于气泡首行轻量显示邮件主题），将附件芯片移出气泡本体，改为独立紧凑小矩形卡片（`widthIn(min = 196.dp, max = 256.dp)`）紧贴气泡正下方、外置时间戳上方。

## 2. 验证结果

- **Gradle 全量验证门禁**：在 `$env:JAVA_HOME="D:\Java21"` 下执行 `:core:contract:test :core:data:testDebugUnitTest :app:testDebugUnitTest :app:lintDebug :app:assembleDebug` 全部通过（`BUILD SUCCESSFUL`）。
- **工程红线核查**：全部修改与新增 Kotlin 源码文件均 `<= 200` 行且无 UTF-8 BOM。
- **未验证事项**：未启动 Android 模拟器做真机截图安装（组件布局与令牌已严格对齐 `OmniMail-Mobile.fig` 画板 `11.01` ~ `11.03`）。

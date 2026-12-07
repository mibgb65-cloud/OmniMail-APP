# TASK-20261205-011：前台轻量 IMAP IDLE 实时推送、Compose 重组稳定性优化与多态模拟器视觉巡检

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`PRD.md`](../../../../../product/PRD.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`TESTING.md`](../../../../../development/TESTING.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 目标与自主设计决策

1. **前台轻量 IMAP IDLE 实时推送与退后台交接（对标桌面端 24 分钟保活 + 移动功耗约束）**：
   - 新增 [`ImapIdleSession.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/protocol/ImapIdleSession.kt)（RFC 2177）与 [`ForegroundImapIdleManager.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/service/ForegroundImapIdleManager.kt)：仅当应用处于前台可见生命周期（`ON_START`..`ON_STOP`）且未开启模拟离线模式时，为当前活跃空间的在线 IMAP 账号（上限 3 个并发保活连接，自动遵守账户三态代理路由）开启只读 `EXAMINE INBOX` + `IDLE` 监听；
   - 单次 `IDLE` 窗口设为 `24 分钟`（1,440 秒）自动发 `DONE` 续期，捕获 `* <N> EXISTS` 或 `* <N> RECENT` 时防抖合并触发单账号增量拉信；
   - 瞬断采用指数退避（`5s → 15s → 45s → 120s`），鉴权失效（`AUTH_EXPIRED`）或服务端不支持 `IDLE` 时立即停机不空转耗电；
   - 在 [`OmniMailApplication.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/OmniMailApplication.kt) 注册 `ActivityLifecycleCallbacks`，退至后台时立即向活跃通道发送 `DONE` 并关闭底层 Socket，零后台常驻连接，平滑交接给 `WorkManager` 周期增量同步。
2. **Compose 状态与列表重组稳定性治理**：
   - 新增跨模块 Compose 编译器稳定性白名单 [`compose_stability.conf`](../../../../../../compose_stability.conf)（标记 `:core:contract` 纯数据模型与 `java.time.*` 稳定）；
   - 为 [`OmniSessionState.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/state/OmniSessionState.kt)、[`OmniRoute.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/navigation/OmniRoute.kt) 与 [`OmniSessionViewModel.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/state/OmniSessionViewModel.kt) 补齐 `@Immutable` / `@Stable` 语义，并在收件箱与根容器使用 `remember` 收敛未读数与 AI 摘要派生计算，消除 Outbox 跳秒引发的全列表重组。
3. **Android 15 模拟器四模态逐屏自主巡检与精修**：
   - **触控热区清零**：将搜索框高度提升至 `48.dp`，将 `SecondaryTopBar` 返回按钮、`OmniSearchBar` 清除与筛选按钮、`DualPaneNavigationRail` 写信与导航项、`MailDetailScreen` 顶部图标及 `InlineQuickReplyBar` 发送按钮全部升级至 `>= 48dp` 热区；
   - **列表时间戳与紧凑度修复**：修复 [`MailRowItem.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/MailRowItem.kt) 与 [`MailRowChips.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/component/MailRowChips.kt) 因同一 `Row` 双 `weight(1f)` 导致时间戳悬空在行中段及无芯片邮件底部留白过高的问题；
   - **HTML 邮件沙盒表格样式修复**：修复 [`HtmlMailSandboxSanitizer.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/protocol/HtmlMailSandboxSanitizer.kt) 全局 `table { width: 100% }` 与 `th, td { border: 1px solid }` 误伤营销/通知类布局表格（如 Cloudflare 橙色圆角按钮被切裂和套上灰框）的问题，仅对显式带 `border` 属性的数据表格绘制边框；
   - **折叠屏双栏与手势栏精修**：在 [`OmniMailAppRoot.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/OmniMailAppRoot.kt) 双栏分支补齐缺失的 `AnimatedUndoBannerSlot` 撤销/提示横幅，收敛双栏模式下主列表底部多余的 `104.dp` 空白，为嵌入式阅读器拆出独立顶部动作栏避免挤压长标题，并为 `InlineQuickReplyBar` 补齐双栏手势导航条安全内边距；
   - **双模控件对比度、空态与文案清理**：在 [`OmniTheme.kt`](../../../../../../core/designsystem/src/main/kotlin/app/omnimail/core/designsystem/theme/OmniTheme.kt) 映射 `outline = borderStrong` 与 `surfaceContainerHighest = bgSubtle` 解决浅色模式未选中 `Switch` 过淡问题，补齐 `PeopleChatListScreen` 子分类空态卡片，并清理设置子页残留的内部画板编号文案。

## 2. 验证结果

- 新增离线单测 [`ImapIdleAndStabilityTest.kt`](../../../../../../core/data/src/test/kotlin/app/omnimail/core/data/ImapIdleAndStabilityTest.kt)，覆盖 RFC 2177 `IDLE / EXISTS / DONE`、超时保活续期、服务端不支持降级、鉴权失效防空转、瞬断退避及退后台即时 `DONE` 交接；
- 执行 `task android:verify`（`:core:data:testDebugUnitTest` 52 项 + `:app:testDebugUnitTest` 8 项 = **60 项单测全绿**、`:app:lintDebug` 零错误、`:app:assembleDebug` 构建通过）；
- 在 `emulator-5554` 完成浅色模式、深色模式、Gboard 软键盘弹起态及 `2208×1840`（`>=600dp`）折叠屏双栏态实机截图复验，`adb logcat -b crash` 零崩溃，测试后已复位模拟器默认分辨率与浅色模式。

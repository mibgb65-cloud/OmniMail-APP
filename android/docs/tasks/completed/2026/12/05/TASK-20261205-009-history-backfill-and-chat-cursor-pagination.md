# TASK-20261205-009：全量历史邮件分段断点回填与 People Chat 会话游标分页治理

- **状态**：Completed
- **日期**：2026-12-05
- **分支 / Worktree**：`feature/android-client`（`E:\go\new\wails3-v\newui\OmniMail-Android`）
- **关联文档**：[`PRD.md`](../../../../../product/PRD.md) · [`OVERVIEW.md`](../../../../../architecture/OVERVIEW.md) · [`TESTING.md`](../../../../../development/TESTING.md) · [`CURRENT.md`](../../../../../plans/CURRENT.md)

## 1. 实施内容与工程决策（对标桌面端 #48 / #51）

1. **五档同步时间窗与垃圾箱/废纸篓覆盖**：
   - 扩展 `AppSettingsSnapshot.syncWindowDays` 支持 `30`（30天）、`90`（90天）、`180`（180天）、`365`（1年）与 `0`（全部历史），并新增 `backfillIncludeSpamTrash` 开关；
   - 新建 [`SyncAndNotificationSubpage.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/settings/SyncAndNotificationSubpage.kt) 与 [`InboxStatusBanners.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/inbox/InboxStatusBanners.kt)，在设置页与统一收件箱顶部同步展示回填进度条并提供「启动 / 暂停 / 继续」控制。
2. **后台低优先级断点分段静默回填**：
   - 新建 [`ImapHistoryBackfillClient.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/protocol/ImapHistoryBackfillClient.kt)、[`BackfillTransport.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/service/BackfillTransport.kt) 与 [`HistoryBackfillCoordinator.kt`](../../../../../../core/data/src/main/kotlin/app/omnimail/core/data/service/HistoryBackfillCoordinator.kt)（并扩展 JMAP `fetchPage`）；
   - 每个账户与目录的 `BackfillCheckpoint`（含 `uidValidity`、`upperBoundUid`、`jmapPosition`、`completed`）加密持久化于本地 `RecordStore`，支持跨重启恢复与远端 `UIDVALIDITY` 重建自动复位；
   - 严格执行静默入库原则：回填邮件正常走 VIP/黑名单/自动化归类与 FTS4 索引，但绝不触发系统通知或休假自动回复。
3. **People Chat 单调游标分页与联系人定向补齐**：
   - `PeopleDataRepository.loadChatBubblesPage` 实现 `"sortEpochMs:messageId"` 复合游标切片（直聊/群聊默认 50 条、通知收纳默认 20 条）；
   - 升级 [`PeopleChatDetailScreen.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/people/PeopleChatDetailScreen.kt) 与 [`PeopleChatBubbleItems.kt`](../../../../../../app/src/main/kotlin/app/omnimail/android/ui/people/PeopleChatBubbleItems.kt)，向上加载历史页时精确补偿 `LazyListState` 锚点索引防止跳屏，并提供一键按当前联系人（含合并别名）向服务端检索 `FROM / TO` 更早邮件且不污染文件夹主回填游标。

## 2. 验证记录

- 新增 [`HistoryBackfillAndPaginationTest.kt`](../../../../../../core/data/src/test/kotlin/app/omnimail/core/data/HistoryBackfillAndPaginationTest.kt)，全仓单元测试增至 `55` 项（`:core:data` 47 项 + `:app` 8 项）全部通过；
- 全仓手写文件行数检查：`0` 个超过 200 行，`0` 个 UTF-8 BOM；
- 门禁构建：`task android:verify`（含单测、`:app:lintDebug`、`:app:assembleDebug`）全部 `BUILD SUCCESSFUL`。

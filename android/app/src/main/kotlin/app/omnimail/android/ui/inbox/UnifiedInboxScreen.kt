package app.omnimail.android.ui.inbox

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyItemScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material3.*
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.*
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 03.01/02 & 01.04：统一收件箱主屏（虚拟化 LazyColumn、多色品牌矢量胶囊、来源色标胶囊、未读/已读双分组与 22dp 悬浮白板）。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun UnifiedInboxScreen(
    state: OmniSessionUiState,
    isDualPane: Boolean,
    onRefresh: () -> Unit = {},
    onOpenWorkspaceSheet: () -> Unit,
    onOpenSearch: () -> Unit,
    onOpenFilterSheet: () -> Unit,
    onSelectAccount: (String?) -> Unit,
    onSelectSegment: (MailFilterSegment) -> Unit,
    onOpenPeopleChat: () -> Unit,
    onMarkAllRead: () -> Unit,
    onOpenMessage: (String) -> Unit,
    onToggleBatch: (String) -> Unit,
    onClearBatch: () -> Unit,
    onBatchArchive: () -> Unit,
    onBatchDelete: () -> Unit,
    onStarToggle: (String) -> Unit,
    onSwipeArchive: (String) -> Unit,
    onSwipeSnooze: (String) -> Unit,
    onOpenAiHub: () -> Unit,
    onOpenOnboarding: () -> Unit,
    onRepairAccount: (MailAccount) -> Unit,
    onDisableOfflineSimulation: () -> Unit,
    onToggleBackfillPause: () -> Unit = {},
    onNotifyToast: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val clipboard = LocalClipboardManager.current
    val haptics = LocalHapticFeedback.current
    val degradedAccount = remember(state.accounts) {
        state.accounts.firstOrNull { it.syncState == SyncHealthState.DEGRADED || it.syncState == SyncHealthState.AUTH_EXPIRED }
    }
    val unreadCount = remember(state.inboxMessages) { state.inboxMessages.count { it.isUnread } }
    val accountMap = remember(state.accounts) { state.accounts.associateBy { it.id } }
    val (unreadMails, readMails) = remember(state.inboxMessages, state.selectedSegment) {
        if (state.selectedSegment == MailFilterSegment.ALL) {
            val u = state.inboxMessages.filter { it.isUnread }
            val r = state.inboxMessages.filterNot { it.isUnread }
            if (u.isNotEmpty() && r.isNotEmpty()) u to r else state.inboxMessages to emptyList()
        } else state.inboxMessages to emptyList()
    }
    val digestSummary = remember(state.inboxMessages) {
        val unread = state.inboxMessages.filter { it.isUnread }
        if (unread.isEmpty()) "全部邮件已查阅完毕 · 点击向本地加密索引提问"
        else unread.take(2).joinToString("；") { "${it.senderName.substringBefore(" ").trim()}：${it.subject.take(18)}" }
    }
    val workspace = state.activeWorkspace
    val wsName = workspace?.name ?: "工作空间"
    val sheetRadius = OmniTheme.radius.elevatedSheet
    val batchActive = state.batchSelectedIds.isNotEmpty()

    @Composable
    fun LazyItemScope.RenderRow(msg: MailMessage, isLastInSheet: Boolean) {
        val acc = accountMap[msg.accountId]
        val providerLabel = acc?.let { providerShortBrandName(it.provider, it.displayName) }
        val firstTag = msg.labels.firstOrNull()?.take(4)
        val sourceTag = when {
            !firstTag.isNullOrBlank() && !providerLabel.isNullOrBlank() -> "$firstTag · $providerLabel"
            !providerLabel.isNullOrBlank() -> providerLabel
            else -> firstTag
        }
        Column(
            modifier = Modifier.animateItem().fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                .omniSegmentedSheetItem(false, isLastInSheet, colors.bgCard, colors.borderDefault, sheetRadius)
        ) {
            MailRowItem(
                message = msg, isSelected = msg.id in state.batchSelectedIds, batchModeActive = batchActive,
                isActiveInReader = isDualPane && state.activeReaderMessageId == msg.id, sourceTagLabel = sourceTag,
                swipeRightLabel = state.settings.swipeRightActionLabel, swipeLeftLabel = state.settings.swipeLeftActionLabel,
                onClick = { if (batchActive) onToggleBatch(msg.id) else onOpenMessage(msg.id) },
                onLongClick = { haptics.performHapticFeedback(HapticFeedbackType.LongPress); onToggleBatch(msg.id) },
                onStarToggle = { onStarToggle(msg.id) },
                onCopyOtp = { code -> haptics.performHapticFeedback(HapticFeedbackType.LongPress); clipboard.setText(AnnotatedString(code)); onNotifyToast("验证码 $code 已复制到系统剪贴板") },
                onSwipeArchive = { haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove); onSwipeArchive(msg.id) },
                onSwipeSnooze = { haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove); onSwipeSnooze(msg.id) }
            )
            if (!isLastInSheet) HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 63.dp))
        }
    }

    PullToRefreshBox(
        isRefreshing = state.isRefreshing,
        onRefresh = { haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove); onRefresh() },
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas).then(if (isDualPane) Modifier else Modifier.statusBarsPadding())
    ) {
        LazyColumn(modifier = Modifier.fillMaxSize()) {
            if (!isDualPane) {
                item(key = "inbox-header") {
                    WorkspaceHeader(
                        title = "统一收件箱", subtitle = "$wsName · ${state.accounts.size} 个邮箱实时同步",
                        unreadBadgeCount = unreadCount, workspaceAvatarText = wsName.take(1),
                        workspaceAccentHex = workspace?.accentHex ?: "#2563EB",
                        hasSyncIssue = degradedAccount != null || state.settings.offlineModeSimulated,
                        compactMode = false, onWorkspaceClick = onOpenWorkspaceSheet
                    )
                    InboxTopStatusBanners(state.settings.offlineModeSimulated, state.outboxJobs.size, degradedAccount, state.backfillProgress, onDisableOfflineSimulation, onRepairAccount, onToggleBackfillPause)
                    Spacer(Modifier.height(2.dp))
                    OmniSearchBar("", {}, placeholder = "搜索邮件、联系人、附件或全文...", readOnlyTrigger = true, onSearchBarClick = onOpenSearch, onFilterClick = onOpenFilterSheet)
                    AccountBrandPillsRow(state.accounts, state.selectedAccountId, onSelectAccount, totalCountOverride = state.inboxMessages.size)
                    AnimatedContent(targetState = batchActive, label = "inboxTopBanner") { inBatch ->
                        if (inBatch) {
                            BatchSelectionActionBar(state.batchSelectedIds.size, onClearBatch, onMarkAllRead, onBatchArchive, onBatchDelete, onOpenAiHub)
                        } else {
                            AiDigestBanner("Omni AI 今日速览", digestSummary, if (unreadCount > 0) "$unreadCount 封优先待办" else "端侧零上传", onClick = onOpenAiHub)
                        }
                    }
                    Spacer(Modifier.height(6.dp))
                }
            } else {
                item(key = "dual-status") {
                    InboxTopStatusBanners(state.settings.offlineModeSimulated, state.outboxJobs.size, degradedAccount, state.backfillProgress, onDisableOfflineSimulation, onRepairAccount, onToggleBackfillPause)
                    AccountBrandPillsRow(state.accounts, state.selectedAccountId, onSelectAccount, totalCountOverride = state.inboxMessages.size)
                }
            }

            if (state.inboxMessages.isEmpty()) {
                item(key = "inbox-empty") {
                    ElevatedSheetSurface {
                        SegmentedFilterBar(state.selectedSegment, onSelectSegment, onOpenPeopleChat, onMarkAllRead, unreadCount)
                        HorizontalDivider(color = colors.borderDefault)
                        EmptyInboxZeroCard(onPrimaryAction = {
                            if (state.selectedSegment != MailFilterSegment.ALL || state.selectedAccountId != null) {
                                onSelectAccount(null); onSelectSegment(MailFilterSegment.ALL)
                            } else onOpenOnboarding()
                        })
                    }
                }
            } else {
                item(key = "sheet-filter-bar") {
                    Column(
                        modifier = Modifier.fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                            .omniSegmentedSheetItem(true, false, colors.bgCard, colors.borderDefault, sheetRadius)
                    ) {
                        SegmentedFilterBar(state.selectedSegment, onSelectSegment, onOpenPeopleChat, onMarkAllRead, unreadCount)
                        HorizontalDivider(color = colors.borderDefault)
                    }
                }
                itemsIndexed(unreadMails, key = { _, msg -> msg.id }) { idx, msg ->
                    RenderRow(msg, isLastInSheet = readMails.isEmpty() && idx == unreadMails.lastIndex)
                }
                if (readMails.isNotEmpty()) {
                    item(key = "earlier-read-divider") {
                        Column(
                            modifier = Modifier.fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                                .omniSegmentedSheetItem(false, false, colors.bgSurface, colors.borderDefault, sheetRadius)
                        ) {
                            Row(
                                modifier = Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 6.dp),
                                horizontalArrangement = Arrangement.SpaceBetween,
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Text("更早 · 已读信件", style = OmniTheme.typography.microTabular, color = colors.textSecondary)
                                Text("已读 ${readMails.size} 封", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                            }
                            HorizontalDivider(color = colors.borderDefault)
                        }
                    }
                    itemsIndexed(readMails, key = { _, msg -> msg.id }) { idx, msg ->
                        RenderRow(msg, isLastInSheet = idx == readMails.lastIndex)
                    }
                }
            }
            item(key = "dock-clearance") { DockClearanceSpacer(showDockClearance = !isDualPane) }
        }
    }
}

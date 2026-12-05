package app.omnimail.android.ui.inbox

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.designsystem.component.AccountBrandPillsRow
import app.omnimail.core.designsystem.component.AiDigestBanner
import app.omnimail.core.designsystem.component.DockClearanceSpacer
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.MailRowItem
import app.omnimail.core.designsystem.component.OfflineLocalFirstBanner
import app.omnimail.core.designsystem.component.OmniSearchBar
import app.omnimail.core.designsystem.component.SegmentedFilterBar
import app.omnimail.core.designsystem.component.WorkspaceHeader
import app.omnimail.core.designsystem.component.omniSegmentedSheetItem
import app.omnimail.core.designsystem.icon.SyncProblem
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 03.01/02 & 09：统一收件箱主屏（虚拟化 LazyColumn、下拉刷新、多账号胶囊、22dp 悬浮白板与触觉反馈）。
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
    onNotifyToast: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val clipboard = LocalClipboardManager.current
    val haptics = LocalHapticFeedback.current
    val degradedAccount = state.accounts.firstOrNull {
        it.syncState == SyncHealthState.DEGRADED || it.syncState == SyncHealthState.AUTH_EXPIRED
    }
    val workspace = state.activeWorkspace
    val sheetRadius = OmniTheme.radius.elevatedSheet

    PullToRefreshBox(
        isRefreshing = state.isRefreshing,
        onRefresh = {
            haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
            onRefresh()
        },
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()
    ) {
        LazyColumn(modifier = Modifier.fillMaxSize()) {
            item(key = "inbox-header") {
                WorkspaceHeader(
                    title = workspace?.name ?: "统一收件箱",
                    subtitle = workspace?.subtitle ?: "${state.accounts.size} 个邮箱实时同步 · 本地加密",
                    unreadBadgeCount = state.inboxMessages.count { it.isUnread },
                    workspaceAvatarText = workspace?.name?.take(1) ?: "工",
                    workspaceAccentHex = workspace?.accentHex ?: "#2563EB",
                    hasSyncIssue = degradedAccount != null || state.settings.offlineModeSimulated,
                    compactMode = isDualPane,
                    onWorkspaceClick = onOpenWorkspaceSheet
                )
                if (state.settings.offlineModeSimulated) OfflineLocalFirstBanner(state.outboxJobs.size, onDisableOfflineSimulation)
                if (degradedAccount != null) {
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp)
                            .clip(RoundedCornerShape(12.dp)).background(colors.statusWarningBg)
                            .border(1.dp, colors.statusWarning.copy(alpha = 0.4f), RoundedCornerShape(12.dp))
                            .clickable { onRepairAccount(degradedAccount) }.padding(horizontal = 12.dp, vertical = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.Rounded.SyncProblem, null, tint = colors.statusWarning, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("${degradedAccount.displayName}（${degradedAccount.statusNote}）· 点击一键修复凭据", style = OmniTheme.typography.microTabular, color = colors.statusWarning)
                    }
                }
                Spacer(Modifier.height(4.dp))
                OmniSearchBar("", {}, readOnlyTrigger = true, onSearchBarClick = onOpenSearch, onFilterClick = onOpenFilterSheet)
                AccountBrandPillsRow(state.accounts, state.selectedAccountId, onSelectAccount)
                AnimatedContent(targetState = state.batchSelectedIds.isNotEmpty(), label = "inboxTopBanner") { inBatchMode ->
                    if (inBatchMode) {
                        BatchSelectionActionBar(state.batchSelectedIds.size, onClearBatch, onMarkAllRead, onBatchArchive, onBatchDelete, onOpenAiHub)
                    } else {
                        val unread = state.inboxMessages.filter { it.isUnread }
                        val digestSummary = if (unread.isEmpty()) "当前视图无待处理未读信件 · 点击进入跨邮箱溯源问答"
                        else unread.take(2).joinToString(" · ") { "${it.senderName.substringBefore(" ").trim()}：${it.subject.take(18)}" }
                        AiDigestBanner(title = "Omni AI 今日待办提炼", summary = digestSummary, onClick = onOpenAiHub)
                    }
                }
                Spacer(Modifier.height(4.dp))
            }

            if (state.inboxMessages.isEmpty()) {
                item(key = "inbox-empty") {
                    ElevatedSheetSurface {
                        SegmentedFilterBar(state.selectedSegment, onSelectSegment, onOpenPeopleChat, onMarkAllRead)
                        HorizontalDivider(color = colors.borderDefault)
                        EmptyInboxZeroCard(
                            onPrimaryAction = {
                                if (state.selectedSegment != MailFilterSegment.ALL || state.selectedAccountId != null) {
                                    onSelectAccount(null); onSelectSegment(MailFilterSegment.ALL)
                                } else onOpenOnboarding()
                            }
                        )
                    }
                }
            } else {
                item(key = "sheet-filter-bar") {
                    Column(
                        modifier = Modifier.fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                            .omniSegmentedSheetItem(true, false, colors.bgCard, colors.borderDefault, sheetRadius)
                    ) {
                        SegmentedFilterBar(state.selectedSegment, onSelectSegment, onOpenPeopleChat, onMarkAllRead)
                        HorizontalDivider(color = colors.borderDefault)
                    }
                }
                itemsIndexed(state.inboxMessages, key = { _, msg -> msg.id }) { idx, msg ->
                    val isLast = idx == state.inboxMessages.lastIndex
                    Column(
                        modifier = Modifier.animateItem().fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                            .omniSegmentedSheetItem(false, isLast, colors.bgCard, colors.borderDefault, sheetRadius)
                    ) {
                        MailRowItem(
                            message = msg,
                            isSelected = msg.id in state.batchSelectedIds,
                            isActiveInReader = isDualPane && state.activeReaderMessageId == msg.id,
                            swipeRightLabel = state.settings.swipeRightActionLabel,
                            swipeLeftLabel = state.settings.swipeLeftActionLabel,
                            onClick = { if (state.batchSelectedIds.isNotEmpty()) onToggleBatch(msg.id) else onOpenMessage(msg.id) },
                            onLongClick = { haptics.performHapticFeedback(HapticFeedbackType.LongPress); onToggleBatch(msg.id) },
                            onStarToggle = { onStarToggle(msg.id) },
                            onCopyOtp = { code ->
                                haptics.performHapticFeedback(HapticFeedbackType.LongPress)
                                clipboard.setText(AnnotatedString(code))
                                onNotifyToast("验证码 $code 已复制到系统剪贴板")
                            },
                            onSwipeArchive = { haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove); onSwipeArchive(msg.id) },
                            onSwipeSnooze = { haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove); onSwipeSnooze(msg.id) }
                        )
                        if (!isLast) HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 62.dp))
                    }
                }
            }

            item(key = "dock-clearance") {
                DockClearanceSpacer()
            }
        }
    }
}

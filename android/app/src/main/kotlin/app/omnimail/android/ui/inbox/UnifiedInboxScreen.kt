package app.omnimail.android.ui.inbox

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.SyncProblem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.designsystem.component.AccountBrandPillsRow
import app.omnimail.core.designsystem.component.AiDigestBanner
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.MailRowItem
import app.omnimail.core.designsystem.component.OfflineLocalFirstBanner
import app.omnimail.core.designsystem.component.OmniSearchBar
import app.omnimail.core.designsystem.component.SegmentedFilterBar
import app.omnimail.core.designsystem.component.WorkspaceHeader
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 03.01/02 & 09：统一收件箱主屏（浅/深双模、多账号胶囊、AI 提炼条、22dp 悬浮白板、手势与空态）。
 */
@Composable
fun UnifiedInboxScreen(
    state: OmniSessionUiState,
    isDualPane: Boolean,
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
    val degradedAccount = state.accounts.firstOrNull {
        it.syncState == SyncHealthState.DEGRADED || it.syncState == SyncHealthState.AUTH_EXPIRED
    }
    val workspace = state.activeWorkspace

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(colors.bgCanvas)
            .statusBarsPadding()
            .verticalScroll(rememberScrollState())
    ) {
        WorkspaceHeader(
            title = workspace?.name ?: "统一收件箱",
            subtitle = workspace?.subtitle ?: "${state.accounts.size} 个邮箱实时同步 · 本地加密",
            unreadBadgeCount = state.inboxMessages.count { it.isUnread },
            workspaceAvatarText = workspace?.name?.take(1) ?: "工",
            workspaceAccentHex = workspace?.accentHex ?: "#2563EB",
            hasSyncIssue = degradedAccount != null || state.settings.offlineModeSimulated,
            onWorkspaceClick = onOpenWorkspaceSheet
        )

        if (state.settings.offlineModeSimulated) {
            OfflineLocalFirstBanner(
                pendingOutboxCount = state.outboxJobs.size,
                onRetryNetwork = onDisableOfflineSimulation
            )
        }
        if (degradedAccount != null) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 16.dp, vertical = 4.dp)
                    .clip(RoundedCornerShape(12.dp))
                    .background(colors.statusWarningBg)
                    .border(1.dp, colors.statusWarning.copy(alpha = 0.4f), RoundedCornerShape(12.dp))
                    .clickable { onRepairAccount(degradedAccount) }
                    .padding(horizontal = 12.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.SyncProblem, contentDescription = null, tint = colors.statusWarning, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(8.dp))
                Text(
                    text = "${degradedAccount.displayName}（${degradedAccount.statusNote}）· 点击一键修复凭据",
                    style = OmniTheme.typography.microTabular,
                    color = colors.statusWarning
                )
            }
        }

        Spacer(Modifier.height(4.dp))
        OmniSearchBar(
            query = "", onQueryChange = {}, readOnlyTrigger = true,
            onSearchBarClick = onOpenSearch, onFilterClick = onOpenFilterSheet
        )
        AccountBrandPillsRow(state.accounts, state.selectedAccountId, onSelectAccount)

        if (state.batchSelectedIds.isNotEmpty()) {
            BatchSelectionActionBar(
                selectedCount = state.batchSelectedIds.size,
                onClear = onClearBatch,
                onMarkRead = onMarkAllRead,
                onArchive = onBatchArchive,
                onDelete = onBatchDelete,
                onAiSummarizeBatch = onOpenAiHub
            )
        } else {
            AiDigestBanner(
                title = "Omni AI 今日待办提炼",
                summary = "林知夏待中午前确认 24dp 底栏定稿 · PR #418 等待合并审批",
                onClick = onOpenAiHub
            )
        }

        Spacer(Modifier.height(4.dp))
        ElevatedSheetSurface {
            SegmentedFilterBar(state.selectedSegment, onSelectSegment, onOpenPeopleChat, onMarkAllRead)
            HorizontalDivider(color = colors.borderDefault)
            if (state.inboxMessages.isEmpty()) {
                EmptyInboxZeroCard(
                    onPrimaryAction = {
                        if (state.selectedSegment != MailFilterSegment.ALL || state.selectedAccountId != null) {
                            onSelectAccount(null)
                            onSelectSegment(MailFilterSegment.ALL)
                        } else {
                            onOpenOnboarding()
                        }
                    }
                )
            } else {
                state.inboxMessages.forEachIndexed { idx, msg ->
                    MailRowItem(
                        message = msg,
                        isSelected = msg.id in state.batchSelectedIds,
                        isActiveInReader = isDualPane && state.activeReaderMessageId == msg.id,
                        swipeRightLabel = state.settings.swipeRightActionLabel,
                        swipeLeftLabel = state.settings.swipeLeftActionLabel,
                        onClick = {
                            if (state.batchSelectedIds.isNotEmpty()) onToggleBatch(msg.id) else onOpenMessage(msg.id)
                        },
                        onLongClick = { onToggleBatch(msg.id) },
                        onStarToggle = { onStarToggle(msg.id) },
                        onCopyOtp = { code ->
                            clipboard.setText(AnnotatedString(code))
                            onNotifyToast("验证码 $code 已复制到系统剪贴板")
                        },
                        onSwipeArchive = { onSwipeArchive(msg.id) },
                        onSwipeSnooze = { onSwipeSnooze(msg.id) }
                    )
                    if (idx < state.inboxMessages.lastIndex) {
                        HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 62.dp))
                    }
                }
            }
        }
        Spacer(Modifier.height(OmniTheme.spacing.dockBottomClearance))
    }
}

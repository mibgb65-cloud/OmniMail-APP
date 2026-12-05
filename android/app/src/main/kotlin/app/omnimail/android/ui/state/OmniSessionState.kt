package app.omnimail.android.ui.state

import androidx.compose.runtime.Immutable
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.HistoryBackfillProgress
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.MailFolderCounter
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.designsystem.component.OmniRootTab

@Immutable
data class UndoBannerState(
    val text: String,
    val undoMessageIds: List<String> = emptyList()
)

@Immutable
data class OmniSessionUiState(
    val workspaces: List<WorkspaceProfile> = emptyList(),
    val activeWorkspaceId: String = "",
    val accounts: List<MailAccount> = emptyList(),
    val selectedAccountId: String? = null,
    val selectedSegment: MailFilterSegment = MailFilterSegment.ALL,
    val inboxMessages: List<MailMessage> = emptyList(),
    val folderCounters: List<MailFolderCounter> = emptyList(),
    val outboxJobs: List<OutboxJob> = emptyList(),
    val settings: AppSettingsSnapshot = AppSettingsSnapshot(),
    val selectedTab: OmniRootTab = OmniRootTab.INBOX,
    val routeStack: List<OmniScreenRoute> = listOf(OmniScreenRoute.RootTabs),
    val activeReaderMessageId: String? = null,
    val batchSelectedIds: Set<String> = emptySet(),
    val isRefreshing: Boolean = false,
    val isVaultLocked: Boolean = false,
    val showWorkspaceSheet: Boolean = false,
    val repairAccountTarget: MailAccount? = null,
    val displayRateSummary: String = "LTPO 自适应高帧率",
    val backfillProgress: HistoryBackfillProgress = HistoryBackfillProgress(spaceId = ""),
    val undoBanner: UndoBannerState? = null
) {
    val activeWorkspace: WorkspaceProfile?
        get() = workspaces.firstOrNull { it.id == activeWorkspaceId } ?: workspaces.firstOrNull()

    val currentRoute: OmniScreenRoute
        get() = routeStack.lastOrNull() ?: OmniScreenRoute.RootTabs
}

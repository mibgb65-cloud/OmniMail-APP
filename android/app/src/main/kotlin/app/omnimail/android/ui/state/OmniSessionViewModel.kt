package app.omnimail.android.ui.state

import androidx.compose.runtime.Stable
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.core.contract.model.DefaultInboxView
import app.omnimail.core.contract.model.HistoryBackfillRunState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.OmniRootTab
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

@Stable
@OptIn(ExperimentalCoroutinesApi::class)
class OmniSessionViewModel(val bundle: OmniMailRepositoryBundle) : ViewModel() {

    private val _uiState = MutableStateFlow(OmniSessionUiState())
    val uiState: StateFlow<OmniSessionUiState> = _uiState.asStateFlow()

    private val selectedAccountFlow = MutableStateFlow<String?>(null)
    private val selectedSegmentFlow = MutableStateFlow(MailFilterSegment.ALL)

    init {
        observeCoreStreams()
    }

    private fun observeCoreStreams() {
        viewModelScope.launch {
            combine(
                bundle.workspaceAccounts.observeWorkspaces(),
                bundle.workspaceAccounts.observeActiveWorkspaceId(),
                bundle.settingsSecurity.observeSettings()
            ) { workspaces, activeId, settings -> Triple(workspaces, activeId, settings) }
                .catch { }
                .collect { (workspaces, activeId, settings) ->
                    _uiState.update { it.copy(workspaces = workspaces, activeWorkspaceId = activeId, settings = settings) }
                }
        }
        viewModelScope.launch {
            bundle.workspaceAccounts.observeActiveWorkspaceId()
                .flatMapLatest { spaceId ->
                    combine(
                        bundle.workspaceAccounts.observeAccounts(spaceId),
                        bundle.mail.observeFolderCounters(spaceId),
                        bundle.composeOutbox.observeOutboxJobs(spaceId),
                        bundle.mail.observeBackfillProgress(spaceId)
                    ) { accounts, counters, outbox, backfill ->
                        _uiState.update {
                            it.copy(accounts = accounts, folderCounters = counters, outboxJobs = outbox, backfillProgress = backfill)
                        }
                    }
                }
                .catch { }
                .collect { }
        }
        viewModelScope.launch {
            combine(bundle.workspaceAccounts.observeActiveWorkspaceId(), selectedAccountFlow, selectedSegmentFlow) { s, a, seg -> Triple(s, a, seg) }
                .flatMapLatest { (spaceId, accId, seg) -> bundle.mail.observeMessages(spaceId, accId, SystemFolderKind.INBOX, seg) }
                .catch { }
                .collect { messages ->
                    _uiState.update { state ->
                        val readerId = state.activeReaderMessageId?.takeIf { id -> messages.any { it.id == id } } ?: messages.firstOrNull()?.id
                        state.copy(inboxMessages = messages, activeReaderMessageId = readerId)
                    }
                }
        }
    }

    fun selectTab(tab: OmniRootTab) = _uiState.update {
        val route = if (tab == OmniRootTab.INBOX && it.settings.defaultInboxView == DefaultInboxView.PEOPLE_CHAT) {
            listOf(OmniScreenRoute.RootTabs, OmniScreenRoute.PeopleChatList)
        } else listOf(OmniScreenRoute.RootTabs)
        it.copy(selectedTab = tab, routeStack = route, batchSelectedIds = emptySet())
    }

    fun navigateTo(route: OmniScreenRoute) = _uiState.update { it.copy(routeStack = it.routeStack + route, batchSelectedIds = emptySet()) }

    fun navigateBack(): Boolean {
        val cur = _uiState.value
        return when {
            cur.batchSelectedIds.isNotEmpty() -> { _uiState.update { it.copy(batchSelectedIds = emptySet()) }; true }
            cur.routeStack.size > 1 -> { _uiState.update { it.copy(routeStack = it.routeStack.dropLast(1)) }; true }
            cur.selectedTab != OmniRootTab.INBOX -> { _uiState.update { it.copy(selectedTab = OmniRootTab.INBOX) }; true }
            else -> false
        }
    }

    fun openMessage(messageId: String, isDualPane: Boolean) {
        viewModelScope.launch { bundle.mail.toggleRead(listOf(messageId), markUnread = false) }
        _uiState.update { state ->
            if (isDualPane && state.currentRoute == OmniScreenRoute.RootTabs) state.copy(activeReaderMessageId = messageId)
            else state.copy(activeReaderMessageId = messageId, routeStack = state.routeStack + OmniScreenRoute.MailDetail(messageId))
        }
    }

    fun selectAccountFilter(accountId: String?) {
        selectedAccountFlow.value = accountId
        _uiState.update { it.copy(selectedAccountId = accountId, batchSelectedIds = emptySet()) }
    }

    fun selectSegment(segment: MailFilterSegment) {
        selectedSegmentFlow.value = segment
        _uiState.update { it.copy(selectedSegment = segment, batchSelectedIds = emptySet()) }
    }

    fun toggleBatchSelect(messageId: String) = _uiState.update { state ->
        val next = if (messageId in state.batchSelectedIds) state.batchSelectedIds - messageId else state.batchSelectedIds + messageId
        state.copy(batchSelectedIds = next)
    }

    fun clearBatchSelection() = _uiState.update { it.copy(batchSelectedIds = emptySet()) }
    fun setWorkspaceSheetVisible(visible: Boolean) = _uiState.update { it.copy(showWorkspaceSheet = visible) }
    fun openRepairAccount(account: MailAccount?) = _uiState.update { it.copy(repairAccountTarget = account) }
    fun setVaultLocked(locked: Boolean) = _uiState.update { it.copy(isVaultLocked = locked) }
    fun updateDisplayRateSummary(summary: String) = _uiState.update { it.copy(displayRateSummary = summary) }

    fun completeExternalOAuthCallback(callbackUri: String) {
        val spaceId = _uiState.value.activeWorkspaceId.takeIf { it.isNotBlank() } ?: return
        viewModelScope.launch {
            runCatching { bundle.workspaceAccounts.completeOAuthSession(spaceId, "", callbackUri) }
                .onSuccess { acc -> _uiState.update { it.copy(routeStack = listOf(OmniScreenRoute.RootTabs), undoBanner = UndoBannerState("已通过 OAuth2 接入 ${acc.email}")) } }
                .onFailure { err -> postUndoBanner(err.message ?: "OAuth2 授权回调处理失败") }
        }
    }

    fun switchWorkspace(spaceId: String) {
        viewModelScope.launch {
            val target = _uiState.value.workspaces.firstOrNull { it.id == spaceId }
            selectedAccountFlow.value = null
            bundle.workspaceAccounts.switchWorkspace(spaceId)
            _uiState.update {
                it.copy(
                    selectedAccountId = null, showWorkspaceSheet = false,
                    isVaultLocked = target?.isPrivateVault == true && (target.biometricLockEnabled || it.settings.biometricLockEnabled)
                )
            }
        }
    }

    fun postUndoBanner(text: String, undoIds: List<String> = emptyList()) =
        _uiState.update { it.copy(undoBanner = UndoBannerState(text, undoIds), batchSelectedIds = emptySet()) }

    fun toggleBackfillPause() {
        val cur = _uiState.value
        val spaceId = cur.activeWorkspaceId.takeIf { it.isNotBlank() } ?: return
        val shouldPause = cur.backfillProgress.state == HistoryBackfillRunState.RUNNING
        viewModelScope.launch { bundle.mail.setHistoryBackfillPaused(spaceId, shouldPause) }
    }

    fun dismissUndoBanner() = _uiState.update { it.copy(undoBanner = null) }

    fun refreshInbox() {
        val state = _uiState.value
        if (state.isRefreshing || state.activeWorkspaceId.isBlank()) return
        viewModelScope.launch {
            _uiState.update { it.copy(isRefreshing = true) }
            val result = runCatching { bundle.mail.refreshSync(state.activeWorkspaceId, state.selectedAccountId) }
            _uiState.update {
                val msg = result.fold(
                    onSuccess = { count -> if (count > 0) "已增量同步 $count 封新邮件" else "已是最新状态 · 本地加密库已同步" },
                    onFailure = { err -> err.message ?: "同步连接受阻，已保留离线缓存" }
                )
                it.copy(isRefreshing = false, undoBanner = UndoBannerState(msg))
            }
        }
    }

    companion object {
        fun factory(bundle: OmniMailRepositoryBundle): ViewModelProvider.Factory = object : ViewModelProvider.Factory {
            @Suppress("UNCHECKED_CAST")
            override fun <T : ViewModel> create(modelClass: Class<T>): T = OmniSessionViewModel(bundle) as T
        }
    }
}

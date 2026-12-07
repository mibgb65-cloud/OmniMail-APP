package app.omnimail.android.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.ui.Modifier
import app.omnimail.android.ui.ai.OmniAiHubScreen
import app.omnimail.android.ui.automation.AutomationHubScreen
import app.omnimail.android.ui.calendar.CalendarAgendaScreen
import app.omnimail.android.ui.compose.ComposeMailScreen
import app.omnimail.android.ui.compose.OutboxQueueScreen
import app.omnimail.android.ui.contacts.ContactDetailScreen
import app.omnimail.android.ui.contacts.ContactsDirectoryScreen
import app.omnimail.android.ui.detail.MailDetailScreen
import app.omnimail.android.ui.folders.AttachmentVaultScreen
import app.omnimail.android.ui.folders.FolderMessagesScreen
import app.omnimail.android.ui.folders.FoldersHubScreen
import app.omnimail.android.ui.folders.GlobalSearchScreen
import app.omnimail.android.ui.inbox.UnifiedInboxScreen
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.onboarding.OnboardingWizardScreen
import app.omnimail.android.ui.people.PeopleChatDetailScreen
import app.omnimail.android.ui.people.PeopleChatListScreen
import app.omnimail.android.ui.settings.SettingsHomeScreen
import app.omnimail.android.ui.settings.SettingsSubpageScreen
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.android.ui.state.OmniSessionViewModel
import app.omnimail.core.designsystem.component.OmniRootTab
import app.omnimail.core.designsystem.theme.OmniMotion
import kotlinx.coroutines.launch

@Composable
internal fun OmniActiveTabPane(
    state: OmniSessionUiState,
    vm: OmniSessionViewModel,
    isDualPane: Boolean,
    onOpenQuickFilter: () -> Unit
) {
    val scope = rememberCoroutineScope()
    val tabStateHolder = rememberSaveableStateHolder()
    AnimatedContent(
        targetState = state.selectedTab,
        modifier = Modifier.fillMaxSize(),
        transitionSpec = { OmniMotion.tabSwitchTransform(targetState.ordinal >= initialState.ordinal) },
        contentKey = { it.name },
        label = "omniRootTabSwitch"
    ) { tab ->
        tabStateHolder.SaveableStateProvider(tab.name) {
            when (tab) {
                OmniRootTab.INBOX -> UnifiedInboxScreen(
                    state = state,
                    isDualPane = isDualPane,
                    onRefresh = vm::refreshInbox,
                    onOpenWorkspaceSheet = { vm.setWorkspaceSheetVisible(true) },
                    onOpenSearch = { vm.navigateTo(OmniScreenRoute.GlobalSearch()) },
                    onOpenFilterSheet = onOpenQuickFilter,
                    onSelectAccount = vm::selectAccountFilter,
                    onSelectSegment = vm::selectSegment,
                    onOpenPeopleChat = { vm.navigateTo(OmniScreenRoute.PeopleChatList) },
                    onMarkAllRead = {
                        val unreadTargets = if (state.batchSelectedIds.isNotEmpty()) {
                            state.inboxMessages.filter { it.id in state.batchSelectedIds && it.isUnread }.map { it.id }
                        } else {
                            state.inboxMessages.filter { it.isUnread }.map { it.id }
                        }
                        if (unreadTargets.isEmpty()) {
                            vm.postUndoBanner("当前视图已全部是已读状态")
                        } else {
                            scope.launch {
                                vm.bundle.mail.toggleRead(unreadTargets, markUnread = false)
                                vm.postUndoBanner("已将 ${unreadTargets.size} 封未读邮件标为已读")
                            }
                        }
                    },
                    onOpenMessage = { vm.openMessage(it, isDualPane) },
                    onToggleBatch = vm::toggleBatchSelect,
                    onClearBatch = vm::clearBatchSelection,
                    onBatchArchive = {
                        val ids = state.batchSelectedIds.toList()
                        scope.launch { vm.bundle.mail.archiveMessages(ids); vm.postUndoBanner("已批量归档 ${ids.size} 封邮件", ids) }
                    },
                    onBatchDelete = {
                        val ids = state.batchSelectedIds.toList()
                        scope.launch { vm.bundle.mail.moveToTrash(ids); vm.postUndoBanner("已移至废纸篓", ids) }
                    },
                    onStarToggle = { id -> scope.launch { vm.bundle.mail.toggleStar(id) } },
                    onSwipeArchive = { id -> scope.launch { vm.bundle.mail.archiveMessages(listOf(id)); vm.postUndoBanner("邮件已归档", listOf(id)) } },
                    onSwipeSnooze = { id -> scope.launch { vm.bundle.mail.snoozeMessages(listOf(id), "明早 09:00"); vm.postUndoBanner("已设稍后处理（明早 09:00）", listOf(id)) } },
                    onOpenAiHub = { vm.selectTab(OmniRootTab.OMNI_AI) },
                    onOpenOnboarding = { vm.navigateTo(OmniScreenRoute.Onboarding) },
                    onRepairAccount = vm::openRepairAccount,
                    onDisableOfflineSimulation = { scope.launch { vm.bundle.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = false) } } },
                    onToggleBackfillPause = vm::toggleBackfillPause,
                    onNotifyToast = { vm.postUndoBanner(it) }
                )
                OmniRootTab.FOLDERS -> FoldersHubScreen(state, isDualPane, { vm.setWorkspaceSheetVisible(true) }, vm::navigateTo)
                OmniRootTab.OMNI_AI -> OmniAiHubScreen(
                    state = state,
                    bundle = vm.bundle,
                    isDualPane = isDualPane,
                    onOpenWorkspaceSheet = { vm.setWorkspaceSheetVisible(true) },
                    onNotify = { vm.postUndoBanner(it) }
                ) { draft ->
                    vm.navigateTo(OmniScreenRoute.Compose(initialBody = draft))
                }
                OmniRootTab.SETTINGS -> SettingsHomeScreen(state, isDualPane, { vm.setWorkspaceSheetVisible(true) }) { kind ->
                    vm.navigateTo(OmniScreenRoute.SettingsSubpage(kind))
                }
            }
        }
    }
}

@Composable
internal fun OmniSubRoutePane(
    route: OmniScreenRoute,
    state: OmniSessionUiState,
    vm: OmniSessionViewModel,
    isDualPane: Boolean
) {
    val spaceId = state.activeWorkspaceId
    val back = { vm.navigateBack(); Unit }
    when (route) {
        OmniScreenRoute.RootTabs -> Unit
        OmniScreenRoute.Onboarding -> OnboardingWizardScreen(
            spaceId = spaceId,
            repository = vm.bundle.workspaceAccounts,
            onClose = back,
            onNotify = { vm.postUndoBanner(it) },
            onConnected = {
                vm.postUndoBanner("新邮箱账户已接入并完成首次同步")
                vm.navigateBack()
            }
        )
        is OmniScreenRoute.MailDetail -> MailDetailScreen(
            messageId = route.messageId,
            bundle = vm.bundle,
            seedMessage = state.inboxMessages.firstOrNull { it.id == route.messageId },
            onBack = back,
            onOpenFullCompose = { to, sub, body, replyId, accId ->
                vm.navigateTo(OmniScreenRoute.Compose(to, sub, body, replyId, accId))
            },
            onNotify = { vm.postUndoBanner(it) }
        )
        is OmniScreenRoute.Compose -> ComposeMailScreen(spaceId, route, vm.bundle, back, {
            vm.navigateBack(); vm.navigateTo(OmniScreenRoute.Outbox)
        }) { vm.postUndoBanner(it) }
        OmniScreenRoute.Outbox -> OutboxQueueScreen(spaceId, vm.bundle, back) { vm.postUndoBanner(it) }
        is OmniScreenRoute.GlobalSearch -> GlobalSearchScreen(spaceId, vm.bundle, back, initialKeyword = route.initialKeyword) { vm.openMessage(it, isDualPane) }
        is OmniScreenRoute.FolderMessages -> FolderMessagesScreen(spaceId, route.folder, route.title, vm.bundle, back) { vm.openMessage(it, isDualPane) }
        OmniScreenRoute.AttachmentVault -> AttachmentVaultScreen(spaceId, vm.bundle, back, { vm.postUndoBanner(it) }) { vm.openMessage(it, false) }
        OmniScreenRoute.PeopleChatList -> PeopleChatListScreen(spaceId, vm.bundle, back, { vm.navigateTo(OmniScreenRoute.PeopleChatDetail(it)) }) {
            vm.navigateTo(OmniScreenRoute.ContactsDirectory)
        }
        is OmniScreenRoute.PeopleChatDetail -> PeopleChatDetailScreen(spaceId, route.chatThreadId, vm.bundle, back) { vm.postUndoBanner(it) }
        OmniScreenRoute.ContactsDirectory -> ContactsDirectoryScreen(spaceId, vm.bundle, back, { vm.navigateTo(OmniScreenRoute.ContactDetail(it)) }) { vm.postUndoBanner(it) }
        is OmniScreenRoute.ContactDetail -> ContactDetailScreen(spaceId, route.contactId, vm.bundle, back, { to -> vm.navigateTo(OmniScreenRoute.Compose(initialTo = to)) }) { vm.postUndoBanner(it) }
        OmniScreenRoute.CalendarAgenda -> CalendarAgendaScreen(spaceId, vm.bundle, back, { vm.openMessage(it, false) }) { vm.postUndoBanner(it) }
        OmniScreenRoute.AutomationHub -> AutomationHubScreen(spaceId, vm.bundle, back) { vm.postUndoBanner(it) }
        is OmniScreenRoute.SettingsSubpage -> SettingsSubpageScreen(
            kind = route.kind, state = state, bundle = vm.bundle, onBack = back,
            onSwitchSpace = vm::switchWorkspace, onOpenOnboarding = { vm.navigateTo(OmniScreenRoute.Onboarding) },
            onRepairAccount = vm::openRepairAccount, onLockNow = { vm.setVaultLocked(true) },
            onNotify = { vm.postUndoBanner(it) }
        )
    }
}

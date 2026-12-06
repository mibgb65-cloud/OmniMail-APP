package app.omnimail.android.ui

import android.view.WindowManager
import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material3.VerticalDivider
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import app.omnimail.android.di.OmniAppContainer
import app.omnimail.android.ui.detail.MailDetailScreen
import app.omnimail.android.ui.display.omniAdaptiveFrameRate
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.OmniSessionViewModel
import app.omnimail.android.ui.vault.BiometricAuthHelper.findFragmentActivity
import app.omnimail.android.ui.vault.BiometricVaultOverlay
import app.omnimail.android.widget.OmniMailInboxWidgetProvider
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.component.DualPaneNavigationRail
import app.omnimail.core.designsystem.component.FloatingBottomDock
import app.omnimail.core.designsystem.component.OmniRootTab
import app.omnimail.core.designsystem.theme.OmniMailTheme
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * 画板 01.01 ~ 01.04：OmniMail 响应式根容器（Edge-to-Edge、预测返回、共享轴路由转场、<600dp 单栏悬浮底栏、>=600dp 折叠屏双栏、安全锁）。
 */
@Composable
fun OmniMailAppRoot(
    container: OmniAppContainer,
    externalComposeRoute: OmniScreenRoute.Compose? = null,
    onConsumeExternalCompose: () -> Unit = {},
    externalOAuthCallback: String? = null,
    onConsumeOAuthCallback: () -> Unit = {},
    externalOpenMessageId: String? = null,
    onConsumeOpenMessage: () -> Unit = {}
) {
    val vm: OmniSessionViewModel = viewModel(factory = OmniSessionViewModel.factory(container.repositories))
    val state by vm.uiState.collectAsState()
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    var showHomeFilterSheet by remember { mutableStateOf(false) }

    val frameRateModifier = Modifier.omniAdaptiveFrameRate(
        policy = state.settings.refreshRatePolicy,
        navigationPulseKey = Triple(state.selectedTab, state.currentRoute, state.isRefreshing),
        onCapabilitiesUpdated = { caps -> vm.updateDisplayRateSummary(caps.summaryLabel) }
    )

    val protectWindow = state.isVaultLocked || (state.activeWorkspace?.isPrivateVault == true)
    LaunchedEffect(protectWindow) {
        context.findFragmentActivity()?.window?.let { win ->
            if (protectWindow) win.addFlags(WindowManager.LayoutParams.FLAG_SECURE) else win.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }
    val unreadInboxCount = remember(state.inboxMessages) { state.inboxMessages.count { it.isUnread } }
    LaunchedEffect(externalComposeRoute) { externalComposeRoute?.let { vm.navigateTo(it); onConsumeExternalCompose() } }
    LaunchedEffect(externalOAuthCallback) { if (!externalOAuthCallback.isNullOrBlank()) { vm.completeExternalOAuthCallback(externalOAuthCallback); onConsumeOAuthCallback() } }
    LaunchedEffect(externalOpenMessageId) { if (!externalOpenMessageId.isNullOrBlank()) { vm.openMessage(externalOpenMessageId, false); onConsumeOpenMessage() } }
    LaunchedEffect(state.activeWorkspaceId, state.inboxMessages.size, unreadInboxCount, state.settings.maskNotificationPreview) {
        OmniMailInboxWidgetProvider.requestRefresh(context)
    }
    LaunchedEffect(state.undoBanner) { if (state.undoBanner != null) { delay(5000); vm.dismissUndoBanner() } }
    BackHandler(enabled = state.routeStack.size > 1 || state.batchSelectedIds.isNotEmpty() || state.selectedTab != OmniRootTab.INBOX) { vm.navigateBack() }

    OmniMailTheme(themeMode = state.settings.themeMode) {
        val colors = OmniTheme.colors
        AnimatedContent(
            targetState = state.isVaultLocked,
            modifier = frameRateModifier.fillMaxSize().background(colors.bgCanvas),
            transitionSpec = { OmniMotion.vaultLockTransform(locking = targetState) },
            label = "vaultLockTransition"
        ) { locked ->
            if (locked) {
                BiometricVaultOverlay(
                    workspaceName = state.activeWorkspace?.name ?: "私密空间",
                    onUnlockSuccess = { vm.setVaultLocked(false) },
                    onSwitchPublicWorkspace = if (state.activeWorkspaceId != OmniDemoSeed.DEFAULT_SPACE_ID) {
                        { vm.switchWorkspace(OmniDemoSeed.DEFAULT_SPACE_ID); vm.setVaultLocked(false) }
                    } else null
                )
            } else {
                BoxWithConstraints(modifier = Modifier.fillMaxSize().background(colors.bgCanvas)) {
                    val isDualPane = maxWidth >= OmniTheme.touch.dualPaneBreakpoint
                    if (isDualPane) {
                        Row(Modifier.fillMaxSize().statusBarsPadding()) {
                            DualPaneNavigationRail(
                                selectedTab = state.selectedTab,
                                unreadInboxCount = unreadInboxCount,
                                onSelectTab = vm::selectTab,
                                onComposeClick = { vm.navigateTo(OmniScreenRoute.Compose()) }
                            )
                            VerticalDivider(color = colors.borderDefault)
                            Box(Modifier.weight(1f).fillMaxHeight()) {
                                OmniRouteTransitionHost(state.routeStack, Modifier.fillMaxSize()) { frame ->
                                    if (frame.route == OmniScreenRoute.RootTabs && state.selectedTab == OmniRootTab.INBOX) {
                                        val syncIssue = state.settings.offlineModeSimulated || state.accounts.any {
                                            it.syncState == SyncHealthState.DEGRADED || it.syncState == SyncHealthState.AUTH_EXPIRED
                                        }
                                        Column(Modifier.fillMaxSize()) {
                                            DualPaneInboxHeader(
                                                workspaceName = state.activeWorkspace?.name ?: "工作空间",
                                                accountCount = state.accounts.size,
                                                hasSyncIssue = syncIssue,
                                                onWorkspaceClick = { vm.setWorkspaceSheetVisible(true) },
                                                onSearchClick = { vm.navigateTo(OmniScreenRoute.GlobalSearch()) },
                                                onComposeClick = { vm.navigateTo(OmniScreenRoute.Compose()) }
                                            )
                                            Row(Modifier.fillMaxSize().padding(bottom = 8.dp)) {
                                                Box(Modifier.width(OmniTheme.touch.dualPaneMasterWidth).fillMaxHeight()) {
                                                    OmniActiveTabPane(state, vm, isDualPane = true) { showHomeFilterSheet = true }
                                                }
                                                AnimatedContent(
                                                    targetState = state.activeReaderMessageId,
                                                    modifier = Modifier.weight(1f).fillMaxHeight(),
                                                    transitionSpec = { OmniMotion.readerMessageSwitchTransform() },
                                                    label = "dualPaneReaderSwitch"
                                                ) { readerId ->
                                                    MailDetailScreen(
                                                        messageId = readerId, bundle = vm.bundle,
                                                        seedMessage = state.inboxMessages.firstOrNull { it.id == readerId },
                                                        isEmbeddedPane = true, onBack = {},
                                                        onOpenFullCompose = { to, sub, body, replyId, accId ->
                                                            vm.navigateTo(OmniScreenRoute.Compose(to, sub, body, replyId, accId))
                                                        },
                                                        onNotify = { vm.postUndoBanner(it) }
                                                    )
                                                }
                                            }
                                        }
                                    } else if (frame.route == OmniScreenRoute.RootTabs) {
                                        OmniActiveTabPane(state, vm, isDualPane = true) { showHomeFilterSheet = true }
                                    } else {
                                        OmniSubRoutePane(frame.route, state, vm, isDualPane = true)
                                    }
                                }
                                AnimatedUndoBannerSlot(
                                    banner = state.undoBanner, isSubRoute = true,
                                    onUndoIds = { ids -> scope.launch { vm.bundle.mail.undoLastMailAction(ids) } },
                                    onDismiss = vm::dismissUndoBanner,
                                    modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = 20.dp)
                                )
                            }
                        }
                    } else {
                        OmniRouteTransitionHost(state.routeStack) { frame ->
                            if (frame.route == OmniScreenRoute.RootTabs) {
                                OmniActiveTabPane(state, vm, isDualPane = false) { showHomeFilterSheet = true }
                                Column(Modifier.align(Alignment.BottomCenter)) {
                                    AnimatedUndoBannerSlot(
                                        banner = state.undoBanner, isSubRoute = false,
                                        onUndoIds = { ids -> scope.launch { vm.bundle.mail.undoLastMailAction(ids) } },
                                        onDismiss = vm::dismissUndoBanner
                                    )
                                    FloatingBottomDock(
                                        selectedTab = state.selectedTab, unreadInboxCount = unreadInboxCount,
                                        onSelectTab = vm::selectTab, onComposeClick = { vm.navigateTo(OmniScreenRoute.Compose()) }
                                    )
                                }
                            } else {
                                OmniSubRoutePane(frame.route, state, vm, isDualPane = false)
                                AnimatedUndoBannerSlot(
                                    banner = state.undoBanner, isSubRoute = true, onUndoIds = {},
                                    onDismiss = vm::dismissUndoBanner,
                                    modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = 24.dp)
                                )
                            }
                        }
                    }
                }
            }
        }

        OmniGlobalModalSheets(
            state = state,
            vm = vm,
            showHomeFilterSheet = showHomeFilterSheet,
            onDismissHomeFilter = { showHomeFilterSheet = false }
        )
    }
}

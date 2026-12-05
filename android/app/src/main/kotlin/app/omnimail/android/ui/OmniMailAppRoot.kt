package app.omnimail.android.ui

import android.view.WindowManager
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.material3.VerticalDivider
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.SideEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import app.omnimail.android.di.OmniAppContainer
import app.omnimail.android.ui.detail.MailDetailScreen
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.OmniSessionViewModel
import app.omnimail.android.ui.vault.BiometricAuthHelper.findFragmentActivity
import app.omnimail.android.ui.vault.BiometricVaultOverlay
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.component.DualPaneNavigationRail
import app.omnimail.core.designsystem.component.FloatingBottomDock
import app.omnimail.core.designsystem.component.OmniRootTab
import app.omnimail.core.designsystem.component.UndoSnackbarBar
import app.omnimail.core.designsystem.theme.OmniMailTheme
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * 画板 01.01 ~ 01.04：OmniMail 响应式根容器（Edge-to-Edge、预测返回、<600dp 单栏悬浮底栏、>=600dp 折叠屏双栏、安全锁）。
 */
@Composable
fun OmniMailAppRoot(
    container: OmniAppContainer,
    externalComposeRoute: OmniScreenRoute.Compose? = null,
    onConsumeExternalCompose: () -> Unit = {}
) {
    val vm: OmniSessionViewModel = viewModel(factory = OmniSessionViewModel.factory(container.repositories))
    val state by vm.uiState.collectAsState()
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    var showHomeFilterSheet by remember { mutableStateOf(false) }

    val protectWindow = state.isVaultLocked || (state.activeWorkspace?.isPrivateVault == true)
    SideEffect {
        context.findFragmentActivity()?.window?.let { win ->
            if (protectWindow) win.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
            else win.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
        }
    }

    LaunchedEffect(externalComposeRoute) {
        if (externalComposeRoute != null) {
            vm.navigateTo(externalComposeRoute)
            onConsumeExternalCompose()
        }
    }

    LaunchedEffect(state.undoBanner) {
        if (state.undoBanner != null) {
            delay(5000)
            vm.dismissUndoBanner()
        }
    }

    BackHandler(enabled = state.routeStack.size > 1 || state.batchSelectedIds.isNotEmpty() || state.selectedTab != OmniRootTab.INBOX) {
        vm.navigateBack()
    }

    OmniMailTheme(themeMode = state.settings.themeMode) {
        val colors = OmniTheme.colors
        if (state.isVaultLocked) {
            BiometricVaultOverlay(
                workspaceName = state.activeWorkspace?.name ?: "私密空间",
                onUnlockSuccess = { vm.setVaultLocked(false) },
                onSwitchPublicWorkspace = if (state.activeWorkspaceId != OmniDemoSeed.DEFAULT_SPACE_ID) {
                    { vm.switchWorkspace(OmniDemoSeed.DEFAULT_SPACE_ID); vm.setVaultLocked(false) }
                } else null
            )
            return@OmniMailTheme
        }

        BoxWithConstraints(modifier = Modifier.fillMaxSize().background(colors.bgCanvas)) {
            val isDualPane = maxWidth >= OmniTheme.touch.dualPaneBreakpoint
            val route = state.currentRoute

            if (isDualPane) {
                Row(Modifier.fillMaxSize().statusBarsPadding()) {
                    DualPaneNavigationRail(
                        selectedTab = state.selectedTab,
                        unreadInboxCount = state.inboxMessages.count { it.isUnread },
                        onSelectTab = vm::selectTab,
                        onComposeClick = { vm.navigateTo(OmniScreenRoute.Compose()) }
                    )
                    VerticalDivider(color = colors.borderDefault)
                    if (route == OmniScreenRoute.RootTabs && state.selectedTab == OmniRootTab.INBOX) {
                        Box(Modifier.width(OmniTheme.touch.dualPaneMasterWidth).fillMaxHeight()) {
                            OmniActiveTabPane(state, vm, isDualPane = true) { showHomeFilterSheet = true }
                        }
                        VerticalDivider(color = colors.borderDefault)
                        Box(Modifier.weight(1f).fillMaxHeight()) {
                            MailDetailScreen(
                                messageId = state.activeReaderMessageId,
                                bundle = vm.bundle,
                                isEmbeddedPane = true,
                                onBack = {},
                                onOpenFullCompose = { to, sub, body, replyId, accId ->
                                    vm.navigateTo(OmniScreenRoute.Compose(to, sub, body, replyId, accId))
                                },
                                onNotify = { vm.postUndoBanner(it) }
                            )
                        }
                    } else {
                        Box(Modifier.weight(1f).fillMaxHeight()) {
                            if (route == OmniScreenRoute.RootTabs) {
                                OmniActiveTabPane(state, vm, isDualPane = true) { showHomeFilterSheet = true }
                            } else {
                                OmniSubRoutePane(route, state, vm, isDualPane = true)
                            }
                        }
                    }
                }
            } else {
                Box(Modifier.fillMaxSize()) {
                    if (route == OmniScreenRoute.RootTabs) {
                        OmniActiveTabPane(state, vm, isDualPane = false) { showHomeFilterSheet = true }
                        Column(Modifier.align(Alignment.BottomCenter)) {
                            state.undoBanner?.let { banner ->
                                UndoSnackbarBar(
                                    message = banner.text,
                                    actionLabel = if (banner.undoMessageIds.isNotEmpty()) "撤销" else "关闭",
                                    onUndo = {
                                        if (banner.undoMessageIds.isNotEmpty()) {
                                            scope.launch { vm.bundle.mail.undoLastMailAction(banner.undoMessageIds) }
                                        }
                                    },
                                    onDismiss = vm::dismissUndoBanner
                                )
                            }
                            FloatingBottomDock(
                                selectedTab = state.selectedTab,
                                unreadInboxCount = state.inboxMessages.count { it.isUnread },
                                onSelectTab = vm::selectTab,
                                onComposeClick = { vm.navigateTo(OmniScreenRoute.Compose()) }
                            )
                        }
                    } else {
                        OmniSubRoutePane(route, state, vm, isDualPane = false)
                        state.undoBanner?.let { banner ->
                            UndoSnackbarBar(
                                message = banner.text,
                                actionLabel = "知道了",
                                onUndo = {},
                                onDismiss = vm::dismissUndoBanner,
                                modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = 24.dp)
                            )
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

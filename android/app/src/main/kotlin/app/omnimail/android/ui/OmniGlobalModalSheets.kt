package app.omnimail.android.ui

import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import app.omnimail.android.ui.folders.AdvancedFilterBottomSheet
import app.omnimail.android.ui.inbox.WorkspaceSwitcherSheet
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.android.ui.state.OmniSessionViewModel
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.designsystem.component.SyncDegradedSheet
import kotlinx.coroutines.launch

/**
 * 根容器全局抽屉层（工作区切换抽屉、局部异常账号凭据修复抽屉、首页快捷组合筛选抽屉）。
 */
@Composable
internal fun OmniGlobalModalSheets(
    state: OmniSessionUiState,
    vm: OmniSessionViewModel,
    showHomeFilterSheet: Boolean,
    onDismissHomeFilter: () -> Unit
) {
    val scope = rememberCoroutineScope()

    if (state.showWorkspaceSheet) {
        WorkspaceSwitcherSheet(
            workspaces = state.workspaces,
            activeWorkspaceId = state.activeWorkspaceId,
            accounts = state.accounts,
            onSelectWorkspace = vm::switchWorkspace,
            onCreatePrivateWorkspace = {
                scope.launch {
                    runCatching {
                        vm.bundle.workspaceAccounts.createWorkspace(
                            name = "加密私密空间 ${state.workspaces.size + 1}",
                            isPrivateVault = true
                        )
                    }.onSuccess {
                        vm.setWorkspaceSheetVisible(false)
                        vm.postUndoBanner("独立 SQLite 私密空间已创建")
                    }.onFailure { err ->
                        vm.postUndoBanner(err.message ?: "新建空间未通过校验")
                    }
                }
            },
            onAddAccount = {
                vm.setWorkspaceSheetVisible(false)
                vm.navigateTo(OmniScreenRoute.Onboarding)
            },
            onRepairAccount = { acc ->
                vm.setWorkspaceSheetVisible(false)
                vm.openRepairAccount(acc)
            },
            onDismiss = { vm.setWorkspaceSheetVisible(false) }
        )
    }

    state.repairAccountTarget?.let { acc ->
        SyncDegradedSheet(
            account = acc,
            onRepairSubmit = { secret ->
                scope.launch {
                    runCatching {
                        vm.bundle.workspaceAccounts.repairAccountCredential(acc.id, secret)
                    }.onSuccess { passed ->
                        if (passed) {
                            vm.openRepairAccount(null)
                            vm.postUndoBanner("${acc.displayName} 凭据已修复并恢复实时同步")
                        } else {
                            vm.postUndoBanner("凭据校验未通过，请输入至少 6 位有效授权码")
                        }
                    }.onFailure { err ->
                        vm.postUndoBanner(err.message ?: "凭据校验未通过，请输入至少 6 位有效授权码")
                    }
                }
            },
            onDismiss = { vm.openRepairAccount(null) }
        )
    }

    if (showHomeFilterSheet) {
        AdvancedFilterBottomSheet(
            unreadOnly = state.selectedSegment == MailFilterSegment.UNREAD,
            starredOnly = state.selectedSegment == MailFilterSegment.STARRED,
            hasAttachmentOnly = state.selectedSegment == MailFilterSegment.ATTACHMENTS,
            vipOnly = false,
            onUpdate = { u, s, a, _ ->
                val seg = when {
                    u -> MailFilterSegment.UNREAD
                    s -> MailFilterSegment.STARRED
                    a -> MailFilterSegment.ATTACHMENTS
                    else -> MailFilterSegment.ALL
                }
                vm.selectSegment(seg)
            },
            onDismiss = onDismissHomeFilter
        )
    }
}

package app.omnimail.android.ui.settings

import androidx.compose.foundation.background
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.Fingerprint
import androidx.compose.material.icons.rounded.Info
import app.omnimail.core.designsystem.icon.ManageAccounts
import app.omnimail.core.designsystem.icon.NotificationsActive
import app.omnimail.core.designsystem.icon.Palette
import app.omnimail.core.designsystem.icon.Storage
import app.omnimail.core.designsystem.icon.Swipe
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import app.omnimail.android.BuildConfig
import app.omnimail.android.ui.navigation.SettingsSubpageKind
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.model.formatSyncWindowLabel
import app.omnimail.core.designsystem.component.DockClearanceSpacer
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.WorkspaceHeader
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 08.01/02：Tab 4 设置主页，分组呈现全部 8 个可交互设置子页面入口。
 */
@Composable
fun SettingsHomeScreen(
    state: OmniSessionUiState,
    isDualPane: Boolean = false,
    onOpenWorkspaceSheet: () -> Unit,
    onOpenSubpage: (SettingsSubpageKind) -> Unit
) {
    val colors = OmniTheme.colors
    val ws = state.activeWorkspace
    val themeName = when (state.settings.themeMode) {
        ThemeMode.SYSTEM -> "跟随系统"
        ThemeMode.LIGHT -> "浅色模式"
        ThemeMode.DARK -> "深色模式"
    }

    Column(
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas)
            .statusBarsPadding().verticalScroll(rememberScrollState())
    ) {
        WorkspaceHeader(
            title = "设置与安全中心",
            subtitle = "${ws?.name ?: "工作空间"} · ${state.accounts.size} 个账号 · $themeName",
            workspaceAvatarText = ws?.name?.take(1) ?: "工",
            workspaceAccentHex = ws?.accentHex ?: "#2563EB",
            compactMode = isDualPane,
            onWorkspaceClick = onOpenWorkspaceSheet
        )

        ElevatedSheetSurface {
            Column(Modifier.padding(vertical = 6.dp)) {
                GroupCaption("账户、外观与收发体验")
                SettingsEntryRow(Icons.Rounded.ManageAccounts, SettingsSubpageKind.ACCOUNTS_SPACES, "${state.workspaces.size} 个空间") {
                    onOpenSubpage(SettingsSubpageKind.ACCOUNTS_SPACES)
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 56.dp))
                SettingsEntryRow(Icons.Rounded.Palette, SettingsSubpageKind.APPEARANCE, themeName) {
                    onOpenSubpage(SettingsSubpageKind.APPEARANCE)
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 56.dp))
                SettingsEntryRow(Icons.Rounded.NotificationsActive, SettingsSubpageKind.SYNC_NOTIFICATIONS, formatSyncWindowLabel(state.settings.syncWindowDays)) {
                    onOpenSubpage(SettingsSubpageKind.SYNC_NOTIFICATIONS)
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 56.dp))
                SettingsEntryRow(Icons.Rounded.Swipe, SettingsSubpageKind.COMPOSE_GESTURES, "${state.settings.undoSendWindowSeconds}s 撤回") {
                    onOpenSubpage(SettingsSubpageKind.COMPOSE_GESTURES)
                }
            }
        }

        Spacer(Modifier.height(12.dp))
        ElevatedSheetSurface {
            Column(Modifier.padding(vertical = 6.dp)) {
                GroupCaption("AI 隐私、硬件安全锁与系统集成")
                SettingsEntryRow(Icons.Rounded.AutoAwesome, SettingsSubpageKind.OMNI_AI_TRANSLATION, "5步守卫") {
                    onOpenSubpage(SettingsSubpageKind.OMNI_AI_TRANSLATION)
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 56.dp))
                SettingsEntryRow(
                    icon = Icons.Rounded.Fingerprint,
                    kind = SettingsSubpageKind.PRIVACY_VAULT,
                    trailingValue = if (state.settings.biometricLockEnabled) "已启用" else "可开启"
                ) {
                    onOpenSubpage(SettingsSubpageKind.PRIVACY_VAULT)
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 56.dp))
                SettingsEntryRow(Icons.Rounded.Storage, SettingsSubpageKind.STORAGE_WIDGET, "${ws?.localCacheMegabytes ?: 184} MB") {
                    onOpenSubpage(SettingsSubpageKind.STORAGE_WIDGET)
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 56.dp))
                SettingsEntryRow(Icons.Rounded.Info, SettingsSubpageKind.ABOUT_DIAGNOSTICS, "v${BuildConfig.VERSION_NAME}") {
                    onOpenSubpage(SettingsSubpageKind.ABOUT_DIAGNOSTICS)
                }
            }
        }
        DockClearanceSpacer(showDockClearance = !isDualPane)
    }
}

@Composable
private fun GroupCaption(text: String) {
    Text(
        text = text,
        style = OmniTheme.typography.microTabular,
        color = OmniTheme.colors.textMuted,
        modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
    )
}

@Composable
private fun SettingsEntryRow(
    icon: ImageVector,
    kind: SettingsSubpageKind,
    trailingValue: String,
    onClick: () -> Unit
) {
    val colors = OmniTheme.colors
    Row(
        modifier = Modifier.fillMaxWidth().clickable(onClick = onClick).padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(Modifier.size(34.dp).clip(RoundedCornerShape(10.dp)).background(colors.bgSelected), contentAlignment = Alignment.Center) {
            Icon(icon, contentDescription = kind.title, tint = colors.brandAccent, modifier = Modifier.size(18.dp))
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(kind.title, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
            Text(kind.subtitle, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 1)
        }
        Text(trailingValue, style = OmniTheme.typography.microTabular, color = colors.brandAccent)
        Spacer(Modifier.width(4.dp))
        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = colors.textMuted, modifier = Modifier.size(18.dp))
    }
}

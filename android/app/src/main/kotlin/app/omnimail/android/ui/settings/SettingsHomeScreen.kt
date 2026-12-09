package app.omnimail.android.ui.settings

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.Info
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.BuildConfig
import app.omnimail.android.ui.navigation.SettingsSubpageKind
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.model.formatSyncWindowLabel
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme

private data class SettingsItemSpec(
    val kind: SettingsSubpageKind,
    val icon: ImageVector,
    val iconTint: Color,
    val tileBg: Color,
    val trailing: String,
    val highlightGreen: Boolean = false
)

/**
 * 画板 08.01：设置主页（独立账户与空间大卡 + 多色圆角图标单行分组卡片 + 实时检索过滤）。
 */
@Composable
fun SettingsHomeScreen(
    state: OmniSessionUiState,
    isDualPane: Boolean = false,
    onOpenWorkspaceSheet: () -> Unit,
    onOpenSubpage: (SettingsSubpageKind) -> Unit
) {
    val colors = OmniTheme.colors
    val isDark = colors.isDark
    val ws = state.activeWorkspace
    var query by remember { mutableStateOf("") }
    val themeName = when (state.settings.themeMode) {
        ThemeMode.SYSTEM -> "跟随系统"
        ThemeMode.LIGHT -> "亮色"
        ThemeMode.DARK -> "深色"
    }
    val q = query.trim()
    fun matches(kind: SettingsSubpageKind): Boolean =
        q.isBlank() || kind.title.contains(q, true) || kind.subtitle.contains(q, true)

    val prefItems = listOf(
        SettingsItemSpec(SettingsSubpageKind.APPEARANCE, Icons.Rounded.Palette, colors.brandAccent, colors.bgSelected, themeName),
        SettingsItemSpec(SettingsSubpageKind.SYNC_NOTIFICATIONS, Icons.Rounded.NotificationsActive, Color(0xFFD97706), if (isDark) Color(0xFF3F2B12) else Color(0xFFFEF3C7), "已开启 · ${formatSyncWindowLabel(state.settings.syncWindowDays)}"),
        SettingsItemSpec(SettingsSubpageKind.COMPOSE_GESTURES, Icons.Rounded.Edit, colors.statusSuccess, if (isDark) Color(0xFF0E2E22) else Color(0xFFDCFCE7), "${state.settings.undoSendWindowSeconds}s 撤回")
    ).filter { matches(it.kind) }

    val securityItems = listOf(
        SettingsItemSpec(SettingsSubpageKind.OMNI_AI_TRANSLATION, Icons.Rounded.AutoAwesome, colors.brandAi, colors.bgAiSurface, state.settings.aiGatewayProvider.take(10)),
        SettingsItemSpec(SettingsSubpageKind.PRIVACY_VAULT, Icons.Rounded.Shield, Color(0xFF4F46E5), if (isDark) Color(0xFF1E1B4B) else Color(0xFFEEF2FF), if (state.settings.biometricLockEnabled) "保护中" else "可开启", highlightGreen = state.settings.biometricLockEnabled),
        SettingsItemSpec(SettingsSubpageKind.STORAGE_WIDGET, Icons.Rounded.Storage, Color(0xFF0284C7), if (isDark) Color(0xFF0C2D48) else Color(0xFFE0F2FE), "${ws?.localCacheMegabytes ?: 184} MB")
    ).filter { matches(it.kind) }

    val cardShape = RoundedCornerShape(18.dp)
    val pill = RoundedCornerShape(OmniTheme.radius.pill)

    Column(
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas)
            .statusBarsPadding().verticalScroll(rememberScrollState())
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 6.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text("设置", style = OmniTheme.typography.pageTitle.copy(fontSize = 24.sp, fontWeight = FontWeight.Bold), color = colors.textInk)
            Spacer(Modifier.weight(1f))
            Row(
                modifier = Modifier.shadow(if (isDark) 0.dp else 1.5.dp, pill, clip = false)
                    .clip(pill).background(colors.bgCard).border(1.dp, colors.borderDefault, pill)
                    .clickable(onClick = onOpenWorkspaceSheet).padding(horizontal = 11.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(5.dp)
            ) {
                Box(Modifier.size(6.dp).clip(CircleShape).background(colors.statusSuccess))
                Text("本地优先 · 零云端", fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary)
            }
        }
        OmniSearchBar(query = query, onQueryChange = { query = it }, placeholder = "搜索设置项...")
        Spacer(Modifier.height(8.dp))

        if (matches(SettingsSubpageKind.ACCOUNTS_SPACES)) {
            Row(
                modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth()
                    .shadow(if (isDark) 0.dp else 2.dp, cardShape, clip = false)
                    .clip(cardShape).background(colors.bgCard).border(1.dp, colors.borderDefault, cardShape)
                    .clickable { onOpenSubpage(SettingsSubpageKind.ACCOUNTS_SPACES) }
                    .padding(horizontal = 14.dp, vertical = 14.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(Modifier.size(42.dp).clip(RoundedCornerShape(12.dp)).background(colors.bgSelected), contentAlignment = Alignment.Center) {
                    Icon(Icons.Rounded.Layers, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(22.dp))
                }
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text("邮箱账户与隔离空间", fontSize = 15.5.sp, fontWeight = FontWeight.Bold, color = colors.textInk)
                    Spacer(Modifier.height(2.dp))
                    Text("${ws?.name ?: "工作空间"} · ${state.accounts.size} 个邮箱在线", fontSize = 12.5.sp, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
                    state.accounts.map { it.provider }.distinct().take(3).forEach { prov ->
                        ProviderBrandTile(provider = prov, size = 24.dp, cornerRadius = 7.dp)
                    }
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = colors.textMuted, modifier = Modifier.size(18.dp))
                }
            }
            Spacer(Modifier.height(14.dp))
        }

        if (prefItems.isNotEmpty()) {
            Text("偏好与阅读体验", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary, modifier = Modifier.padding(horizontal = 20.dp, vertical = 4.dp))
            SettingsGroupCard(prefItems, onOpenSubpage)
            Spacer(Modifier.height(14.dp))
        }
        if (securityItems.isNotEmpty()) {
            Text("智能与隐私安全", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary, modifier = Modifier.padding(horizontal = 20.dp, vertical = 4.dp))
            SettingsGroupCard(securityItems, onOpenSubpage)
            Spacer(Modifier.height(14.dp))
        }
        if (matches(SettingsSubpageKind.ABOUT_DIAGNOSTICS)) {
            SettingsGroupCard(
                listOf(SettingsItemSpec(SettingsSubpageKind.ABOUT_DIAGNOSTICS, Icons.Rounded.Info, colors.textSecondary, colors.bgSubtle, "v${BuildConfig.VERSION_NAME}")),
                onOpenSubpage
            )
        }
        DockClearanceSpacer(showDockClearance = !isDualPane)
    }
}

@Composable
private fun SettingsGroupCard(items: List<SettingsItemSpec>, onOpen: (SettingsSubpageKind) -> Unit) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(18.dp)
    Column(
        modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth()
            .shadow(if (colors.isDark) 0.dp else 1.5.dp, shape, clip = false)
            .clip(shape).background(colors.bgCard).border(1.dp, colors.borderDefault, shape)
    ) {
        items.forEachIndexed { idx, spec ->
            Row(
                modifier = Modifier.fillMaxWidth().height(52.dp).clickable { onOpen(spec.kind) }.padding(horizontal = 14.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(Modifier.size(32.dp).clip(RoundedCornerShape(9.dp)).background(spec.tileBg), contentAlignment = Alignment.Center) {
                    Icon(spec.icon, contentDescription = spec.kind.title, tint = spec.iconTint, modifier = Modifier.size(17.dp))
                }
                Spacer(Modifier.width(12.dp))
                Text(spec.kind.title, fontSize = 14.5.sp, fontWeight = FontWeight.Medium, color = colors.textInk, modifier = Modifier.weight(1f))
                Text(spec.trailing, fontSize = 13.sp, fontWeight = if (spec.highlightGreen) FontWeight.SemiBold else FontWeight.Normal, color = if (spec.highlightGreen) colors.statusSuccess else colors.textSecondary)
                Spacer(Modifier.width(4.dp))
                Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = colors.textMuted, modifier = Modifier.size(18.dp))
            }
            if (idx < items.lastIndex) HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(start = 58.dp, end = 14.dp))
        }
    }
}

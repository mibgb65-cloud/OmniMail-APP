package app.omnimail.android.ui.settings

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.DefaultInboxView
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.03 ~ 08.06 & 10.02：设置子页前半组（账户与空间、通用外观、同步与脱敏通知预览、写信与手势）。
 */
@Composable
internal fun AccountsAndSpacesSubpage(
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    onSwitchSpace: (String) -> Unit,
    onOpenOnboarding: () -> Unit,
    onRepairAccount: (MailAccount) -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("本地物理隔离工作空间", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        state.workspaces.forEach { ws ->
            val sel = ws.id == state.activeWorkspaceId
            Row(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp))
                    .background(if (sel) colors.bgSelected else colors.bgSurface)
                    .clickable { onSwitchSpace(ws.id) }.padding(12.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Column(Modifier.weight(1f)) {
                    Text(ws.name, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                    Text("${ws.subtitle} · 缓存 ${ws.localCacheMegabytes}MB", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
                Text(if (sel) "当前空间" else "切换", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            }
        }
        HorizontalDivider(color = colors.borderDefault)
        Text("当前空间已绑定邮箱（${state.accounts.size}）", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        state.accounts.forEach { acc ->
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface).padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                ProviderBrandBadge(acc.provider)
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f)) {
                    Text("${acc.displayName} · ${acc.email}", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                    Text(acc.statusNote, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
                Text("修复", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable { onRepairAccount(acc) }.padding(6.dp))
                Text("移除", style = OmniTheme.typography.microTabular, color = colors.statusDanger, modifier = Modifier.clickable {
                    scope.launch { bundle.workspaceAccounts.removeAccount(acc.id); onNotify("已从当前空间移除账户") }
                }.padding(6.dp))
            }
        }
        Box(Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable(onClick = onOpenOnboarding), contentAlignment = Alignment.Center) {
            Text("＋ 接入新邮箱账户", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
    }
}

@Composable
internal fun AppearanceSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("主题色模式（实时切换 44 项 DTCG 令牌）", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(ThemeMode.SYSTEM to "跟随系统", ThemeMode.LIGHT to "浅色模式", ThemeMode.DARK to "深色模式").forEach { (mode, label) ->
                val active = state.settings.themeMode == mode
                Box(
                    modifier = Modifier.weight(1f).clip(RoundedCornerShape(10.dp))
                        .background(if (active) colors.brandPrimary else colors.bgSurface)
                        .clickable { scope.launch { bundle.settingsSecurity.updateThemeMode(mode) } }.padding(vertical = 10.dp),
                    contentAlignment = Alignment.Center
                ) { Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textInk) }
            }
        }
        HorizontalDivider(color = colors.borderDefault)
        Text("启动默认收件视图", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(DefaultInboxView.UNIFIED to "统一收件箱", DefaultInboxView.PEOPLE_CHAT to "对话收件箱").forEach { (view, label) ->
                val active = state.settings.defaultInboxView == view
                Box(
                    modifier = Modifier.weight(1f).clip(RoundedCornerShape(10.dp))
                        .background(if (active) colors.bgSelected else colors.bgSurface)
                        .border(1.dp, if (active) colors.borderSelected else colors.borderDefault, RoundedCornerShape(10.dp))
                        .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(defaultInboxView = view) } } }.padding(vertical = 10.dp),
                    contentAlignment = Alignment.Center
                ) { Text(label, style = OmniTheme.typography.subjectEmphasis, color = if (active) colors.brandAccent else colors.textBody) }
            }
        }
    }
}

@Composable
internal fun SyncAndNotificationSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val masked = state.settings.maskNotificationPreview
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("本地同步窗口：最近 ${state.settings.syncWindowDays} 天", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(30, 90, 365).forEach { days ->
                val active = state.settings.syncWindowDays == days
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) colors.brandPrimary else colors.bgSurface)
                    .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(syncWindowDays = days) } } }.padding(vertical = 8.dp), contentAlignment = Alignment.Center) {
                    Text("$days 天", style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textInk)
                }
            }
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("模拟离线 Local-First 弱网横幅", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
            Switch(checked = state.settings.offlineModeSimulated, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = v) } } })
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("私密空间锁屏通知正文脱敏（画板 10.02）", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
            Switch(checked = masked, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(maskNotificationPreview = v) } } })
        }
        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(14.dp)) {
            Text("系统锁屏通知实时预览", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            Spacer(Modifier.height(4.dp))
            Text(if (masked) "OmniMail 私密空间 · 收到 1 封新加密邮件" else "林知夏：OmniMail 2.0 移动端统一首页走查", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
            Text(if (masked) "已隐藏发件人与邮件摘要，验证指纹后可查看" else "请中午前确认 24dp 毛玻璃底栏交互参数...", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
        }
    }
}

@Composable
internal fun ComposeGesturesSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("发信可撤回缓冲窗口", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(5, 10, 20).forEach { sec ->
                val active = state.settings.undoSendWindowSeconds == sec
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) colors.brandPrimary else colors.bgSurface)
                    .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(undoSendWindowSeconds = sec) } } }.padding(vertical = 8.dp), contentAlignment = Alignment.Center) {
                    Text("$sec 秒撤回", style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textInk)
                }
            }
        }
        Text("列表右滑动作：${state.settings.swipeRightActionLabel} · 左滑动作：${state.settings.swipeLeftActionLabel}", style = OmniTheme.typography.bodyReading, color = colors.textBody)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf("归档" to "稍后处理", "标为已读" to "归档").forEach { (r, l) ->
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(10.dp))
                    .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(swipeRightActionLabel = r, swipeLeftActionLabel = l) } } }.padding(10.dp), contentAlignment = Alignment.Center) {
                    Text("右:$r / 左:$l", style = OmniTheme.typography.microTabular, color = colors.textInk)
                }
            }
        }
    }
}

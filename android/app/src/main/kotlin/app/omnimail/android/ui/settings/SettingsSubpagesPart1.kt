package app.omnimail.android.ui.settings

import android.Manifest
import android.os.Build
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import app.omnimail.android.notification.OmniMailNotificationNotifier
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.DefaultInboxView
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.RefreshRatePolicy
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.03 ~ 08.06 & 10.02：设置子页前半组（账户与空间、通用外观+120Hz/LTPO、后台同步、写信与手势）。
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
    val hasDemoAccounts = state.accounts.any { it.email.endsWith("@omnimail.dev", true) || it.id.startsWith("acc-") }
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("本地物理隔离工作空间", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        state.workspaces.forEach { ws ->
            val sel = ws.id == state.activeWorkspaceId
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(if (sel) colors.bgSelected else colors.bgSurface)
                .clickable { onSwitchSpace(ws.id) }.padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(ws.name, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                    Text("${ws.subtitle} · 缓存 ${ws.localCacheMegabytes}MB", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
                Text(if (sel) "当前空间" else "切换", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            }
        }
        HorizontalDivider(color = colors.borderDefault)
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Text("当前空间已绑定邮箱（${state.accounts.size}）", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            if (hasDemoAccounts) {
                Text("清空演示数据", style = OmniTheme.typography.microTabular, color = colors.statusDanger, modifier = Modifier.clickable {
                    scope.launch { val n = bundle.settingsSecurity.clearDemoSeedData(); onNotify("已移除 $n 个内置演示账号及样板邮件") }
                }.padding(4.dp))
            }
        }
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
                    scope.launch { runCatching { bundle.workspaceAccounts.removeAccount(acc.id) }.onSuccess { onNotify("已移除账户") }.onFailure { onNotify(it.message ?: "移除失败") } }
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
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) colors.brandPrimary else colors.bgSurface)
                    .clickable { scope.launch { bundle.settingsSecurity.updateThemeMode(mode) } }.padding(vertical = 10.dp), contentAlignment = Alignment.Center) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textInk)
                }
            }
        }
        HorizontalDivider(color = colors.borderDefault)
        Text("高刷新率与 LTPO 自适应帧率", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Text("${state.displayRateSummary} · 触摸/转场跑满峰值，阅读静止自动降频省电", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(RefreshRatePolicy.ADAPTIVE_LTPO to "LTPO自适应", RefreshRatePolicy.HIGH_MAX to "峰值高刷", RefreshRatePolicy.STANDARD_60 to "标准60Hz").forEach { (policy, label) ->
                val active = state.settings.refreshRatePolicy == policy
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) colors.brandPrimary else colors.bgSurface)
                    .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(refreshRatePolicy = policy) } } }.padding(vertical = 10.dp), contentAlignment = Alignment.Center) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textInk)
                }
            }
        }
        HorizontalDivider(color = colors.borderDefault)
        Text("启动默认收件视图", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(DefaultInboxView.UNIFIED to "统一收件箱", DefaultInboxView.PEOPLE_CHAT to "对话收件箱").forEach { (view, label) ->
                val active = state.settings.defaultInboxView == view
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) colors.bgSelected else colors.bgSurface).border(1.dp, if (active) colors.borderSelected else colors.borderDefault, RoundedCornerShape(10.dp))
                    .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(defaultInboxView = view) } } }.padding(vertical = 10.dp), contentAlignment = Alignment.Center) {
                    Text(label, style = OmniTheme.typography.subjectEmphasis, color = if (active) colors.brandAccent else colors.textBody)
                }
            }
        }
    }
}

@Composable
internal fun SyncAndNotificationSubpage(
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    onNotify: (String) -> Unit = {}
) {
    val c = OmniTheme.colors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val masked = state.activeWorkspace?.isPrivateVault == true || state.settings.maskNotificationPreview
    val sampleMail = state.inboxMessages.firstOrNull { it.otpSignal != null } ?: state.inboxMessages.firstOrNull() ?: OmniDemoSeed.messages.first()
    val permLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) { OmniMailNotificationNotifier.notifyNewMessages(context, state.activeWorkspace, state.settings, listOf(sampleMail)); onNotify("已推送系统级隐私通知实测") }
        else onNotify("未授予系统通知权限，无法在状态栏弹出提醒")
    }
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("WorkManager 后台增量同步周期", style = OmniTheme.typography.sectionTitle, color = c.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(15 to "15分钟", 30 to "30分钟", 60 to "60分钟", 0 to "仅手动").forEach { (mins, label) ->
                val active = state.settings.backgroundSyncMinutes == mins
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) c.brandPrimary else c.bgSurface).clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(backgroundSyncMinutes = mins) } } }.padding(vertical = 8.dp), contentAlignment = Alignment.Center) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) c.brandPrimaryInk else c.textInk)
                }
            }
        }
        Text("本地同步时间窗：最近 ${state.settings.syncWindowDays} 天", style = OmniTheme.typography.sectionTitle, color = c.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(30, 90, 365).forEach { days ->
                val active = state.settings.syncWindowDays == days
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (active) c.brandPrimary else c.bgSurface).clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(syncWindowDays = days) } } }.padding(vertical = 8.dp), contentAlignment = Alignment.Center) {
                    Text("$days 天", style = OmniTheme.typography.microTabular, color = if (active) c.brandPrimaryInk else c.textInk)
                }
            }
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("模拟离线 Local-First 弱网横幅", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
            Switch(checked = state.settings.offlineModeSimulated, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = v) } } })
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("私密空间锁屏通知正文脱敏", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
            Switch(checked = state.settings.maskNotificationPreview, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(maskNotificationPreview = v) } } })
        }
        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSurface).border(1.dp, c.borderDefault, RoundedCornerShape(14.dp)).padding(14.dp)) {
            Text("系统锁屏通知实时预览（画板 10.02）", style = OmniTheme.typography.microTabular, color = c.brandAccent); Spacer(Modifier.height(4.dp))
            Text(if (masked) "OmniMail 私密空间 · 收到 1 封新加密邮件" else "${sampleMail.senderName}：${sampleMail.subject}", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
            Text(if (masked) "已隐藏发件人与邮件摘要，解锁应用后可查看" else sampleMail.snippet, style = OmniTheme.typography.captionSummary, color = c.textSecondary, maxLines = 2)
        }
        Box(Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !OmniMailNotificationNotifier.canPostNotifications(context)) permLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
            else { OmniMailNotificationNotifier.notifyNewMessages(context, state.activeWorkspace, state.settings, listOf(sampleMail)); onNotify("已向系统状态栏推送实测通知") }
        }, contentAlignment = Alignment.Center) { Text("发送系统状态栏通知实测", style = OmniTheme.typography.subjectEmphasis, color = c.brandPrimaryInk) }
    }
}

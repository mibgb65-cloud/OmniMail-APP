package app.omnimail.android.ui.settings

import android.Manifest
import android.os.Build
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.LinearProgressIndicator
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
import app.omnimail.core.contract.model.HistoryBackfillRunState
import app.omnimail.core.contract.model.formatSyncWindowLabel
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.05 & 10.02：后台增量同步、5 档全量历史断点回填控制与系统级隐私通知预览。
 */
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
    val sampleMail = state.inboxMessages.firstOrNull { it.otpSignal != null }
        ?: state.inboxMessages.firstOrNull() ?: OmniDemoSeed.messages.first()
    val permLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) {
            OmniMailNotificationNotifier.notifyNewMessages(context, state.activeWorkspace, state.settings, listOf(sampleMail))
            onNotify("已推送系统级隐私通知实测")
        } else onNotify("未授予系统通知权限，无法在状态栏弹出提醒")
    }
    val bf = state.backfillProgress
    val isRunning = bf.state == HistoryBackfillRunState.RUNNING
    val isPaused = bf.state == HistoryBackfillRunState.PAUSED

    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("WorkManager 后台增量同步周期", style = OmniTheme.typography.sectionTitle, color = c.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(15 to "15分钟", 30 to "30分钟", 60 to "60分钟", 0 to "仅手动").forEach { (mins, label) ->
                val active = state.settings.backgroundSyncMinutes == mins
                val chipShape = RoundedCornerShape(10.dp)
                Box(
                    Modifier.weight(1f).defaultMinSize(minHeight = 40.dp).clip(chipShape)
                        .background(if (active) c.brandPrimary else c.bgSurface)
                        .border(1.dp, if (active) c.brandPrimary else c.borderDefault, chipShape)
                        .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(backgroundSyncMinutes = mins) } } }
                        .padding(vertical = 8.dp),
                    contentAlignment = Alignment.Center
                ) { Text(label, style = OmniTheme.typography.microTabular, color = if (active) c.brandPrimaryInk else c.textInk) }
            }
        }

        HorizontalDivider(color = c.borderDefault)
        Text("本地同步历史窗口：${formatSyncWindowLabel(state.settings.syncWindowDays)}", style = OmniTheme.typography.sectionTitle, color = c.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            listOf(30 to "30天", 90 to "90天", 180 to "180天", 365 to "1年", 0 to "全部历史").forEach { (days, label) ->
                val active = state.settings.syncWindowDays == days
                val chipShape = RoundedCornerShape(10.dp)
                Box(
                    Modifier.weight(1f).defaultMinSize(minHeight = 40.dp).clip(chipShape)
                        .background(if (active) c.brandPrimary else c.bgSurface)
                        .border(1.dp, if (active) c.brandPrimary else c.borderDefault, chipShape)
                        .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(syncWindowDays = days) } } }
                        .padding(vertical = 8.dp),
                    contentAlignment = Alignment.Center
                ) { Text(label, style = OmniTheme.typography.microTabular, color = if (active) c.brandPrimaryInk else c.textInk) }
            }
        }

        Column(
            modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSurface)
                .border(1.dp, c.borderDefault, RoundedCornerShape(14.dp)).padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                Text("后台静默分段历史回填（断点续传）", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    if (isRunning) {
                        Box(Modifier.clip(RoundedCornerShape(999.dp)).background(c.bgCard).border(1.dp, c.borderStrong, RoundedCornerShape(999.dp))
                            .clickable { scope.launch { bundle.mail.setHistoryBackfillPaused(state.activeWorkspaceId, true) } }
                            .padding(horizontal = 10.dp, vertical = 5.dp)) {
                            Text("暂停", style = OmniTheme.typography.microTabular, color = c.textInk)
                        }
                    } else {
                        Box(Modifier.clip(RoundedCornerShape(999.dp)).background(c.brandPrimary)
                            .clickable {
                                scope.launch {
                                    if (isPaused) bundle.mail.setHistoryBackfillPaused(state.activeWorkspaceId, false)
                                    else bundle.mail.startHistoryBackfill(state.activeWorkspaceId, null)
                                }
                            }.padding(horizontal = 10.dp, vertical = 5.dp)) {
                            Text(if (isPaused) "继续回填" else "启动回填", style = OmniTheme.typography.microTabular, color = c.brandPrimaryInk)
                        }
                    }
                }
            }
            Text(bf.statusSummary, style = OmniTheme.typography.captionSummary, color = c.textSecondary)
            if (isRunning || isPaused || bf.state == HistoryBackfillRunState.COMPLETED) {
                LinearProgressIndicator(
                    progress = { bf.progressFraction },
                    modifier = Modifier.fillMaxWidth().height(5.dp).clip(RoundedCornerShape(999.dp)),
                    color = c.brandAccent,
                    trackColor = c.borderDefault
                )
            }
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                Text("回填包含垃圾邮件与废纸篓目录", style = OmniTheme.typography.captionSummary, color = c.textBody)
                Switch(
                    checked = state.settings.backfillIncludeSpamTrash,
                    onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(backfillIncludeSpamTrash = v) } } }
                )
            }
        }

        HorizontalDivider(color = c.borderDefault)
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("模拟离线 Local-First 弱网横幅", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
            Switch(checked = state.settings.offlineModeSimulated, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = v) } } })
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("私密空间锁屏通知正文脱敏", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
            Switch(checked = state.settings.maskNotificationPreview, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(maskNotificationPreview = v) } } })
        }
        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSurface).border(1.dp, c.borderDefault, RoundedCornerShape(14.dp)).padding(14.dp)) {
            Text("系统锁屏通知实时预览", style = OmniTheme.typography.microTabular, color = c.brandAccent); Spacer(Modifier.height(4.dp))
            Text(if (masked) "OmniMail 私密空间 · 收到 1 封新加密邮件" else "${sampleMail.senderName}：${sampleMail.subject}", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
            Text(if (masked) "已隐藏发件人与邮件摘要，解锁应用后可查看" else sampleMail.snippet, style = OmniTheme.typography.captionSummary, color = c.textSecondary, maxLines = 2)
        }
        Box(Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !OmniMailNotificationNotifier.canPostNotifications(context)) permLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
            else { OmniMailNotificationNotifier.notifyNewMessages(context, state.activeWorkspace, state.settings, listOf(sampleMail)); onNotify("已向系统状态栏推送实测通知") }
        }, contentAlignment = Alignment.Center) { Text("发送系统状态栏通知实测", style = OmniTheme.typography.subjectEmphasis, color = c.brandPrimaryInk) }
    }
}

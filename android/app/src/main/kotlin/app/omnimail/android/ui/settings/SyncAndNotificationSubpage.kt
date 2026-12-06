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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.notification.OmniMailNotificationNotifier
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.HistoryBackfillRunState
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.component.OmniGroupedCard
import app.omnimail.core.designsystem.component.OmniSectionCaption
import app.omnimail.core.designsystem.component.OmniSegmentedTrack
import app.omnimail.core.designsystem.icon.NotificationsActive
import app.omnimail.core.designsystem.icon.Schedule
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.05：实时 IMAP IDLE 推送、WorkManager 周期、5 档全量历史断点回填与锁屏隐私脱敏通知。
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
        } else onNotify("未授予系统通知权限")
    }
    val bf = state.backfillProgress
    val isRunning = bf.state == HistoryBackfillRunState.RUNNING
    val isPaused = bf.state == HistoryBackfillRunState.PAUSED
    val pct = (bf.progressFraction * 100).toInt().coerceIn(0, 100)

    OmniSectionCaption("实时推送与后台同步策略")
    OmniGroupedCard {
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 13.dp), verticalAlignment = Alignment.CenterVertically) {
            Text("前台 IMAP IDLE 实时长连接推送", fontSize = 14.5.sp, fontWeight = FontWeight.Medium, color = c.textInk, modifier = Modifier.weight(1f))
            Row(
                modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(if (c.isDark) Color(0xFF0E2E22) else Color(0xFFECFDF5)).padding(horizontal = 9.dp, vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(5.dp)
            ) {
                Box(Modifier.size(6.dp).clip(CircleShape).background(c.statusSuccess))
                Text("退后台平滑交接", fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = c.statusSuccess)
            }
        }
        HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 16.dp))
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text("退后台 WorkManager 增量周期", fontSize = 13.5.sp, fontWeight = FontWeight.Medium, color = c.textInk)
            OmniSegmentedTrack(listOf(15 to "每 15 分钟", 30 to "30 分钟", 60 to "60 分钟", 0 to "仅手动"), state.settings.backgroundSyncMinutes) { mins ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(backgroundSyncMinutes = mins) } }
            }
        }
    }

    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("全量历史同步窗口与断点回填", trailingLabel = "静默入库零打扰")
    OmniGroupedCard {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            OmniSegmentedTrack(
                options = listOf(30 to "30天", 90 to "90天", 180 to "180天", 365 to "1年", 0 to "全部历史"),
                selected = state.settings.syncWindowDays
            ) { days ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(syncWindowDays = days) } }
            }
            Column(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(13.dp)).background(c.bgSubtle)
                    .border(1.dp, c.borderDefault, RoundedCornerShape(13.dp)).padding(12.dp),
                verticalArrangement = Arrangement.spacedBy(7.dp)
            ) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.Schedule, null, tint = c.brandAccent, modifier = Modifier.size(15.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(
                        text = if (isRunning || isPaused) "后台分段回填 · 已同步 $pct%" else "后台静默分段历史回填",
                        fontSize = 13.sp, fontWeight = FontWeight.Bold, color = c.textInk, modifier = Modifier.weight(1f)
                    )
                    val btnLabel = when {
                        isRunning -> "暂停"
                        isPaused -> "继续回填"
                        else -> "启动回填"
                    }
                    Box(
                        modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(c.brandPrimary)
                            .clickable {
                                scope.launch {
                                    when {
                                        isRunning -> bundle.mail.setHistoryBackfillPaused(state.activeWorkspaceId, true)
                                        isPaused -> bundle.mail.setHistoryBackfillPaused(state.activeWorkspaceId, false)
                                        else -> bundle.mail.startHistoryBackfill(state.activeWorkspaceId, null)
                                    }
                                }
                            }.padding(horizontal = 11.dp, vertical = 4.dp)
                    ) { Text(btnLabel, fontSize = 11.5.sp, fontWeight = FontWeight.Bold, color = c.brandPrimaryInk) }
                }
                if (isRunning || isPaused || bf.state == HistoryBackfillRunState.COMPLETED) {
                    LinearProgressIndicator(
                        progress = { bf.progressFraction },
                        modifier = Modifier.fillMaxWidth().height(5.dp).clip(RoundedCornerShape(999.dp)),
                        color = c.brandAccent,
                        trackColor = c.borderDefault
                    )
                }
                Text(bf.statusSummary, fontSize = 11.5.sp, color = c.textSecondary)
            }
        }
        HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 16.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("回填覆盖垃圾邮件与废纸篓目录", fontSize = 14.sp, fontWeight = FontWeight.Medium, color = c.textInk)
            Switch(checked = state.settings.backfillIncludeSpamTrash, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(backfillIncludeSpamTrash = v) } } })
        }
    }

    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("通知过滤与锁屏隐私脱敏")
    OmniGroupedCard {
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("锁屏通知隐藏邮件正文摘要", fontSize = 14.sp, fontWeight = FontWeight.Medium, color = c.textInk)
            Switch(checked = state.settings.maskNotificationPreview, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(maskNotificationPreview = v) } } })
        }
        HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 16.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("模拟离线 Local-First 弱网横幅", fontSize = 14.sp, fontWeight = FontWeight.Medium, color = c.textInk)
            Switch(checked = state.settings.offlineModeSimulated, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = v) } } })
        }
        Column(Modifier.padding(horizontal = 14.dp, vertical = 6.dp).fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(c.bgSubtle).padding(12.dp)) {
            Text(if (masked) "OmniMail 私密空间 · 收到 1 封新加密邮件" else "${sampleMail.senderName}：${sampleMail.subject}", fontSize = 13.sp, fontWeight = FontWeight.Bold, color = c.textInk, maxLines = 1)
            Text(if (masked) "已隐藏发件人与摘要，解锁应用后可查看" else sampleMail.snippet, fontSize = 11.5.sp, color = c.textSecondary, maxLines = 1)
        }
        HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 16.dp))
        Row(
            modifier = Modifier.fillMaxWidth().clickable {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !OmniMailNotificationNotifier.canPostNotifications(context)) permLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
                else { OmniMailNotificationNotifier.notifyNewMessages(context, state.activeWorkspace, state.settings, listOf(sampleMail)); onNotify("已向系统状态栏推送实测通知") }
            }.padding(horizontal = 16.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text("发送系统状态栏隐私通知实测", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = c.brandAccent, modifier = Modifier.weight(1f))
            Icon(Icons.Rounded.NotificationsActive, null, tint = c.brandAccent, modifier = Modifier.size(18.dp))
        }
    }
}

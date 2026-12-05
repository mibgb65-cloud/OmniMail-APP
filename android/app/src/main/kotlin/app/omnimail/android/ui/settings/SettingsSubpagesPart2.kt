package app.omnimail.android.ui.settings

import android.content.Intent
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import app.omnimail.android.BuildConfig
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.android.widget.OmniMailInboxWidgetProvider
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.DestructiveConfirmSheet
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.06、08.09、08.10 & 10.01：写信手势、存储与真实桌面小组件绑定、零敏感信息脱敏诊断导出。
 */
@Composable
internal fun ComposeGesturesSubpage(
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    onNotify: (String) -> Unit = {}
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var signature by remember(state.settings.mailSignature) { mutableStateOf(state.settings.mailSignature) }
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
        Text("列表右滑：${state.settings.swipeRightActionLabel} · 左滑：${state.settings.swipeLeftActionLabel}", style = OmniTheme.typography.bodyReading, color = colors.textBody)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf("归档" to "稍后处理", "标为已读" to "归档").forEach { (r, l) ->
                val activePair = state.settings.swipeRightActionLabel == r && state.settings.swipeLeftActionLabel == l
                Box(Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(if (activePair) colors.bgSelected else colors.bgSurface)
                    .border(1.dp, if (activePair) colors.borderSelected else colors.borderDefault, RoundedCornerShape(10.dp))
                    .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(swipeRightActionLabel = r, swipeLeftActionLabel = l) } } }.padding(10.dp), contentAlignment = Alignment.Center) {
                    Text("右:$r / 左:$l", style = OmniTheme.typography.microTabular, color = if (activePair) colors.brandAccent else colors.textInk)
                }
            }
        }
        Text("默认写信小尾巴签名（留空则不自动附加）", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        OutlinedTextField(value = signature, onValueChange = { signature = it.take(200) }, placeholder = { Text("例如：发自 OmniMail Android · 本地加密优先") }, minLines = 2, modifier = Modifier.fillMaxWidth())
        Box(Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
            .clickable {
                scope.launch {
                    runCatching { bundle.settingsSecurity.updateSettings { it.copy(mailSignature = signature.trim()) } }
                        .onSuccess { onNotify("写信签名已保存") }
                        .onFailure { onNotify(it.message ?: "签名未通过校验") }
                }
            }, contentAlignment = Alignment.Center) {
            Text("保存邮件签名", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
    }
}

@Composable
internal fun StorageAndWidgetSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val colors = OmniTheme.colors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var showConfirm by remember { mutableStateOf(false) }
    val ws = state.activeWorkspace
    val masked = ws?.isPrivateVault == true || state.settings.maskNotificationPreview
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("${ws?.name ?: "当前空间"} 本地缓存占用：${ws?.localCacheMegabytes ?: 0} MB", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(16.dp)).padding(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text("Android 桌面主屏小组件（画板 10.01 · 4×2 实时宿主）", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            Text("OmniMail · ${state.inboxMessages.count { it.isUnread }} 封未读", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            if (masked && state.inboxMessages.isNotEmpty()) {
                Text("• 私密空间内容已受保护，解锁后展示信件摘要", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
            } else {
                state.inboxMessages.take(2).forEach { m -> Text("• ${m.senderName}：${m.subject}", style = OmniTheme.typography.captionSummary, color = colors.textBody, maxLines = 1) }
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            val pill = RoundedCornerShape(OmniTheme.radius.pill)
            Box(Modifier.weight(1f).height(44.dp).clip(pill).background(colors.brandPrimary)
                .clickable {
                    OmniMailInboxWidgetProvider.requestRefresh(context)
                    val pinned = OmniMailInboxWidgetProvider.requestPinToHomeScreen(context)
                    onNotify(if (pinned) "已向桌面发起 4×2 小组件固定请求" else "已刷新桌面小组件（也可长按系统桌面添加）")
                }, contentAlignment = Alignment.Center) {
                Text("固定小组件至主屏", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
            }
            Box(Modifier.weight(1f).height(44.dp).clip(pill).background(colors.statusDanger).clickable { showConfirm = true }, contentAlignment = Alignment.Center) {
                Text("清理离线缓存", style = OmniTheme.typography.microTabular, color = Color.White)
            }
        }
    }
    if (showConfirm) {
        DestructiveConfirmSheet(
            title = "确认清理当前空间离线缓存？",
            description = "将释放本地邮件与加密附件副本空间，账户配置与 Keystore 凭据保留，后续同步将重新拉取。",
            confirmLabel = "确认清理缓存",
            onConfirm = { scope.launch { bundle.settingsSecurity.clearWorkspaceLocalCache(state.activeWorkspaceId); OmniMailInboxWidgetProvider.requestRefresh(context); onNotify("已清理当前空间离线缓存") } },
            onDismiss = { showConfirm = false }
        )
    }
}

@Composable
internal fun AboutDiagnosticsSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val colors = OmniTheme.colors
    val context = LocalContext.current
    val clipboard = LocalClipboardManager.current
    val scope = rememberCoroutineScope()
    val report by produceState(initialValue = "正在采集零敏感信息诊断快照…", state.activeWorkspaceId, state.settings) {
        runCatching { bundle.settingsSecurity.buildSanitizedDiagnosticReport(BuildConfig.VERSION_NAME) }
            .onSuccess { value = it }
    }
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("OmniMail for Android · v${BuildConfig.VERSION_NAME}", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Text("开源、零云端登录、本地优先多邮箱统一客户端。所有邮箱地址、密码令牌与邮件内容严禁写入诊断报告。", style = OmniTheme.typography.bodyReading, color = colors.textBody)
        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(12.dp)).padding(12.dp)) {
            Text(report, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
        }
        Box(Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable {
            scope.launch {
                val fresh = runCatching { bundle.settingsSecurity.buildSanitizedDiagnosticReport(BuildConfig.VERSION_NAME) }.getOrDefault(report)
                clipboard.setText(AnnotatedString(fresh))
                runCatching {
                    val share = Intent(Intent.ACTION_SEND).apply { type = "text/plain"; putExtra(Intent.EXTRA_SUBJECT, "OmniMail Diagnostics"); putExtra(Intent.EXTRA_TEXT, fresh) }
                    context.startActivity(Intent.createChooser(share, "导出脱敏诊断报告").addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                }
                onNotify("脱敏诊断报告已复制并唤起系统分享")
            }
        }, contentAlignment = Alignment.Center) {
            Text("导出并分享脱敏诊断报告", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
    }
}

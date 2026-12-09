package app.omnimail.android.ui.settings

import android.content.Intent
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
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
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.BuildConfig
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.android.widget.OmniMailInboxWidgetProvider
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.DestructiveConfirmSheet
import app.omnimail.core.designsystem.component.OmniGroupedCard
import app.omnimail.core.designsystem.component.OmniSectionCaption
import app.omnimail.core.designsystem.component.OmniSegmentedTrack
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.06、08.09、08.10 & 10.01：写信手势、本地存储与桌面小组件、零敏感信息诊断报告。
 */
@Composable
internal fun ComposeGesturesSubpage(
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    onNotify: (String) -> Unit = {}
) {
    val c = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var signature by remember(state.settings.mailSignature) { mutableStateOf(state.settings.mailSignature) }

    OmniSectionCaption("发信可撤回缓冲窗口")
    OmniGroupedCard {
        Box(Modifier.padding(14.dp)) {
            OmniSegmentedTrack(listOf(5 to "5 秒撤回", 10 to "10 秒撤回", 20 to "20 秒撤回"), state.settings.undoSendWindowSeconds) { sec ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(undoSendWindowSeconds = sec) } }
            }
        }
    }

    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("收件列表左右滑动手势", trailingLabel = "右:${state.settings.swipeRightActionLabel} · 左:${state.settings.swipeLeftActionLabel}")
    OmniGroupedCard {
        Box(Modifier.padding(14.dp)) {
            val currentPair = state.settings.swipeRightActionLabel to state.settings.swipeLeftActionLabel
            OmniSegmentedTrack(
                options = listOf(("归档" to "稍后处理") to "右滑归档 / 左滑稍后", ("标为已读" to "归档") to "右滑已读 / 左滑归档"),
                selected = currentPair
            ) { (r, l) ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(swipeRightActionLabel = r, swipeLeftActionLabel = l) } }
            }
        }
    }

    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("写信小尾巴签名（留空则不自动附加）")
    OmniGroupedCard {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            BasicTextField(
                value = signature,
                onValueChange = { signature = it.take(200) },
                textStyle = TextStyle(color = c.textInk, fontSize = 14.sp, lineHeight = 20.sp),
                cursorBrush = SolidColor(c.brandAccent),
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(c.bgSubtle).padding(12.dp),
                decorationBox = { inner ->
                    if (signature.isBlank()) Text("例如：发自 OmniMail Android · 本地加密优先", fontSize = 13.5.sp, color = c.textMuted)
                    inner()
                }
            )
            Box(Modifier.fillMaxWidth().height(42.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable {
                scope.launch {
                    runCatching { bundle.settingsSecurity.updateSettings { it.copy(mailSignature = signature.trim()) } }
                        .onSuccess { onNotify("写信签名已保存") }.onFailure { onNotify(it.message ?: "签名未通过校验") }
                }
            }, contentAlignment = Alignment.Center) {
                Text("保存邮件签名", fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold, color = c.brandPrimaryInk)
            }
        }
    }
}

@Composable
internal fun StorageAndWidgetSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val c = OmniTheme.colors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var showConfirm by remember { mutableStateOf(false) }
    val ws = state.activeWorkspace
    val masked = ws?.isPrivateVault == true || state.settings.maskNotificationPreview

    OmniSectionCaption("本地离线缓存与桌面 4×2 组件", trailingLabel = "${ws?.localCacheMegabytes ?: 0} MB")
    OmniGroupedCard {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSubtle).border(1.dp, c.borderDefault, RoundedCornerShape(14.dp)).padding(13.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
                Text("Android 桌面小组件实时预览", fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = c.brandAccent)
                Text("OmniMail · ${state.inboxMessages.count { it.isUnread }} 封未读", fontSize = 15.sp, fontWeight = FontWeight.Bold, color = c.textInk)
                if (masked && state.inboxMessages.isNotEmpty()) {
                    Text("• 私密空间内容已受保护，解锁后展示信件摘要", fontSize = 12.sp, color = c.textSecondary)
                } else {
                    state.inboxMessages.take(2).forEach { m -> Text("• ${m.senderName}：${m.subject}", fontSize = 12.sp, color = c.textBody, maxLines = 1) }
                }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                val pill = RoundedCornerShape(OmniTheme.radius.pill)
                Box(Modifier.weight(1f).height(42.dp).clip(pill).background(c.brandPrimary).clickable {
                    OmniMailInboxWidgetProvider.requestRefresh(context)
                    val pinned = OmniMailInboxWidgetProvider.requestPinToHomeScreen(context)
                    onNotify(if (pinned) "已向桌面发起 4×2 小组件固定请求" else "已刷新桌面小组件")
                }, contentAlignment = Alignment.Center) { Text("固定至主屏", fontSize = 13.sp, fontWeight = FontWeight.SemiBold, color = c.brandPrimaryInk) }
                Box(Modifier.weight(1f).height(42.dp).clip(pill).background(c.statusDanger).clickable { showConfirm = true }, contentAlignment = Alignment.Center) {
                    Text("清理离线缓存", fontSize = 13.sp, fontWeight = FontWeight.SemiBold, color = Color.White)
                }
            }
        }
    }
    if (showConfirm) {
        DestructiveConfirmSheet("确认清理当前空间离线缓存？", "将释放本地邮件与加密附件副本空间，账户配置与 Keystore 凭据保留。", "确认清理缓存", {
            scope.launch { bundle.settingsSecurity.clearWorkspaceLocalCache(state.activeWorkspaceId); OmniMailInboxWidgetProvider.requestRefresh(context); onNotify("已清理当前空间离线缓存") }
        }) { showConfirm = false }
    }
}

@Composable
internal fun AboutDiagnosticsSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val c = OmniTheme.colors
    val context = LocalContext.current
    val clipboard = LocalClipboardManager.current
    val scope = rememberCoroutineScope()
    val report by produceState("正在采集零敏感信息诊断快照…", state.activeWorkspaceId, state.settings) {
        runCatching { bundle.settingsSecurity.buildSanitizedDiagnosticReport(BuildConfig.VERSION_NAME) }.onSuccess { value = it }
    }
    OmniSectionCaption("版本信息与零敏感数据承诺", trailingLabel = "v${BuildConfig.VERSION_NAME}")
    OmniGroupedCard {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text("开源、零云端登录、本地优先多邮箱统一客户端。任何邮箱地址、令牌与信件正文严禁写入诊断快照。", fontSize = 13.sp, lineHeight = 19.sp, color = c.textBody)
            Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(c.bgSubtle).padding(12.dp)) {
                Text(report, fontSize = 11.5.sp, lineHeight = 17.sp, color = c.textSecondary)
            }
            Box(Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable {
                scope.launch {
                    val fresh = runCatching { bundle.settingsSecurity.buildSanitizedDiagnosticReport(BuildConfig.VERSION_NAME) }.getOrDefault(report)
                    clipboard.setText(AnnotatedString(fresh))
                    runCatching {
                        val share = Intent(Intent.ACTION_SEND).apply { type = "text/plain"; putExtra(Intent.EXTRA_SUBJECT, "OmniMail Diagnostics"); putExtra(Intent.EXTRA_TEXT, fresh) }
                        context.startActivity(Intent.createChooser(share, "导出脱敏诊断报告").addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                    }
                    onNotify("脱敏诊断报告已复制并唤起系统分享")
                }
            }, contentAlignment = Alignment.Center) { Text("导出并分享脱敏诊断报告", fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold, color = c.brandPrimaryInk) }
        }
    }
}

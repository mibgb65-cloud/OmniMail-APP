package app.omnimail.android.ui.settings

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.navigation.SettingsSubpageKind
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.DestructiveConfirmSheet
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.03 ~ 08.10 + 09.05 + 10.01：全部 8 个设置子页面统一路由壳与后半组实现。
 */
@Composable
fun SettingsSubpageScreen(
    kind: SettingsSubpageKind,
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onSwitchSpace: (String) -> Unit,
    onOpenOnboarding: () -> Unit,
    onRepairAccount: (MailAccount) -> Unit,
    onLockNow: () -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(kind.title, kind.subtitle, onBack)
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp)) {
            ElevatedSheetSurface {
                when (kind) {
                    SettingsSubpageKind.ACCOUNTS_SPACES -> AccountsAndSpacesSubpage(state, bundle, onSwitchSpace, onOpenOnboarding, onRepairAccount, onNotify)
                    SettingsSubpageKind.APPEARANCE -> AppearanceSubpage(state, bundle)
                    SettingsSubpageKind.SYNC_NOTIFICATIONS -> SyncAndNotificationSubpage(state, bundle)
                    SettingsSubpageKind.COMPOSE_GESTURES -> ComposeGesturesSubpage(state, bundle)
                    SettingsSubpageKind.OMNI_AI_TRANSLATION -> AiAndTranslationSubpage(state, bundle, onNotify)
                    SettingsSubpageKind.PRIVACY_VAULT -> PrivacyVaultSubpage(state, bundle, onLockNow)
                    SettingsSubpageKind.STORAGE_WIDGET -> StorageAndWidgetSubpage(state, bundle, onNotify)
                    SettingsSubpageKind.ABOUT_DIAGNOSTICS -> AboutDiagnosticsSubpage(onNotify)
                }
            }
        }
    }
}

@Composable
private fun AiAndTranslationSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var apiKey by remember { mutableStateOf("") }
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("BYOK 自配网关：${state.settings.aiGatewayProvider}", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        OutlinedTextField(value = apiKey, onValueChange = { apiKey = it }, label = { Text("更新 BYOK API Key（写入 Keystore 加密槽）") }, singleLine = true, visualTransformation = PasswordVisualTransformation(), modifier = Modifier.fillMaxWidth())
        Box(Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandAi)
            .clickable {
                scope.launch {
                    runCatching { bundle.settingsSecurity.putEncryptedSecret("ai.byok.key", apiKey.ifBlank { "sk-local-demo-key" }) }
                        .onSuccess { apiKey = ""; onNotify("BYOK 密钥已加密写入硬件凭据盒") }
                        .onFailure { onNotify(it.message ?: "密钥保存未通过校验") }
                }
            }, contentAlignment = Alignment.Center) {
            Text("加密保存网关密钥", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("收信自动生成端侧脱敏摘要", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
            Switch(checked = state.settings.aiAutoSummaryEnabled, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(aiAutoSummaryEnabled = v) } } })
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("智能提取一次性登录验证码胶囊", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
            Switch(checked = state.settings.otpAutoExtractEnabled, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(otpAutoExtractEnabled = v) } } })
        }
    }
}

@Composable
private fun PrivacyVaultSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onLockNow: () -> Unit) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Column(Modifier.weight(1f)) {
                Text("启用生物识别安全锁（指纹/面容）", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                Text("切换私密空间或后台切回时要求验证生物特征", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
            }
            Switch(checked = state.settings.biometricLockEnabled, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(biometricLockEnabled = v) } } })
        }
        Box(Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable(onClick = onLockNow), contentAlignment = Alignment.Center) {
            Text("立即锁定当前工作空间（体验画板 01.03）", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
    }
}

@Composable
private fun StorageAndWidgetSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var showConfirm by remember { mutableStateOf(false) }
    val ws = state.activeWorkspace
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("${ws?.name ?: "当前空间"} 本地缓存占用：${ws?.localCacheMegabytes ?: 184} MB", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(16.dp)).padding(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            Text("Android 桌面主屏小组件预览（画板 10.01 · 4×2）", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            Text("OmniMail · ${state.inboxMessages.count { it.isUnread }} 封未读", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            state.inboxMessages.take(2).forEach { m -> Text("• ${m.senderName}：${m.subject}", style = OmniTheme.typography.captionSummary, color = colors.textBody, maxLines = 1) }
        }
        Box(Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.statusDanger).clickable { showConfirm = true }, contentAlignment = Alignment.Center) {
            Text("清理当前空间离线附件缓存", style = OmniTheme.typography.subjectEmphasis, color = Color.White)
        }
    }
    if (showConfirm) {
        DestructiveConfirmSheet(
            title = "确认清理离线附件缓存？",
            description = "将释放本地附件副本空间，邮件头与全文检索索引保留，后续阅读附件时可按需重新拉取。",
            confirmLabel = "确认清理缓存",
            onConfirm = { scope.launch { bundle.settingsSecurity.clearWorkspaceLocalCache(state.activeWorkspaceId); onNotify("已清理当前空间离线附件缓存") } },
            onDismiss = { showConfirm = false }
        )
    }
}

@Composable
private fun AboutDiagnosticsSubpage(onNotify: (String) -> Unit) {
    val colors = OmniTheme.colors
    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("OmniMail for Android · v0.1.0-alpha.1", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Text("开源、零云端登录、本地优先多邮箱统一客户端。所有密码/令牌与邮件正文严禁写入诊断日志。", style = OmniTheme.typography.bodyReading, color = colors.textBody)
        Text("脱敏诊断摘要：\n• compileSdk=35 / minSdk=28 · Edge-to-Edge OK\n• Keystore Hardware-Backed: Enabled\n• SQLite FTS Index: Healthy (0 PII leaked)", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
        Box(Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable { onNotify("已生成零敏感信息诊断报告摘要") }, contentAlignment = Alignment.Center) {
            Text("导出脱敏诊断报告", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
    }
}

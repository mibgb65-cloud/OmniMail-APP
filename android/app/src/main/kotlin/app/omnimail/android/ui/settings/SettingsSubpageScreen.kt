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
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.navigation.SettingsSubpageKind
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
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
                    SettingsSubpageKind.SYNC_NOTIFICATIONS -> SyncAndNotificationSubpage(state, bundle, onNotify)
                    SettingsSubpageKind.COMPOSE_GESTURES -> ComposeGesturesSubpage(state, bundle, onNotify)
                    SettingsSubpageKind.OMNI_AI_TRANSLATION -> AiAndTranslationSubpage(state, bundle, onNotify)
                    SettingsSubpageKind.PRIVACY_VAULT -> PrivacyVaultSubpage(state, bundle, onLockNow)
                    SettingsSubpageKind.STORAGE_WIDGET -> StorageAndWidgetSubpage(state, bundle, onNotify)
                    SettingsSubpageKind.ABOUT_DIAGNOSTICS -> AboutDiagnosticsSubpage(state, bundle, onNotify)
                }
            }
        }
    }
}

@Composable
private fun AiAndTranslationSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var baseUrl by remember { mutableStateOf("https://api.deepseek.com") }
    var modelName by remember { mutableStateOf("deepseek-chat") }
    var apiKey by remember { mutableStateOf("") }
    var hasStoredKey by remember { mutableStateOf(false) }

    LaunchedEffect(state.activeWorkspaceId) {
        val u = bundle.settingsSecurity.readConfigValue("ai.baseUrl")
        if (u.isNotBlank()) baseUrl = u
        val m = bundle.settingsSecurity.readConfigValue("ai.model")
        if (m.isNotBlank()) modelName = m
        hasStoredKey = bundle.settingsSecurity.hasEncryptedSecret("ai.apiKey") || bundle.settingsSecurity.hasEncryptedSecret("ai.byok.key")
    }

    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Text("BYOK 自配网关（${if (hasStoredKey) "密钥已就绪" else "未配置密钥"}）", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        OutlinedTextField(value = baseUrl, onValueChange = { baseUrl = it }, label = { Text("OpenAI 兼容 Base URL（HTTPS）") }, singleLine = true, modifier = Modifier.fillMaxWidth())
        OutlinedTextField(value = modelName, onValueChange = { modelName = it }, label = { Text("推理模型名称（如 deepseek-chat / gpt-4o-mini）") }, singleLine = true, modifier = Modifier.fillMaxWidth())
        OutlinedTextField(value = apiKey, onValueChange = { apiKey = it }, label = { Text("BYOK API Key（写入硬件 Keystore 加密槽）") }, singleLine = true, visualTransformation = PasswordVisualTransformation(), modifier = Modifier.fillMaxWidth())
        Box(Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandAi)
            .clickable {
                scope.launch {
                    runCatching {
                        bundle.settingsSecurity.putEncryptedSecret("ai.baseUrl", baseUrl.trim())
                        bundle.settingsSecurity.putEncryptedSecret("ai.model", modelName.trim())
                        if (apiKey.isNotBlank()) bundle.settingsSecurity.putEncryptedSecret("ai.apiKey", apiKey.trim())
                    }.onSuccess {
                        if (apiKey.isNotBlank()) hasStoredKey = true
                        apiKey = ""
                        onNotify("BYOK 网关地址、模型与加密密钥已保存生效")
                    }.onFailure { onNotify(it.message ?: "网关参数未通过安全边界校验") }
                }
            }, contentAlignment = Alignment.Center) {
            Text("保存 BYOK 网关配置与密钥", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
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

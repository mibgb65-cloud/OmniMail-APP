package app.omnimail.android.ui.settings

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.ui.navigation.SettingsSubpageKind
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.OmniGroupedCard
import app.omnimail.core.designsystem.component.OmniInlineInputRow
import app.omnimail.core.designsystem.component.OmniSectionCaption
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.03 ~ 08.11：全部 8 个设置子页面统一路由壳（居中 `< 设置` 顶栏 + 分组白卡布局）。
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
    val pill = RoundedCornerShape(OmniTheme.radius.pill)
    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = kind.shortTitle,
            onBack = onBack,
            backLabel = "设置",
            centerTitle = true,
            pillBackStyle = false,
            actions = {
                if (kind == SettingsSubpageKind.ACCOUNTS_SPACES) {
                    Row(
                        modifier = Modifier.clip(pill).background(colors.brandAccent)
                            .clickable(onClick = onOpenOnboarding).padding(horizontal = 11.dp, vertical = 6.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(3.dp)
                    ) {
                        Icon(Icons.Rounded.Add, contentDescription = null, tint = Color.White, modifier = Modifier.size(15.dp))
                        Text("添加", fontSize = 12.5.sp, fontWeight = FontWeight.Bold, color = Color.White)
                    }
                }
            }
        )
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(top = 6.dp, bottom = 32.dp)) {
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

    OmniSectionCaption("BYOK 自配推理网关", trailingLabel = if (hasStoredKey) "Keystore 密钥就绪" else "未存入密钥")
    OmniGroupedCard {
        OmniInlineInputRow("网关 Base URL", baseUrl, { baseUrl = it }, placeholder = "https://api.deepseek.com")
        OmniInlineInputRow("模型名称", modelName, { modelName = it }, placeholder = "deepseek-chat")
        OmniInlineInputRow("API Key", apiKey, { apiKey = it }, placeholder = if (hasStoredKey) "已加密存储，留空保持不变" else "输入 sk-...", isPassword = true, showDivider = false)
    }
    Spacer(Modifier.height(10.dp))
    Box(
        modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
            .background(colors.brandPrimary).clickable {
                scope.launch {
                    runCatching {
                        bundle.settingsSecurity.putEncryptedSecret("ai.baseUrl", baseUrl.trim())
                        bundle.settingsSecurity.putEncryptedSecret("ai.model", modelName.trim())
                        if (apiKey.isNotBlank()) bundle.settingsSecurity.putEncryptedSecret("ai.apiKey", apiKey.trim())
                    }.onSuccess {
                        if (apiKey.isNotBlank()) hasStoredKey = true; apiKey = ""
                        onNotify("BYOK 网关配置与加密密钥已保存生效")
                    }.onFailure { onNotify(it.message ?: "网关参数未通过安全校验") }
                }
            },
        contentAlignment = Alignment.Center
    ) { Text("保存 BYOK 网关配置", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = colors.brandPrimaryInk) }

    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("端侧智能提炼策略")
    OmniGroupedCard {
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("收信自动生成端侧脱敏摘要", fontSize = 14.5.sp, fontWeight = FontWeight.Medium, color = colors.textInk)
            Switch(checked = state.settings.aiAutoSummaryEnabled, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(aiAutoSummaryEnabled = v) } } })
        }
        HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 16.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            Text("自动提取一次性登录验证码胶囊", fontSize = 14.5.sp, fontWeight = FontWeight.Medium, color = colors.textInk)
            Switch(checked = state.settings.otpAutoExtractEnabled, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(otpAutoExtractEnabled = v) } } })
        }
    }
}

@Composable
private fun PrivacyVaultSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle, onLockNow: () -> Unit) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    OmniSectionCaption("Android Keystore 生物识别安全锁")
    OmniGroupedCard {
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text("启用指纹 / 面容安全锁", fontSize = 14.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textInk)
                Text("切换私密空间或后台切回时验证生物特征", fontSize = 12.sp, color = colors.textSecondary)
            }
            Switch(checked = state.settings.biometricLockEnabled, onCheckedChange = { v -> scope.launch { bundle.settingsSecurity.updateSettings { it.copy(biometricLockEnabled = v) } } })
        }
    }
    Spacer(Modifier.height(14.dp))
    Box(Modifier.padding(horizontal = 16.dp).fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable(onClick = onLockNow), contentAlignment = Alignment.Center) {
        Text("立即锁定当前工作空间", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = colors.brandPrimaryInk)
    }
}

package app.omnimail.android.ui.onboarding

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import app.omnimail.core.designsystem.icon.Shield
import app.omnimail.core.designsystem.icon.Storage
import app.omnimail.core.designsystem.icon.VpnKey
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.AccountProxySettings
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.OmniLogoTile
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 02.01 ~ 02.04：首次启动与邮箱接入 4 步向导页。
 */
@Composable
fun OnboardingWizardScreen(
    spaceId: String,
    repository: WorkspaceAccountRepository,
    onClose: () -> Unit,
    onNotify: (String) -> Unit = {},
    onConnected: () -> Unit
) {
    val colors = OmniTheme.colors
    val presets = remember { repository.getProviderPresets() }
    val scope = rememberCoroutineScope()

    var step by remember { mutableIntStateOf(0) }
    var selectedPreset by remember { mutableStateOf(presets.first()) }
    var displayName by remember { mutableStateOf("个人主邮箱") }
    var email by remember { mutableStateOf("") }
    var secret by remember { mutableStateOf("") }
    var oauthClientId by remember { mutableStateOf("") }
    var imapHost by remember { mutableStateOf(presets.first().imapHost) }
    var smtpHost by remember { mutableStateOf(presets.first().smtpHost) }
    var proxySettings by remember { mutableStateOf(AccountProxySettings()) }
    var isProbing by remember { mutableStateOf(false) }
    var isConnecting by remember { mutableStateOf(false) }
    var probeReport by remember { mutableStateOf<ConnectionProbeReport?>(null) }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "邮箱接入向导（${step + 1}/4）",
            subtitle = "直连邮件服务商 · 零云端服务器中转",
            onBack = { if (step > 0) step -= 1 else onClose() }
        )
        AnimatedContent(targetState = step, modifier = Modifier.fillMaxSize(), transitionSpec = { OmniMotion.stepWizardTransform(targetState > initialState) }, label = "onboardingStepSwitch") { activeStep ->
            Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 28.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                when (activeStep) {
                0 -> WelcomeZeroCloudCard(onNext = { step = 1 })
                1 -> ProviderPickerCard(presets) { picked ->
                    selectedPreset = picked
                    displayName = picked.displayName.substringBefore(" ")
                    imapHost = picked.imapHost
                    smtpHost = picked.smtpHost
                    step = 2
                }
                2 -> OnboardingConfigFormStep(
                    preset = selectedPreset,
                    displayName = displayName,
                    email = email,
                    secret = secret,
                    oauthClientId = oauthClientId,
                    imapHost = imapHost,
                    smtpHost = smtpHost,
                    proxySettings = proxySettings,
                    onProxyChange = { proxySettings = it },
                    onDisplayNameChange = { displayName = it },
                    onEmailChange = { next ->
                        email = next
                        autoDetectPreset(next, presets)?.let { (matched, inHost, outHost) ->
                            if (selectedPreset.type != matched.type || imapHost != inHost) {
                                selectedPreset = matched; displayName = matched.displayName.substringBefore(" ")
                                imapHost = inHost; smtpHost = outHost
                            }
                        }
                    },
                    onSecretChange = { secret = it },
                    onOAuthClientIdChange = { oauthClientId = it },
                    onFillSandboxSample = {
                        val slug = selectedPreset.type.name.lowercase().substringBefore("_")
                        email = "demo.$slug@omnimail.dev"
                        secret = "sandbox-good-token"
                    },
                    onLaunchOAuth = { authUrlFetcher ->
                        scope.launch {
                            runCatching { repository.startOAuthSessionWithProxy(selectedPreset.type, oauthClientId, email, proxySettings) }
                                .onSuccess { sess -> authUrlFetcher(sess.authorizeUrl) }
                                .onFailure { onNotify(it.message ?: "无法发起 OAuth2 授权") }
                        }
                    },
                    onImapHostChange = { imapHost = it },
                    onSmtpHostChange = { smtpHost = it },
                    onStartProbe = {
                        isProbing = true; probeReport = null; step = 3
                        scope.launch {
                            runCatching { repository.probeConnectionWithProxy(email.trim(), secret.trim(), selectedPreset.type, imapHost, smtpHost, proxySettings) }
                                .onSuccess { probeReport = it; isProbing = false }
                                .onFailure { isProbing = false; step = 2; onNotify(it.message ?: "连接探测未通过输入校验") }
                        }
                    }
                )
                else -> OnboardingHandshakeStep(
                    isProbing = isProbing,
                    isConnecting = isConnecting,
                    report = probeReport,
                    onRetryEdit = { step = 2 },
                    onFinishConnect = {
                        isConnecting = true
                        scope.launch {
                            runCatching { repository.connectAccountWithProxy(spaceId, displayName.trim(), email.trim(), secret.trim(), selectedPreset.type, proxySettings) }
                                .onSuccess { isConnecting = false; onConnected() }
                                .onFailure { isConnecting = false; onNotify(it.message ?: "账户接入未通过安全校验") }
                        }
                    }
                )
                }
            }
        }
    }
}

@Composable
private fun WelcomeZeroCloudCard(onNext: () -> Unit) {
    val colors = OmniTheme.colors
    ElevatedSheetSurface {
        Column(modifier = Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            OmniLogoTile(size = 52.dp)
            Text("OmniMail · 开源本地优先多邮箱工作台", style = OmniTheme.typography.pageTitle, color = colors.textInk)
            Text("不设中心化业务账号、不中转任何邮件正文或授权码。所有数据加密保存在您的手机本地空间。", style = OmniTheme.typography.bodyReading, color = colors.textBody)
            listOf(
                Triple(Icons.Rounded.Shield, "零云端登录承诺", "终端直连 IMAP / JMAP / OAuth2 服务商"),
                Triple(Icons.Rounded.VpnKey, "Android Keystore 凭据盒", "AES-256-GCM 硬件级加密保存授权码"),
                Triple(Icons.Rounded.Storage, "多空间 SQLite 物理隔离", "工作与私密个人邮箱完全独立存储")
            ).forEach { (icon, title, desc) ->
                Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface).padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(icon, null, tint = colors.brandAccent, modifier = Modifier.size(22.dp))
                    Spacer(Modifier.width(10.dp))
                    Column {
                        Text(title, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                        Text(desc, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                    }
                }
            }
            Box(Modifier.fillMaxWidth().height(50.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable(onClick = onNext), contentAlignment = Alignment.Center) {
                Text("选择邮箱服务商开始接入", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
        }
    }
}

@Composable
private fun ProviderPickerCard(presets: List<MailProviderPreset>, onPick: (MailProviderPreset) -> Unit) {
    val c = OmniTheme.colors
    ElevatedSheetSurface {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text("选择邮箱服务商（${presets.size} 大预设智能填充）", style = OmniTheme.typography.sectionTitle, color = c.textInk, modifier = Modifier.padding(4.dp))
            presets.forEach { preset ->
                Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSurface).border(1.dp, c.borderDefault, RoundedCornerShape(14.dp)).clickable { onPick(preset) }.padding(horizontal = 12.dp, vertical = 11.dp), verticalAlignment = Alignment.CenterVertically) {
                    ProviderBrandBadge(preset.type, size = 30.dp); Spacer(Modifier.width(10.dp))
                    Column(Modifier.weight(1f)) {
                        Text(preset.displayName, style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
                        val hostHint = preset.imapHost.ifBlank { "自定义主机" }
                        Text("$hostHint:${preset.imapPort} · ${preset.note.ifBlank { "SSL/TLS 加密连接" }}", style = OmniTheme.typography.captionSummary, color = c.textSecondary)
                    }
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = c.textMuted)
                }
            }
        }
    }
}

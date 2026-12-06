package app.omnimail.android.ui.onboarding

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.AccountProxySettings
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.*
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

    val (topTitle, backText) = when (step) {
        0 -> "本地优先承诺" to "关闭"
        1 -> "选择邮件服务商" to "上一步"
        2 -> (if (selectedPreset.supportsJmap) "JMAP 加密接入" else "IMAP / SMTP 接入") to "服务商"
        else -> "连接握手诊断" to "参数"
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = topTitle,
            onBack = { if (step > 0) step -= 1 else onClose() },
            backLabel = backText,
            centerTitle = true,
            pillBackStyle = true,
            actions = {
                if (step == 2) {
                    val pill = RoundedCornerShape(999.dp)
                    Box(
                        modifier = Modifier.shadow(if (colors.isDark) 0.dp else 1.5.dp, pill, clip = false)
                            .clip(pill).background(colors.bgCard).border(1.dp, colors.borderDefault, pill)
                            .clickable {
                                val slug = selectedPreset.type.name.lowercase().substringBefore("_")
                                email = "demo.$slug@omnimail.dev"; secret = "sandbox-good-token"
                            }.padding(horizontal = 11.dp, vertical = 6.dp)
                    ) { Text("示例填充", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent) }
                }
            }
        )
        AnimatedContent(targetState = step, modifier = Modifier.fillMaxSize(), transitionSpec = { OmniMotion.stepWizardTransform(targetState > initialState) }, label = "onboardingStepSwitch") { activeStep ->
            Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(top = 6.dp, bottom = 28.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                when (activeStep) {
                    0 -> WelcomeZeroCloudCard(onNext = { step = 1 })
                    1 -> ProviderPickerCard(presets) { picked ->
                        selectedPreset = picked; displayName = picked.displayName.substringBefore(" ")
                        imapHost = picked.imapHost; smtpHost = picked.smtpHost; step = 2
                    }
                    2 -> OnboardingConfigFormStep(
                        preset = selectedPreset, displayName = displayName, email = email, secret = secret,
                        oauthClientId = oauthClientId, imapHost = imapHost, smtpHost = smtpHost,
                        proxySettings = proxySettings, onProxyChange = { proxySettings = it },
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
                        onSecretChange = { secret = it }, onOAuthClientIdChange = { oauthClientId = it },
                        onLaunchOAuth = { authUrlFetcher ->
                            scope.launch {
                                runCatching { repository.startOAuthSessionWithProxy(selectedPreset.type, oauthClientId, email, proxySettings) }
                                    .onSuccess { authUrlFetcher(it.authorizeUrl) }
                                    .onFailure { onNotify(it.message ?: "无法发起 OAuth2 授权") }
                            }
                        },
                        onImapHostChange = { imapHost = it }, onSmtpHostChange = { smtpHost = it },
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
                        isProbing = isProbing, isConnecting = isConnecting, report = probeReport,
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
    val c = OmniTheme.colors
    OmniGroupedCard(cornerRadiusDp = 22) {
        Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            OmniLogoTile(size = 52.dp)
            Text("OmniMail · 开源本地优先多邮箱工作台", style = OmniTheme.typography.pageTitle, color = c.textInk)
            Text("不设中心化业务账号、不中转任何邮件正文或授权码。所有数据加密保存在您的手机本地隔离空间。", fontSize = 14.sp, lineHeight = 20.sp, color = c.textBody)
            listOf(
                Triple(Icons.Rounded.Shield, "零云端登录承诺", "终端直连 IMAP / JMAP / OAuth2 服务商"),
                Triple(Icons.Rounded.VpnKey, "Android Keystore 凭据盒", "AES-256-GCM 硬件级信封加密保存授权码"),
                Triple(Icons.Rounded.Storage, "多空间 SQLite 物理隔离", "工作与私密个人邮箱完全独立存储")
            ).forEach { (icon, title, desc) ->
                Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSubtle).padding(13.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(icon, null, tint = c.brandAccent, modifier = Modifier.size(22.dp)); Spacer(Modifier.width(11.dp))
                    Column {
                        Text(title, fontSize = 14.sp, fontWeight = FontWeight.Bold, color = c.textInk)
                        Text(desc, fontSize = 12.sp, color = c.textSecondary)
                    }
                }
            }
            Box(Modifier.fillMaxWidth().height(50.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable(onClick = onNext), contentAlignment = Alignment.Center) {
                Text("选择邮箱服务商开始接入", fontSize = 15.sp, fontWeight = FontWeight.Bold, color = c.brandPrimaryInk)
            }
        }
    }
}

@Composable
private fun ProviderPickerCard(presets: List<MailProviderPreset>, onPick: (MailProviderPreset) -> Unit) {
    val c = OmniTheme.colors
    OmniSectionCaption("支持 ${presets.size} 大主流与自建邮件服务商")
    OmniGroupedCard {
        presets.forEachIndexed { idx, preset ->
            Row(Modifier.fillMaxWidth().clickable { onPick(preset) }.padding(horizontal = 14.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                ProviderBrandTile(preset.type, size = 34.dp, cornerRadius = 10.dp); Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(preset.displayName, fontSize = 14.5.sp, fontWeight = FontWeight.SemiBold, color = c.textInk)
                    Text("${preset.imapHost.ifBlank { "自定义主机" }}:${preset.imapPort} · ${preset.note.ifBlank { "TLS 加密直连" }}", fontSize = 12.sp, color = c.textSecondary)
                }
                Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = c.textMuted, modifier = Modifier.size(18.dp))
            }
            if (idx < presets.lastIndex) HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(start = 60.dp, end = 14.dp))
        }
    }
}

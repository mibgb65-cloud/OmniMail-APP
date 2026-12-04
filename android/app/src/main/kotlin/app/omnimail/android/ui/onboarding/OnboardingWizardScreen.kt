package app.omnimail.android.ui.onboarding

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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Shield
import androidx.compose.material.icons.rounded.Storage
import androidx.compose.material.icons.rounded.VpnKey
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.OmniLogoTile
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.component.SecondaryTopBar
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
    var displayName by remember { mutableStateOf("工作主邮箱") }
    var email by remember { mutableStateOf("alex.chen@omnimail.dev") }
    var secret by remember { mutableStateOf("app-pass-9842-demo") }
    var imapHost by remember { mutableStateOf(presets.first().imapHost) }
    var smtpHost by remember { mutableStateOf(presets.first().smtpHost) }
    var isProbing by remember { mutableStateOf(false) }
    var probeReport by remember { mutableStateOf<ConnectionProbeReport?>(null) }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "邮箱接入向导（${step + 1}/4）",
            subtitle = "直连邮件服务商 · 零云端服务器中转",
            onBack = { if (step > 0) step -= 1 else onClose() }
        )
        Column(
            modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            when (step) {
                0 -> WelcomeZeroCloudCard(onNext = { step = 1 })
                1 -> ProviderPickerCard(presets) { picked ->
                    selectedPreset = picked
                    displayName = picked.displayName.substringBefore(" ")
                    val slug = picked.type.name.lowercase().substringBefore("_")
                    if (email.endsWith("@omnimail.dev", ignoreCase = true) || email.isBlank()) {
                        email = "alex.$slug@omnimail.dev"
                    }
                    imapHost = picked.imapHost
                    smtpHost = picked.smtpHost
                    step = 2
                }
                2 -> OnboardingConfigFormStep(
                    preset = selectedPreset,
                    displayName = displayName,
                    email = email,
                    secret = secret,
                    imapHost = imapHost,
                    smtpHost = smtpHost,
                    onDisplayNameChange = { displayName = it },
                    onEmailChange = { email = it },
                    onSecretChange = { secret = it },
                    onImapHostChange = { imapHost = it },
                    onSmtpHostChange = { smtpHost = it },
                        onStartProbe = {
                            isProbing = true; probeReport = null; step = 3
                            scope.launch {
                                runCatching { repository.probeConnection(email.trim(), secret.trim(), selectedPreset.type, imapHost, smtpHost) }
                                    .onSuccess { probeReport = it; isProbing = false }
                                    .onFailure { isProbing = false; step = 2; onNotify(it.message ?: "连接探测未通过输入校验") }
                            }
                        }
                )
                else -> OnboardingHandshakeStep(
                    isProbing = isProbing,
                    report = probeReport,
                    onRetryEdit = { step = 2 },
                    onFinishConnect = {
                        scope.launch {
                            runCatching { repository.connectAccount(spaceId, displayName.trim(), email.trim(), secret.trim(), selectedPreset.type) }
                                .onSuccess { onConnected() }
                                .onFailure { onNotify(it.message ?: "账户接入未通过安全校验") }
                        }
                    }
                )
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
                    Icon(icon, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(22.dp))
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
    val colors = OmniTheme.colors
    ElevatedSheetSurface {
        Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text("选择邮箱服务商（10 大预设智能填充）", style = OmniTheme.typography.sectionTitle, color = colors.textInk, modifier = Modifier.padding(4.dp))
            presets.forEach { preset ->
                Row(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).clickable { onPick(preset) }.padding(horizontal = 12.dp, vertical = 11.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    ProviderBrandBadge(preset.type, size = 30.dp)
                    Spacer(Modifier.width(10.dp))
                    Column(modifier = Modifier.weight(1f)) {
                        Text(preset.displayName, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                        Text("${preset.imapHost}:${preset.imapPort} · ${preset.note.ifBlank { "SSL/TLS 加密连接" }}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                    }
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = colors.textMuted)
                }
            }
        }
    }
}

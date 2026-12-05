package app.omnimail.android.ui.onboarding

import android.content.Intent
import android.net.Uri
import androidx.browser.customtabs.CustomTabsIntent
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.AccountProxySettings
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.icon.ErrorOutline
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 02.03 & 02.04：真实邮箱 IMAP/OAuth2/JMAP 配置表单与 4 阶段实时握手步进条。
 */
@Composable
internal fun OnboardingConfigFormStep(
    preset: MailProviderPreset,
    displayName: String,
    email: String,
    secret: String,
    oauthClientId: String,
    imapHost: String,
    smtpHost: String,
    proxySettings: AccountProxySettings = AccountProxySettings(),
    onProxyChange: (AccountProxySettings) -> Unit = {},
    onDisplayNameChange: (String) -> Unit,
    onEmailChange: (String) -> Unit,
    onSecretChange: (String) -> Unit,
    onOAuthClientIdChange: (String) -> Unit,
    onFillSandboxSample: () -> Unit,
    onLaunchOAuth: (((String) -> Unit)) -> Unit,
    onImapHostChange: (String) -> Unit,
    onSmtpHostChange: (String) -> Unit,
    onStartProbe: () -> Unit
) {
    val colors = OmniTheme.colors
    val context = LocalContext.current
    ElevatedSheetSurface {
        Column(modifier = Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                ProviderBrandBadge(preset.type, size = 32.dp)
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f)) {
                    Text(preset.displayName, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                    Text(preset.note.ifBlank { "智能端口与 TLS 1.3 直连探测" }, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
                Box(
                    modifier = Modifier.clip(RoundedCornerShape(8.dp)).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(8.dp))
                        .clickable(onClick = onFillSandboxSample).padding(horizontal = 8.dp, vertical = 4.dp)
                ) {
                    Text("沙盒示例", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                }
            }
            OutlinedTextField(value = displayName, onValueChange = onDisplayNameChange, label = { Text("账户显示名称") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(
                value = email, onValueChange = onEmailChange,
                label = { Text("您的真实邮箱地址") }, placeholder = { Text("name@qq.com / gmail.com / 163.com") },
                singleLine = true, modifier = Modifier.fillMaxWidth()
            )
            OutlinedTextField(
                value = secret, onValueChange = onSecretChange,
                label = { Text(if (preset.supportsJmap) "Fastmail / JMAP API Token" else "应用专用密码 / IMAP 授权码") },
                singleLine = true, visualTransformation = PasswordVisualTransformation(), modifier = Modifier.fillMaxWidth()
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(value = imapHost, onValueChange = onImapHostChange, label = { Text("收信主机 (${preset.imapPort})") }, singleLine = true, modifier = Modifier.weight(1f))
                if (!preset.supportsJmap) {
                    OutlinedTextField(value = smtpHost, onValueChange = onSmtpHostChange, label = { Text("发信主机 (${preset.smtpPort})") }, singleLine = true, modifier = Modifier.weight(1f))
                }
            }
            AccountProxySelectorCard(proxy = proxySettings, onChange = onProxyChange)
            Box(
                modifier = Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandPrimary).clickable(onClick = onStartProbe),
                contentAlignment = Alignment.Center
            ) {
                Text("启动 4 阶段握手探测（DNS / TLS / 收信 / 发信）", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
            if (preset.supportsOAuth) {
                Column(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(12.dp)).padding(12.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Text("或使用浏览器 OAuth2 PKCE 免密授权（支持 Graph / Gmail HTTPS 发信回退）", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                    OutlinedTextField(value = oauthClientId, onValueChange = onOAuthClientIdChange, label = { Text("自建公开客户端 OAuth Client ID") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    Box(
                        modifier = Modifier.fillMaxWidth().height(42.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                            .background(colors.bgSelected).border(1.dp, colors.borderSelected, RoundedCornerShape(OmniTheme.radius.pill))
                            .clickable {
                                onLaunchOAuth { authUrl ->
                                    val uri = Uri.parse(authUrl)
                                    val launched = runCatching {
                                        CustomTabsIntent.Builder().setShowTitle(true).build().launchUrl(context, uri)
                                    }.isSuccess
                                    if (!launched) {
                                        runCatching { context.startActivity(Intent(Intent.ACTION_VIEW, uri)) }
                                    }
                                }
                            },
                        contentAlignment = Alignment.Center
                    ) {
                        Text("通过 Chrome Custom Tabs / 浏览器完成 OAuth2 授权", style = OmniTheme.typography.subjectEmphasis, color = colors.brandAccent)
                    }
                }
            }
        }
    }
}

@Composable
internal fun OnboardingHandshakeStep(
    isProbing: Boolean,
    isConnecting: Boolean = false,
    report: ConnectionProbeReport?,
    onRetryEdit: () -> Unit,
    onFinishConnect: () -> Unit
) {
    val colors = OmniTheme.colors
    ElevatedSheetSurface {
        Column(modifier = Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text("4 阶段实时连接握手与首次增量同步", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            if (isProbing || report == null) {
                Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(vertical = 20.dp)) {
                    CircularProgressIndicator(modifier = Modifier.size(22.dp), strokeWidth = 2.5.dp, color = colors.brandAccent)
                    Spacer(Modifier.width(12.dp))
                    Text("正在探测 DNS、TLS 1.3 证书链与收发通道...", style = OmniTheme.typography.bodyReading, color = colors.textBody)
                }
            } else {
                report.steps.forEach { item ->
                    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(if (item.passed) colors.statusSuccessBg else colors.statusDangerBg).padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(if (item.passed) Icons.Rounded.CheckCircle else Icons.Rounded.ErrorOutline, null, tint = if (item.passed) colors.statusSuccess else colors.statusDanger, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text("${item.title} · ${item.latencyMs}ms", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                            Text(item.detail, style = OmniTheme.typography.captionSummary, color = colors.textBody)
                            if (item.suggestion.isNotBlank()) Text(item.suggestion, style = OmniTheme.typography.microTabular, color = colors.statusDanger)
                        }
                    }
                }
                if (report.allPassed) {
                    Box(Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable(enabled = !isConnecting, onClick = onFinishConnect), contentAlignment = Alignment.Center) {
                        Text(if (isConnecting) "正在加密写入并同步收件箱..." else "完成接入并立即同步收件箱", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                    }
                } else {
                    Box(Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.bgSurface).border(1.dp, colors.borderStrong, RoundedCornerShape(OmniTheme.radius.pill)).clickable(onClick = onRetryEdit), contentAlignment = Alignment.Center) {
                        Text("返回调整配置或授权码后重试", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                    }
                }
            }
        }
    }
}

internal fun autoDetectPreset(email: String, presets: List<MailProviderPreset>): Triple<MailProviderPreset, String, String>? {
    val domain = email.trim().substringAfter('@', "").trimEnd('.').lowercase()
    val type = when (domain) {
        "gmail.com", "googlemail.com" -> MailProviderType.GMAIL
        "outlook.com", "hotmail.com", "live.com", "msn.com" -> MailProviderType.OUTLOOK
        "qq.com", "foxmail.com" -> MailProviderType.QQ
        "163.com", "126.com", "yeah.net" -> MailProviderType.NETEASE_163
        "icloud.com", "me.com", "mac.com" -> MailProviderType.ICLOUD
        "yahoo.com", "ymail.com", "yahoo.co.jp" -> MailProviderType.YAHOO
        "yandex.com", "yandex.ru", "ya.ru" -> MailProviderType.YANDEX
        "naver.com" -> MailProviderType.NAVER
        "linux.do" -> MailProviderType.LINUX_DO
        "fastmail.com", "fastmail.fm" -> MailProviderType.FASTMAIL_JMAP
        else -> return null
    }
    val preset = presets.firstOrNull { it.type == type } ?: return null
    val customNetease = type == MailProviderType.NETEASE_163 && domain in setOf("126.com", "yeah.net")
    return Triple(preset, if (customNetease) "imap.$domain" else preset.imapHost, if (customNetease) "smtp.$domain" else preset.smtpHost)
}

package app.omnimail.android.ui.onboarding

import android.content.Intent
import android.net.Uri
import androidx.browser.customtabs.CustomTabsIntent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.*
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 02.03 & 02.04：无边框内联分组 IMAP/OAuth2/JMAP 配置表单与 4 阶段握手步进条。
 */
@Composable
internal fun OnboardingConfigFormStep(
    preset: MailProviderPreset, displayName: String, email: String, secret: String,
    oauthClientId: String, imapHost: String, smtpHost: String,
    proxySettings: AccountProxySettings = AccountProxySettings(), onProxyChange: (AccountProxySettings) -> Unit = {},
    onDisplayNameChange: (String) -> Unit, onEmailChange: (String) -> Unit, onSecretChange: (String) -> Unit,
    onOAuthClientIdChange: (String) -> Unit, onLaunchOAuth: (((String) -> Unit)) -> Unit,
    onImapHostChange: (String) -> Unit, onSmtpHostChange: (String) -> Unit, onStartProbe: () -> Unit
) {
    val c = OmniTheme.colors
    val context = LocalContext.current
    var showProxyEditor by remember { mutableStateOf(proxySettings.mode == AccountProxyRouteMode.DEDICATED) }
    val greenBg = if (c.isDark) Color(0xFF0E2E22) else Color(0xFFECFDF5)
    val boxShape = RoundedCornerShape(14.dp)

    Row(
        modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth().clip(RoundedCornerShape(16.dp))
            .background(greenBg).border(1.dp, c.statusSuccess.copy(alpha = 0.35f), RoundedCornerShape(16.dp)).padding(12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(Modifier.size(30.dp).clip(RoundedCornerShape(9.dp)).background(c.statusSuccess.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
            Icon(Icons.Rounded.Check, null, tint = c.statusSuccess, modifier = Modifier.size(16.dp))
        }
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Text("已自动匹配 ${preset.displayName} 服务器", fontSize = 13.sp, fontWeight = FontWeight.Bold, color = c.statusSuccess)
            Text("${imapHost.ifBlank { "自定义主机" }} · TLS 1.3 直连保护", fontSize = 11.5.sp, color = c.statusSuccess.copy(alpha = 0.85f))
        }
    }

    OmniGroupedCard(cornerRadiusDp = 22) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text("账号基础信息", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.textSecondary)
            Column(Modifier.fillMaxWidth().clip(boxShape).background(c.bgSubtle).border(1.dp, c.borderDefault, boxShape)) {
                OmniInlineInputRow("邮箱地址", email, onEmailChange, placeholder = "name@gmail.com / 163.com")
                OmniInlineInputRow("显示别名", displayName, onDisplayNameChange, placeholder = "个人主邮箱")
                OmniInlineInputRow(if (preset.supportsJmap) "API Token" else "应用专用密码", secret, onSecretChange, placeholder = "输入授权码或专用密码", isPassword = true, showDivider = false)
            }

            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text("收发信服务器与安全传输", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.textSecondary, modifier = Modifier.weight(1f))
                Text("SSL/TLS", fontSize = 11.sp, fontWeight = FontWeight.Bold, color = c.textInk, modifier = Modifier.clip(RoundedCornerShape(8.dp)).background(c.bgSubtle).padding(horizontal = 8.dp, vertical = 3.dp))
            }
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                HostEndpointBox("IMAP 收信主机", c.brandAccent, imapHost, onImapHostChange, "端口 ${preset.imapPort} · IDLE 实时推送", Modifier.weight(1f))
                if (!preset.supportsJmap) {
                    HostEndpointBox("SMTP 发信主机", c.statusSuccess, smtpHost, onSmtpHostChange, "端口 ${preset.smtpPort} · DKIM 签名", Modifier.weight(1f))
                }
            }

            Text("归属空间、网络代理与缓存策略", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.textSecondary)
            Column(Modifier.fillMaxWidth().clip(boxShape).background(c.bgSubtle).border(1.dp, c.borderDefault, boxShape)) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 11.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.Layers, null, tint = c.brandAccent, modifier = Modifier.size(17.dp)); Spacer(Modifier.width(9.dp))
                    Text("存入隔离工作区", fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold, color = c.textInk, modifier = Modifier.weight(1f))
                    Text("当前空间", fontSize = 11.5.sp, fontWeight = FontWeight.Bold, color = c.brandAccent, modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(c.bgSelected).padding(horizontal = 9.dp, vertical = 3.dp))
                }
                HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 14.dp))
                Row(Modifier.fillMaxWidth().clickable { showProxyEditor = !showProxyEditor }.padding(horizontal = 14.dp, vertical = 11.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.Shield, null, tint = c.statusSuccess, modifier = Modifier.size(17.dp)); Spacer(Modifier.width(9.dp))
                    Text("账户网络路由", fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold, color = c.textInk, modifier = Modifier.weight(1f))
                    Text(proxySettings.mode.displayLabel(), fontSize = 11.5.sp, fontWeight = FontWeight.Bold, color = c.statusSuccess, modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(greenBg).padding(horizontal = 9.dp, vertical = 3.dp))
                    Spacer(Modifier.width(4.dp))
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = c.textMuted, modifier = Modifier.size(17.dp))
                }
                HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 14.dp))
                Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 11.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.Storage, null, tint = c.brandAi, modifier = Modifier.size(17.dp)); Spacer(Modifier.width(9.dp))
                    Text("本地同步历史窗口", fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold, color = c.textInk, modifier = Modifier.weight(1f))
                    Text("最近 90 天 · 断点回填", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.textSecondary)
                }
            }
            AnimatedVisibility(visible = showProxyEditor) {
                AccountProxySelectorCard(proxy = proxySettings, onChange = onProxyChange)
            }
            if (preset.supportsOAuth) {
                Column(Modifier.fillMaxWidth().clip(boxShape).background(c.bgSubtle).padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    OmniInlineInputRow("OAuth Client ID", oauthClientId, onOAuthClientIdChange, placeholder = "自建公开客户端 ID", showDivider = false)
                    Box(Modifier.fillMaxWidth().height(38.dp).clip(RoundedCornerShape(999.dp)).background(c.bgSelected).clickable {
                        onLaunchOAuth { url ->
                            val uri = Uri.parse(url)
                            if (!runCatching { CustomTabsIntent.Builder().setShowTitle(true).build().launchUrl(context, uri) }.isSuccess) {
                                runCatching { context.startActivity(Intent(Intent.ACTION_VIEW, uri)) }
                            }
                        }
                    }, contentAlignment = Alignment.Center) { Text("浏览器 OAuth2 PKCE 免密授权", fontSize = 12.5.sp, fontWeight = FontWeight.Bold, color = c.brandAccent) }
                }
            }
        }
    }

    Box(
        modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth().height(52.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
            .background(c.brandPrimary).clickable(onClick = onStartProbe),
        contentAlignment = Alignment.Center
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(Icons.Rounded.VerifiedUser, null, tint = c.statusSuccess, modifier = Modifier.size(19.dp))
            Text("验证加密连接并完成接入", fontSize = 15.sp, fontWeight = FontWeight.Bold, color = c.brandPrimaryInk)
        }
    }
}

@Composable
private fun HostEndpointBox(label: String, tint: Color, host: String, onHostChange: (String) -> Unit, sub: String, modifier: Modifier) {
    val c = OmniTheme.colors
    val shape = RoundedCornerShape(14.dp)
    Column(modifier.clip(shape).background(c.bgSubtle).border(1.dp, c.borderDefault, shape).padding(12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(label, fontSize = 11.sp, fontWeight = FontWeight.Bold, color = tint)
        BasicTextField(host, onHostChange, singleLine = true, textStyle = TextStyle(color = c.textInk, fontSize = 13.5.sp, fontWeight = FontWeight.Bold), cursorBrush = SolidColor(c.brandAccent), modifier = Modifier.fillMaxWidth())
        Text(sub, fontSize = 11.sp, color = c.textSecondary, maxLines = 1)
    }
}

@Composable
internal fun OnboardingHandshakeStep(isProbing: Boolean, isConnecting: Boolean = false, report: ConnectionProbeReport?, onRetryEdit: () -> Unit, onFinishConnect: () -> Unit) {
    val c = OmniTheme.colors
    OmniGroupedCard(cornerRadiusDp = 22) {
        Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Text("4 阶段实时连接握手与首次同步", fontSize = 16.sp, fontWeight = FontWeight.Bold, color = c.textInk)
            if (isProbing || report == null) {
                Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(vertical = 20.dp)) {
                    CircularProgressIndicator(modifier = Modifier.size(22.dp), strokeWidth = 2.5.dp, color = c.brandAccent)
                    Spacer(Modifier.width(12.dp)); Text("正在探测 DNS、TLS 1.3 证书链与收发通道...", fontSize = 14.sp, color = c.textBody)
                }
            } else {
                report.steps.forEach { item ->
                    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(if (item.passed) c.statusSuccessBg else c.statusDangerBg).padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(if (item.passed) Icons.Rounded.CheckCircle else Icons.Rounded.ErrorOutline, null, tint = if (item.passed) c.statusSuccess else c.statusDanger, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text("${item.title} · ${item.latencyMs}ms", fontSize = 13.5.sp, fontWeight = FontWeight.Bold, color = c.textInk)
                            Text(item.detail, fontSize = 12.sp, color = c.textBody)
                            if (item.suggestion.isNotBlank()) Text(item.suggestion, fontSize = 11.5.sp, color = c.statusDanger)
                        }
                    }
                }
                val pill = RoundedCornerShape(OmniTheme.radius.pill)
                if (report.allPassed) {
                    Box(Modifier.fillMaxWidth().height(48.dp).clip(pill).background(c.brandPrimary).clickable(enabled = !isConnecting, onClick = onFinishConnect), contentAlignment = Alignment.Center) {
                        Text(if (isConnecting) "正在加密写入并同步收件箱..." else "完成接入并立即同步收件箱", fontSize = 14.5.sp, fontWeight = FontWeight.Bold, color = c.brandPrimaryInk)
                    }
                } else {
                    Box(Modifier.fillMaxWidth().height(48.dp).clip(pill).background(c.bgSubtle).border(1.dp, c.borderStrong, pill).clickable(onClick = onRetryEdit), contentAlignment = Alignment.Center) {
                        Text("返回调整配置或授权码后重试", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = c.textInk)
                    }
                }
            }
        }
    }
}

internal fun autoDetectPreset(email: String, presets: List<MailProviderPreset>): Triple<MailProviderPreset, String, String>? {
    val domain = email.trim().substringAfter('@', "").trimEnd('.').lowercase()
    val type = when (domain) {
        "gmail.com", "googlemail.com" -> MailProviderType.GMAIL; "outlook.com", "hotmail.com", "live.com", "msn.com" -> MailProviderType.OUTLOOK
        "qq.com", "foxmail.com" -> MailProviderType.QQ; "163.com", "126.com", "yeah.net" -> MailProviderType.NETEASE_163
        "icloud.com", "me.com", "mac.com" -> MailProviderType.ICLOUD; "yahoo.com", "ymail.com", "yahoo.co.jp" -> MailProviderType.YAHOO
        "yandex.com", "yandex.ru", "ya.ru" -> MailProviderType.YANDEX; "naver.com" -> MailProviderType.NAVER
        "linux.do" -> MailProviderType.LINUX_DO; "fastmail.com", "fastmail.fm" -> MailProviderType.FASTMAIL_JMAP
        else -> return null
    }
    val preset = presets.firstOrNull { it.type == type } ?: return null
    val customNetease = type == MailProviderType.NETEASE_163 && domain in setOf("126.com", "yeah.net")
    return Triple(preset, if (customNetease) "imap.$domain" else preset.imapHost, if (customNetease) "smtp.$domain" else preset.smtpHost)
}

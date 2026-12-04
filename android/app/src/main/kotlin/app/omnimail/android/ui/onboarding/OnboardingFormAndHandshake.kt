package app.omnimail.android.ui.onboarding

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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 02.03 & 02.04：IMAP/OAuth/JMAP 智能配置表单与 4 阶段实时握手步进条。
 */
@Composable
internal fun OnboardingConfigFormStep(
    preset: MailProviderPreset,
    displayName: String,
    email: String,
    secret: String,
    imapHost: String,
    smtpHost: String,
    onDisplayNameChange: (String) -> Unit,
    onEmailChange: (String) -> Unit,
    onSecretChange: (String) -> Unit,
    onImapHostChange: (String) -> Unit,
    onSmtpHostChange: (String) -> Unit,
    onStartProbe: () -> Unit
) {
    val colors = OmniTheme.colors
    ElevatedSheetSurface {
        Column(modifier = Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                ProviderBrandBadge(preset.type, size = 32.dp)
                Spacer(Modifier.width(10.dp))
                Column {
                    Text(preset.displayName, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                    Text(preset.note.ifBlank { "智能端口与 TLS 探测" }, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
            }
            OutlinedTextField(value = displayName, onValueChange = onDisplayNameChange, label = { Text("账户显示名称") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            OutlinedTextField(
                value = email,
                onValueChange = onEmailChange,
                label = { Text("邮箱地址（推荐 @omnimail.dev 离线沙盒确定性握手）") },
                singleLine = true,
                modifier = Modifier.fillMaxWidth()
            )
            OutlinedTextField(
                value = secret,
                onValueChange = onSecretChange,
                label = { Text(if (preset.supportsOAuth) "OAuth2 令牌 / 应用专用密码" else "授权码 / JMAP Token") },
                singleLine = true,
                visualTransformation = PasswordVisualTransformation(),
                modifier = Modifier.fillMaxWidth()
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(value = imapHost, onValueChange = onImapHostChange, label = { Text("收信主机 (${preset.imapPort})") }, singleLine = true, modifier = Modifier.weight(1f))
                OutlinedTextField(value = smtpHost, onValueChange = onSmtpHostChange, label = { Text("发信主机 (${preset.smtpPort})") }, singleLine = true, modifier = Modifier.weight(1f))
            }
            Spacer(Modifier.height(4.dp))
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(48.dp)
                    .clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandPrimary)
                    .clickable(onClick = onStartProbe),
                contentAlignment = Alignment.Center
            ) {
                Text("启动 4 阶段握手探测（DNS / TLS / 收信 / 发信）", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
        }
    }
}

@Composable
internal fun OnboardingHandshakeStep(
    isProbing: Boolean,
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
                    Text("正在探测 DNS、TLS 1.3 指纹与收发通道...", style = OmniTheme.typography.bodyReading, color = colors.textBody)
                }
            } else {
                report.steps.forEach { item ->
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clip(RoundedCornerShape(12.dp))
                            .background(if (item.passed) colors.statusSuccessBg else colors.statusDangerBg)
                            .padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(
                            imageVector = if (item.passed) Icons.Rounded.CheckCircle else Icons.Rounded.ErrorOutline,
                            contentDescription = null,
                            tint = if (item.passed) colors.statusSuccess else colors.statusDanger,
                            modifier = Modifier.size(20.dp)
                        )
                        Spacer(Modifier.width(10.dp))
                        Column(modifier = Modifier.weight(1f)) {
                            Text("${item.title} · ${item.latencyMs}ms", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                            Text(item.detail, style = OmniTheme.typography.captionSummary, color = colors.textBody)
                            if (item.suggestion.isNotBlank()) {
                                Text(item.suggestion, style = OmniTheme.typography.microTabular, color = colors.statusDanger)
                            }
                        }
                    }
                }
                if (report.allPassed) {
                    Box(
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(48.dp)
                            .clip(RoundedCornerShape(OmniTheme.radius.pill))
                            .background(colors.brandPrimary)
                            .clickable(onClick = onFinishConnect),
                        contentAlignment = Alignment.Center
                    ) {
                        Text("完成接入并进入统一收件箱", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                    }
                } else {
                    Box(
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(48.dp)
                            .clip(RoundedCornerShape(OmniTheme.radius.pill))
                            .background(colors.bgSurface)
                            .border(1.dp, colors.borderStrong, RoundedCornerShape(OmniTheme.radius.pill))
                            .clickable(onClick = onRetryEdit),
                        contentAlignment = Alignment.Center
                    ) {
                        Text("返回调整授权码后重试", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                    }
                }
            }
        }
    }
}

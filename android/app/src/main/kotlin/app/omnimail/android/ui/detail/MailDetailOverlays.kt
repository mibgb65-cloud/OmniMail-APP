package app.omnimail.android.ui.detail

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
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.CalendarMonth
import app.omnimail.core.designsystem.icon.Shield
import app.omnimail.core.designsystem.icon.VerifiedUser
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.AiPrivacyAuditResult
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 04.03：本地附件只读安全沙箱预览浮层。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AttachmentSafePreviewSheet(
    attachment: MailAttachment,
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = colors.bgCard,
        shape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    ) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Rounded.VerifiedUser, contentDescription = null, tint = colors.statusSuccess)
                Spacer(Modifier.width(8.dp))
                Column {
                    Text(attachment.fileName, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                    Text("${attachment.mimeType} · ${attachment.sizeLabel} · 端侧零外联只读沙箱", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
            }
            Column(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
                    .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(16.dp)
            ) {
                Text("本地缓存内容摘要", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                Spacer(Modifier.height(6.dp))
                Text(
                    text = attachment.safePreviewSummary.ifBlank { "文件已解密于当前空间独立沙箱目录，未检测到宏脚本或外链可执行载荷。" },
                    style = OmniTheme.typography.bodyReading,
                    color = colors.textBody
                )
            }
            Box(
                modifier = Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandPrimary).clickable(onClick = onDismiss),
                contentAlignment = Alignment.Center
            ) {
                Text("关闭安全预览", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
            Spacer(Modifier.height(8.dp))
        }
    }
}

/**
 * 画板 07.05：读信内联 AI 伴读浮层（展示 5 步隐私审计状态 + 一键提取入历 + 追问）。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun ReaderInlineAiCompanionSheet(
    message: MailMessage,
    audit: AiPrivacyAuditResult,
    bullets: List<String>,
    onExtractSchedule: () -> Unit,
    onDraftReplyWithSuggestion: (String) -> Unit,
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = colors.bgCard,
        shape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    ) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi)
                Spacer(Modifier.width(8.dp))
                Text("读信内联 AI 伴读", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            }
            val blocked = audit.decision == PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE
            Row(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp))
                    .background(if (blocked) colors.statusDangerBg else colors.bgAiSurface).padding(10.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Shield, contentDescription = null, tint = if (blocked) colors.statusDanger else colors.brandAi, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(6.dp))
                Text(audit.reason.ifBlank { "已通过 5 步安全审计 · 允许最小化脱敏推理" }, style = OmniTheme.typography.captionSummary, color = if (blocked) colors.statusDanger else colors.textBody)
            }
            bullets.forEach { b ->
                Text("• $b", style = OmniTheme.typography.bodyReading, color = colors.textInk)
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(
                    modifier = Modifier.weight(1f).height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.bgSelected).border(1.dp, colors.borderSelected, RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable { onExtractSchedule(); onDismiss() },
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.Center
                ) {
                    Icon(Icons.Rounded.CalendarMonth, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("AI 提取入历", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                }
                Box(
                    modifier = Modifier.weight(1f).height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandAi).clickable {
                            onDraftReplyWithSuggestion(message.aiQuickReplies.firstOrNull() ?: "收到，已确认邮件要点。")
                            onDismiss()
                        },
                    contentAlignment = Alignment.Center
                ) {
                    Text("带入快捷拟稿", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
                }
            }
            Spacer(Modifier.height(10.dp))
        }
    }
}

/**
 * 画板 05.03：读信底部内联快捷回复输入条。
 */
@Composable
internal fun InlineQuickReplyBar(
    fromEmail: String,
    initialText: String,
    onSendQuickReply: (String) -> Unit,
    onExpandFullCompose: (String) -> Unit
) {
    val colors = OmniTheme.colors
    var text by remember(initialText) { mutableStateOf(initialText) }
    Column(
        modifier = Modifier.fillMaxWidth().background(colors.bgCard)
            .border(1.dp, colors.borderDefault).navigationBarsPadding().imePadding().padding(horizontal = 14.dp, vertical = 8.dp)
    ) {
        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text("身份锁定回复：$fromEmail", style = OmniTheme.typography.microTabular, color = colors.textMuted)
            Text("展开完整写信", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable { onExpandFullCompose(text) })
        }
        Spacer(Modifier.height(4.dp))
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            OutlinedTextField(value = text, onValueChange = { text = it }, placeholder = { Text("输入内联快捷回复...") }, singleLine = true, modifier = Modifier.weight(1f))
            Box(
                modifier = Modifier.height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
                    .clickable { if (text.isNotBlank()) { onSendQuickReply(text); text = "" } }.padding(horizontal = 16.dp),
                contentAlignment = Alignment.Center
            ) { Text("发送", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk) }
        }
    }
}

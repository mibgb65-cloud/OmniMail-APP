package app.omnimail.android.ui.detail

import androidx.compose.animation.AnimatedContent
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.*
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.*
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 07.05：读信内联 AI 伴读浮层（展示 5 步隐私审计状态 + 一键提取入历 + 拟稿带入）。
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
                Text("读信内联 AI 伴读与建议拟稿", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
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
            bullets.forEachIndexed { i, b ->
                Text("${i + 1}. $b", style = OmniTheme.typography.bodyReading, color = colors.textInk)
            }
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(
                    modifier = Modifier.weight(1f).height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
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
                    modifier = Modifier.weight(1f).height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandPrimary).clickable {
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
 * 画板 04.01 & 05.03：读信底部毛玻璃悬浮双胶囊（左：`快捷回复 联系人...`；右：`AI 拟稿`），点击平滑展开内联输入坞。
 */
@Composable
internal fun InlineQuickReplyBar(
    senderName: String,
    fromEmail: String,
    initialText: String,
    isEmbeddedPane: Boolean = false,
    onOpenAiDraft: () -> Unit,
    onSendQuickReply: (String) -> Unit,
    onExpandFullCompose: (String) -> Unit
) {
    val colors = OmniTheme.colors
    var text by remember(initialText) { mutableStateOf(initialText) }
    var editing by remember(initialText) { mutableStateOf(initialText.isNotBlank()) }
    val pill = RoundedCornerShape(999.dp)

    Box(
        modifier = Modifier.fillMaxWidth()
            .background(Brush.verticalGradient(listOf(Color.Transparent, colors.bgCanvas.copy(alpha = 0.90f), colors.bgCanvas)))
            .navigationBarsPadding().imePadding()
            .padding(horizontal = 12.dp, vertical = if (isEmbeddedPane) 6.dp else 8.dp)
    ) {
        AnimatedContent(targetState = editing, label = "quickReplyDockSwitch") { isEditing ->
            if (!isEditing) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    Row(
                        modifier = Modifier.weight(1f).height(50.dp)
                            .shadow(10.dp, pill, ambientColor = Color.Black.copy(alpha = 0.12f))
                            .clip(pill).background(colors.bgCard)
                            .border(1.dp, if (colors.isDark) colors.borderDefault else Color.White, pill)
                            .omniClickableScale(0.97f) { editing = true }
                            .padding(start = 14.dp, end = 8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.AutoMirrored.Rounded.Send, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(8.dp))
                        Text("快捷回复 ${senderName.take(8)}...", style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                        Box(
                            modifier = Modifier.size(34.dp).clip(CircleShape).background(colors.bgSurface)
                                .clickable { onExpandFullCompose(text) },
                            contentAlignment = Alignment.Center
                        ) {
                            Icon(Icons.AutoMirrored.Rounded.Undo, contentDescription = "完整回复", tint = colors.textBody, modifier = Modifier.size(15.dp))
                        }
                    }
                    Row(
                        modifier = Modifier.height(50.dp)
                            .shadow(10.dp, pill, ambientColor = Color.Black.copy(alpha = 0.16f))
                            .clip(pill).background(colors.brandPrimary)
                            .omniClickableScale(0.94f, onClick = onOpenAiDraft)
                            .padding(horizontal = 16.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.Rounded.AutoAwesome, contentDescription = "AI 拟稿", tint = colors.brandPrimaryInk, modifier = Modifier.size(16.dp))
                        Spacer(Modifier.width(5.dp))
                        Text("AI 拟稿", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                    }
                }
            } else {
                val dockShape = RoundedCornerShape(20.dp)
                Column(
                    modifier = Modifier.fillMaxWidth()
                        .shadow(12.dp, dockShape, ambientColor = Color.Black.copy(alpha = 0.15f))
                        .clip(dockShape).background(colors.bgCard)
                        .border(1.dp, colors.borderDefault, dockShape)
                        .padding(horizontal = 14.dp, vertical = 10.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                        Text("身份锁定：$fromEmail", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
                            Text("完整写信", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable { onExpandFullCompose(text) })
                            Icon(Icons.Rounded.Close, contentDescription = "收起", tint = colors.textMuted, modifier = Modifier.size(18.dp).clickable { editing = false })
                        }
                    }
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Box(
                            modifier = Modifier.weight(1f).clip(RoundedCornerShape(12.dp)).background(colors.bgSurface)
                                .border(1.dp, colors.borderDefault, RoundedCornerShape(12.dp)).padding(horizontal = 12.dp, vertical = 10.dp)
                        ) {
                            if (text.isEmpty()) Text("像聊天一样直接回复 ${senderName.take(10)}...", style = OmniTheme.typography.captionSummary, color = colors.textMuted)
                            BasicTextField(
                                value = text, onValueChange = { text = it },
                                textStyle = OmniTheme.typography.bodyReading.copy(color = colors.textInk),
                                cursorBrush = SolidColor(colors.brandAccent),
                                modifier = Modifier.fillMaxWidth()
                            )
                        }
                        Box(
                            modifier = Modifier.height(42.dp).clip(pill).background(colors.brandPrimary)
                                .omniClickableScale(0.94f) { if (text.isNotBlank()) { onSendQuickReply(text); text = ""; editing = false } }
                                .padding(horizontal = 15.dp),
                            contentAlignment = Alignment.Center
                        ) { Text("发送", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk) }
                    }
                }
            }
        }
    }
}

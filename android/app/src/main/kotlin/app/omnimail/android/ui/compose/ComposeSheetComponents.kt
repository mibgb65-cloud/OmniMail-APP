package app.omnimail.android.ui.compose

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.*
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 05.01/02：模态写信抽屉顶栏（取消 / 新邮件 + 绿点状态 / [发送 | 定时] 双段胶囊）、发件身份选择与底部悬浮工具坞。
 */
@Composable
internal fun ComposeSheetHeader(
    title: String,
    scheduledTomorrow: Boolean,
    onCancel: () -> Unit,
    onToggleSchedule: () -> Unit,
    onSend: () -> Unit
) {
    val colors = OmniTheme.colors
    val pill = RoundedCornerShape(999.dp)
    Column(Modifier.fillMaxWidth().padding(top = 8.dp, bottom = 6.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Box(Modifier.width(38.dp).height(4.5.dp).clip(pill).background(colors.borderStrong))
        Spacer(Modifier.height(10.dp))
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Text("取消", style = OmniTheme.typography.senderRead, color = colors.textSecondary, modifier = Modifier.clip(RoundedCornerShape(8.dp)).clickable(onClick = onCancel).padding(horizontal = 6.dp, vertical = 6.dp))
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                Text(title, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    Box(Modifier.size(6.dp).clip(CircleShape).background(if (scheduledTomorrow) colors.brandAccent else colors.statusSuccess))
                    Text(if (scheduledTomorrow) "已设定明早 09:00 定时投递" else "草稿已本地加密保护", style = OmniTheme.typography.microTabular, color = colors.textSecondary)
                }
            }
            Row(
                modifier = Modifier.height(36.dp).clip(pill).background(colors.brandPrimary),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Row(
                    modifier = Modifier.fillMaxHeight().omniClickableScale(0.94f, onClick = onSend).padding(start = 13.dp, end = 10.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.AutoMirrored.Rounded.Send, contentDescription = "发送", tint = colors.brandPrimaryInk, modifier = Modifier.size(14.dp))
                    Spacer(Modifier.width(5.dp))
                    Text("发送", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                }
                Box(Modifier.width(1.dp).height(16.dp).background(colors.brandPrimaryInk.copy(alpha = 0.22f)))
                Box(Modifier.fillMaxHeight().clickable(onClick = onToggleSchedule).padding(horizontal = 10.dp), contentAlignment = Alignment.Center) {
                    Icon(Icons.Rounded.Schedule, "定时发送", tint = if (scheduledTomorrow) Color(0xFF60A5FA) else colors.brandPrimaryInk.copy(alpha = 0.85f), modifier = Modifier.size(15.dp))
                }
            }
        }
    }
}

@Composable
internal fun ComposeSenderRow(
    accounts: List<MailAccount>,
    selectedAccountId: String,
    identityLocked: Boolean,
    onCycleAccount: () -> Unit
) {
    val colors = OmniTheme.colors
    val current = accounts.firstOrNull { it.id == selectedAccountId } ?: accounts.firstOrNull()
    val pill = RoundedCornerShape(999.dp)
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text("发件人", style = OmniTheme.typography.captionSummary, color = colors.textSecondary, modifier = Modifier.width(52.dp))
        Row(
            modifier = Modifier.clip(pill).background(colors.bgSurface).border(1.dp, colors.borderDefault, pill)
                .clickable(enabled = !identityLocked && accounts.size > 1, onClick = onCycleAccount)
                .padding(horizontal = 10.dp, vertical = 5.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            current?.let { ProviderBrandGlyph(it.provider, size = 13.dp); Spacer(Modifier.width(6.dp)) }
            Text(current?.email ?: "未选择发件账号", style = OmniTheme.typography.microTabular, color = colors.textInk, maxLines = 1)
            if (!identityLocked && accounts.size > 1) {
                Spacer(Modifier.width(3.dp))
                Icon(Icons.Rounded.KeyboardArrowDown, contentDescription = "切换发件邮箱", tint = colors.textSecondary, modifier = Modifier.size(15.dp))
            }
        }
        Spacer(Modifier.weight(1f))
        Text(
            text = if (identityLocked) "身份已锁定" else "独立身份",
            style = OmniTheme.typography.microTabular,
            color = if (identityLocked) colors.brandAi else colors.brandAccent,
            modifier = Modifier.clip(pill).background(if (identityLocked) colors.bgAiSurface else colors.bgSelected)
                .padding(horizontal = 8.dp, vertical = 3.dp)
        )
    }
}

@Composable
internal fun ComposeStagedAttachmentsTray(
    attachments: List<StagedAttachmentRef>,
    onAddClick: () -> Unit,
    onRemove: (String) -> Unit
) {
    if (attachments.isEmpty()) return
    val colors = OmniTheme.colors
    Column(Modifier.fillMaxWidth().background(colors.bgSurface).padding(horizontal = 16.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Text("已添加附件 · ${attachments.size} 个文件", style = OmniTheme.typography.microTabular, color = colors.textSecondary)
            Text("+ 添加文件", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable(onClick = onAddClick))
        }
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            attachments.forEach { ref ->
                val (ext, fg, bg) = attachmentBadgeStyle(ref.fileName, colors.isDark)
                Row(
                    modifier = Modifier.widthIn(min = 160.dp, max = 220.dp).clip(RoundedCornerShape(12.dp)).background(colors.bgCard)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(12.dp)).padding(horizontal = 10.dp, vertical = 8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Box(Modifier.clip(RoundedCornerShape(6.dp)).background(bg).padding(horizontal = 6.dp, vertical = 3.dp)) {
                        Text(ext, fontSize = 9.5.sp, fontWeight = FontWeight.Bold, color = fg)
                    }
                    Spacer(Modifier.width(8.dp))
                    Column(Modifier.weight(1f)) {
                        Text(ref.fileName, style = OmniTheme.typography.microTabular, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Text("${ref.sizeLabel} · 本地就绪", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                    }
                    Icon(Icons.Rounded.Close, "移除", tint = colors.textMuted, modifier = Modifier.size(16.dp).clickable { onRemove(ref.id) })
                }
            }
        }
    }
}

@Composable
internal fun ComposeBottomFloatingToolbar(
    attachmentCount: Int,
    onAttachClick: () -> Unit,
    onInsertTemplate: (String) -> Unit,
    onRefineTone: (DraftTonePreset) -> Unit
) {
    val colors = OmniTheme.colors
    val pill = RoundedCornerShape(999.dp)
    Row(
        modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 14.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Row(
            modifier = Modifier.weight(1f).height(46.dp)
                .shadow(6.dp, pill, ambientColor = Color.Black.copy(alpha = 0.08f))
                .clip(pill).background(colors.bgCard).border(1.dp, colors.borderDefault, pill)
                .padding(horizontal = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceEvenly
        ) {
            Text("T", style = OmniTheme.typography.sectionTitle, color = colors.textBody, modifier = Modifier.clickable { onInsertTemplate("\n### ") }.padding(6.dp))
            Text("B", style = OmniTheme.typography.sectionTitle, color = colors.textBody, modifier = Modifier.clickable { onInsertTemplate(" **重点** ") }.padding(6.dp))
            Text("•≡", style = OmniTheme.typography.subjectEmphasis, color = colors.textBody, modifier = Modifier.clickable { onInsertTemplate("\n- ") }.padding(6.dp))
            Row(Modifier.clip(pill).clickable(onClick = onAttachClick).padding(horizontal = 6.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Rounded.AttachFile, contentDescription = "添加附件", tint = if (attachmentCount > 0) colors.brandAccent else colors.textBody, modifier = Modifier.size(17.dp))
                if (attachmentCount > 0) Text(" $attachmentCount", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            }
        }
        Row(
            modifier = Modifier.height(46.dp)
                .shadow(6.dp, pill, ambientColor = Color.Black.copy(alpha = 0.08f))
                .clip(pill).background(colors.bgAiSurface).border(1.dp, colors.borderAi, pill)
                .omniClickableScale(0.94f) { onRefineTone(DraftTonePreset.POLITE) }
                .padding(horizontal = 15.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.Rounded.AutoAwesome, contentDescription = "AI 助写", tint = colors.brandAi, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(5.dp))
            Text("AI 助写", style = OmniTheme.typography.subjectEmphasis, color = colors.brandAi)
        }
    }
}

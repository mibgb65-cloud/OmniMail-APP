package app.omnimail.android.ui.ai

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.AiCitationAnswer
import app.omnimail.core.contract.model.DraftTonePreset
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.Layers
import app.omnimail.core.designsystem.theme.OmniTheme

@Composable
internal fun OmniAiTopBar(
    providerLabel: String,
    showDraftWorkbench: Boolean,
    onToggleDraftWorkbench: () -> Unit
) {
    val colors = OmniTheme.colors
    val pill = RoundedCornerShape(OmniTheme.radius.pill)
    val greenBg = if (colors.isDark) Color(0xFF0E2E22) else Color(0xFFECFDF5)
    Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        Text("Omni AI", style = OmniTheme.typography.pageTitle.copy(fontSize = 23.sp, fontWeight = FontWeight.Bold), color = colors.textInk)
        Spacer(Modifier.width(8.dp))
        Row(
            modifier = Modifier.clip(pill).background(greenBg).border(1.dp, colors.statusSuccess.copy(alpha = 0.35f), pill).padding(horizontal = 9.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp)
        ) {
            Box(Modifier.size(6.dp).clip(CircleShape).background(colors.statusSuccess))
            Text(providerLabel, fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = colors.statusSuccess, maxLines = 1)
        }
        Spacer(Modifier.weight(1f))
        Row(
            modifier = Modifier.shadow(if (colors.isDark) 0.dp else 2.dp, pill, clip = false).clip(pill)
                .background(if (showDraftWorkbench) colors.bgSelected else colors.bgCard)
                .border(1.dp, if (showDraftWorkbench) colors.brandAccent.copy(alpha = 0.4f) else colors.borderDefault, pill)
                .clickable(onClick = onToggleDraftWorkbench).padding(horizontal = 11.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Icon(Icons.Rounded.Edit, null, tint = if (showDraftWorkbench) colors.brandAccent else colors.textSecondary, modifier = Modifier.size(14.dp))
            Text("语气拟稿", fontSize = 12.5.sp, fontWeight = FontWeight.SemiBold, color = if (showDraftWorkbench) colors.brandAccent else colors.textInk)
        }
    }
}

@Composable
internal fun OmniAiPromptCard(
    question: String,
    onQuestionChange: (String) -> Unit,
    workspaceName: String,
    accountCount: Int,
    answer: AiCitationAnswer?,
    onWorkspaceClick: () -> Unit,
    onAsk: () -> Unit,
    onResetConversation: () -> Unit
) {
    val colors = OmniTheme.colors
    val cardShape = RoundedCornerShape(20.dp)
    val pill = RoundedCornerShape(OmniTheme.radius.pill)
    Column(
        modifier = Modifier
            .padding(horizontal = 16.dp)
            .fillMaxWidth()
            .shadow(if (colors.isDark) 0.dp else 3.dp, cardShape, clip = false)
            .clip(cardShape)
            .background(colors.bgCard)
            .border(1.dp, colors.brandAccent.copy(alpha = 0.25f), cardShape)
            .padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                modifier = Modifier.size(36.dp).clip(RoundedCornerShape(11.dp)).background(colors.bgSelected),
                contentAlignment = Alignment.Center
            ) {
                Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(18.dp))
            }
            Spacer(Modifier.width(10.dp))
            BasicTextField(
                value = question,
                onValueChange = onQuestionChange,
                singleLine = true,
                textStyle = TextStyle(color = colors.textInk, fontSize = 14.5.sp, fontWeight = FontWeight.Medium),
                cursorBrush = SolidColor(colors.brandAccent),
                modifier = Modifier.weight(1f),
                decorationBox = { inner ->
                    if (question.isBlank()) {
                        Text("向本地邮件库提问，或输入拟稿指令...", fontSize = 14.sp, color = colors.textMuted, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                    inner()
                }
            )
            Spacer(Modifier.width(8.dp))
            Box(
                modifier = Modifier.size(34.dp).clip(CircleShape).background(colors.brandAccent).clickable(onClick = onAsk),
                contentAlignment = Alignment.Center
            ) {
                Icon(Icons.AutoMirrored.Rounded.Send, contentDescription = "执行脱敏问答", tint = Color.White, modifier = Modifier.size(16.dp))
            }
        }
        HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.65f))
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Row(
                modifier = Modifier.clip(pill).background(colors.bgSubtle).border(1.dp, colors.borderDefault, pill)
                    .clickable(onClick = onWorkspaceClick).padding(horizontal = 9.dp, vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Icon(Icons.Rounded.Layers, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(12.dp))
                Text("$workspaceName · $accountCount 个邮箱", fontSize = 11.5.sp, fontWeight = FontWeight.Medium, color = colors.textInk)
            }
            Row(
                modifier = Modifier.clip(pill).background(colors.bgSubtle).border(1.dp, colors.borderDefault, pill)
                    .padding(horizontal = 9.dp, vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Icon(Icons.Rounded.Lock, contentDescription = null, tint = colors.statusSuccess, modifier = Modifier.size(11.dp))
                Text("原文零上传", fontSize = 11.5.sp, fontWeight = FontWeight.Medium, color = colors.textSecondary)
            }
            Spacer(Modifier.weight(1f))
            Text("新对话", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent, modifier = Modifier.clickable(onClick = onResetConversation))
        }
        AnimatedVisibility(visible = answer != null) {
            answer?.let { ans ->
                Column(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgAiSurface)
                        .border(1.dp, colors.borderAi, RoundedCornerShape(14.dp)).padding(12.dp),
                    verticalArrangement = Arrangement.spacedBy(5.dp)
                ) {
                    Text(ans.answerMarkdown, fontSize = 13.5.sp, lineHeight = 19.sp, color = colors.textInk)
                    if (ans.citedSubjects.isNotEmpty()) {
                        Text("溯源引用：${ans.citedSubjects.joinToString(" · ")}", fontSize = 11.5.sp, fontWeight = FontWeight.Medium, color = colors.brandAi)
                    }
                }
            }
        }
    }
}

@Composable
internal fun AiCommandBentoTile(icon: ImageVector, iconTint: Color, tileBg: Color, title: String, subtitle: String, modifier: Modifier = Modifier, onClick: () -> Unit) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(18.dp)
    Column(
        modifier = modifier.shadow(if (colors.isDark) 0.dp else 1.5.dp, shape, clip = false)
            .clip(shape).background(colors.bgCard).border(1.dp, colors.borderDefault, shape)
            .clickable(onClick = onClick).padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Box(Modifier.size(34.dp).clip(RoundedCornerShape(10.dp)).background(tileBg), contentAlignment = Alignment.Center) {
            Icon(icon, contentDescription = title, tint = iconTint, modifier = Modifier.size(18.dp))
        }
        Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(title, fontSize = 14.5.sp, fontWeight = FontWeight.Bold, color = colors.textInk, maxLines = 1)
            Text(subtitle, fontSize = 12.sp, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}

internal val aiTonePresets = listOf(
    DraftTonePreset.CONCISE to "精简结论",
    DraftTonePreset.POLITE to "礼貌得体",
    DraftTonePreset.FORMAL to "正式商务",
    DraftTonePreset.BILINGUAL to "中英双语"
)

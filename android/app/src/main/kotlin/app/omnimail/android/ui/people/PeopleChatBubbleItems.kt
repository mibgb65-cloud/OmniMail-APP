package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.KeyboardArrowUp
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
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
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.designsystem.icon.Description
import app.omnimail.core.designsystem.icon.Inbox
import app.omnimail.core.designsystem.theme.OmniTheme

@Composable
internal fun ChatHistoryActionHeader(
    hasMoreLocal: Boolean,
    totalLocalCount: Int,
    loadedCount: Int,
    canBackfillRemote: Boolean = false,
    isBackfillingRemote: Boolean = false,
    onBackfillRemote: () -> Unit = {},
    onLoadOlderLocal: () -> Unit
) {
    val c = OmniTheme.colors
    val pill = RoundedCornerShape(999.dp)
    if (!hasMoreLocal && !canBackfillRemote) return
    Column(
        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        if (hasMoreLocal) {
            Row(
                modifier = Modifier
                    .shadow(if (c.isDark) 0.dp else 1.5.dp, pill, clip = false)
                    .clip(pill)
                    .background(c.bgCard)
                    .border(1.dp, c.borderDefault, pill)
                    .clickable(onClick = onLoadOlderLocal)
                    .padding(horizontal = 14.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                Icon(Icons.Rounded.KeyboardArrowUp, contentDescription = null, tint = c.textSecondary, modifier = Modifier.size(15.dp))
                Text(
                    text = "加载更早往来（已显示近 $loadedCount / $totalLocalCount 封）",
                    fontSize = 11.sp,
                    fontWeight = FontWeight.Medium,
                    color = c.textSecondary
                )
            }
        }
        if (canBackfillRemote) {
            Row(
                modifier = Modifier
                    .clip(pill)
                    .background(c.bgSelected)
                    .border(1.dp, c.brandAccent.copy(alpha = 0.35f), pill)
                    .clickable(enabled = !isBackfillingRemote, onClick = onBackfillRemote)
                    .padding(horizontal = 12.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                if (isBackfillingRemote) CircularProgressIndicator(Modifier.size(11.dp), strokeWidth = 1.8.dp, color = c.brandAccent)
                else Icon(Icons.Rounded.Refresh, contentDescription = null, tint = c.brandAccent, modifier = Modifier.size(13.dp))
                Text(
                    text = if (isBackfillingRemote) "正在从服务器补齐更早往来…" else "从服务器补齐更早往来",
                    fontSize = 11.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = c.brandAccent
                )
            }
        }
    }
}

@Composable
internal fun ChatBubbleItemRow(
    bub: ChatBubbleMessage,
    isGroup: Boolean = false,
    showTopicLead: Boolean = false
) {
    val c = OmniTheme.colors
    val outgoing = bub.isOutgoing
    val outBg = if (c.isDark) Color(0xFF1B2842) else Color(0xFFDBEAFE)
    val outBorder = if (c.isDark) Color(0xFF3B82F6) else Color(0xFFBFDBFE)
    val shape = RoundedCornerShape(16.dp)

    Column(
        modifier = Modifier.fillMaxWidth(),
        horizontalAlignment = if (outgoing) Alignment.End else Alignment.Start,
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Column(
            modifier = Modifier
                .widthIn(max = 314.dp)
                .shadow(if (c.isDark || outgoing) 0.dp else 1.5.dp, shape, clip = false)
                .clip(shape)
                .background(if (outgoing) outBg else c.bgCard)
                .border(1.dp, if (outgoing) outBorder else c.borderDefault, shape)
                .padding(horizontal = 13.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            if (isGroup && !outgoing) {
                Text(
                    text = bub.senderName,
                    fontSize = 11.5.sp,
                    fontWeight = FontWeight.SemiBold,
                    color = c.textSecondary,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }
            if (showTopicLead && bub.subjectTag.isNotBlank()) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                    Icon(Icons.Rounded.Inbox, contentDescription = null, tint = c.textSecondary, modifier = Modifier.size(12.dp))
                    Text(
                        text = bub.subjectTag,
                        fontSize = 11.5.sp,
                        fontWeight = FontWeight.SemiBold,
                        color = c.textInk,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }
                HorizontalDivider(color = c.borderDefault.copy(alpha = 0.6f))
            }
            Text(
                text = bub.strippedText,
                fontSize = 14.sp,
                lineHeight = 20.sp,
                color = c.textInk
            )
        }

        bub.attachmentNames.forEach { file ->
            val ext = file.substringAfterLast('.', "FILE").uppercase().take(4)
            val isPdf = ext == "PDF"
            val badgeBg = if (isPdf) Color(0xFFEF4444).copy(alpha = 0.14f) else c.bgSelected
            val badgeFg = if (isPdf) Color(0xFFDC2626) else c.brandAccent
            Row(
                modifier = Modifier
                    .widthIn(min = 196.dp, max = 256.dp)
                    .clip(RoundedCornerShape(11.dp))
                    .background(c.bgCard)
                    .border(1.dp, c.borderDefault, RoundedCornerShape(11.dp))
                    .padding(horizontal = 9.dp, vertical = 7.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(
                    modifier = Modifier.size(28.dp).clip(RoundedCornerShape(7.dp)).background(badgeBg),
                    contentAlignment = Alignment.Center
                ) {
                    if (isPdf) {
                        Text("PDF", fontSize = 9.sp, fontWeight = FontWeight.Bold, color = badgeFg)
                    } else {
                        Icon(Icons.Rounded.Description, null, tint = badgeFg, modifier = Modifier.size(15.dp))
                    }
                }
                Spacer(Modifier.width(8.dp))
                Column(Modifier.weight(1f, fill = false)) {
                    Text(file, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(ext, fontSize = 10.sp, color = c.textMuted)
                }
            }
        }

        Text(
            text = bub.timeLabel,
            fontSize = 10.5.sp,
            color = c.textMuted,
            modifier = Modifier.padding(horizontal = 3.dp)
        )
    }
}

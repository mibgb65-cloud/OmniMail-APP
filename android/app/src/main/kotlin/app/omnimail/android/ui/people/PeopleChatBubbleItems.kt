package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.KeyboardArrowUp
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
import app.omnimail.core.designsystem.theme.OmniTheme

@Composable
internal fun ChatHistoryActionHeader(
    hasMoreLocal: Boolean,
    totalLocalCount: Int,
    loadedCount: Int,
    onLoadOlderLocal: () -> Unit
) {
    val c = OmniTheme.colors
    val pill = RoundedCornerShape(999.dp)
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
                Icon(Icons.Rounded.KeyboardArrowUp, contentDescription = null, tint = c.brandAccent, modifier = Modifier.size(16.dp))
                Text(
                    text = "加载更早本地会话（已显示近 $loadedCount / $totalLocalCount 条）",
                    fontSize = 11.5.sp,
                    fontWeight = FontWeight.Bold,
                    color = c.brandAccent
                )
            }
        }
        Box(
            modifier = Modifier
                .clip(pill)
                .background(c.bgSubtle)
                .padding(horizontal = 12.dp, vertical = 4.dp)
        ) {
            Text(
                text = "已自动剥离邮件历史引用与签名尾块",
                fontSize = 11.sp,
                color = c.textSecondary
            )
        }
    }
}

@Composable
internal fun ChatBubbleItemRow(bub: ChatBubbleMessage) {
    val c = OmniTheme.colors
    val outgoing = bub.isOutgoing
    val outBg = if (c.isDark) Color(0xFF172554) else Color(0xFFDBEAFE)
    val outBorder = if (c.isDark) Color(0xFF2563EB).copy(alpha = 0.45f) else Color(0xFFBFDBFE)
    val shape = RoundedCornerShape(18.dp)

    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = if (outgoing) Arrangement.End else Arrangement.Start
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth(0.84f)
                .shadow(if (c.isDark || outgoing) 0.dp else 1.5.dp, shape, clip = false)
                .clip(shape)
                .background(if (outgoing) outBg else c.bgCard)
                .border(1.dp, if (outgoing) outBorder else c.borderDefault, shape)
                .padding(horizontal = 14.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            if (!outgoing) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Box(
                        modifier = Modifier.size(16.dp).clip(RoundedCornerShape(4.dp))
                            .background(Color(0xFFEA4335).copy(alpha = 0.14f)),
                        contentAlignment = Alignment.Center
                    ) {
                        Text(bub.senderName.take(1).uppercase(), fontSize = 9.5.sp, fontWeight = FontWeight.Bold, color = Color(0xFFEA4335))
                    }
                    Spacer(Modifier.width(6.dp))
                    Text(bub.senderName, fontSize = 11.5.sp, fontWeight = FontWeight.Medium, color = c.textSecondary, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(bub.timeLabel, fontSize = 11.sp, color = c.textMuted)
                }
            }
            Text(
                text = bub.strippedText,
                fontSize = 14.5.sp,
                lineHeight = 20.5.sp,
                color = c.textInk
            )
            bub.attachmentNames.forEach { file ->
                Row(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(11.dp))
                        .background(if (outgoing) c.bgCard.copy(alpha = 0.65f) else c.bgSubtle)
                        .border(0.5.dp, c.borderDefault, RoundedCornerShape(11.dp))
                        .padding(horizontal = 10.dp, vertical = 8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.Description, null, tint = c.brandAccent, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(7.dp))
                    Text(file, fontSize = 12.5.sp, fontWeight = FontWeight.SemiBold, color = c.textInk, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
            if (outgoing) {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                    Text(
                        text = if (bub.subjectTag.isNotBlank()) "Re: ${bub.subjectTag}" else "通过本地加密通道发出",
                        fontSize = 11.sp, fontWeight = FontWeight.SemiBold, color = c.brandAccent, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f)
                    )
                    Spacer(Modifier.width(8.dp))
                    Text("${bub.timeLabel} 已送达", fontSize = 11.sp, fontWeight = FontWeight.SemiBold, color = c.statusSuccess)
                }
            }
        }
    }
}

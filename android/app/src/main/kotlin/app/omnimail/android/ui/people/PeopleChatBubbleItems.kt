package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.designsystem.icon.Description
import app.omnimail.core.designsystem.theme.OmniTheme

@Composable
internal fun ChatHistoryActionHeader(
    hasMoreLocal: Boolean,
    totalLocalCount: Int,
    loadedCount: Int,
    canBackfillRemote: Boolean,
    isBackfillingRemote: Boolean,
    onLoadOlderLocal: () -> Unit,
    onBackfillRemote: () -> Unit
) {
    val colors = OmniTheme.colors
    Column(
        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        if (hasMoreLocal) {
            Box(
                modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgCard)
                    .border(1.dp, colors.borderDefault, RoundedCornerShape(999.dp))
                    .clickable(onClick = onLoadOlderLocal).padding(horizontal = 14.dp, vertical = 7.dp)
            ) {
                Text(
                    "↑ 加载更早本地记录（已显示 $loadedCount / $totalLocalCount 条）",
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandAccent
                )
            }
        }
        if (canBackfillRemote) {
            Row(
                modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgSelected)
                    .border(1.dp, colors.borderSelected, RoundedCornerShape(999.dp))
                    .clickable(enabled = !isBackfillingRemote, onClick = onBackfillRemote)
                    .padding(horizontal = 14.dp, vertical = 7.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                if (isBackfillingRemote) {
                    CircularProgressIndicator(modifier = Modifier.size(13.dp), strokeWidth = 2.dp, color = colors.brandAccent)
                } else {
                    Icon(Icons.Rounded.Refresh, null, tint = colors.brandAccent, modifier = Modifier.size(14.dp))
                }
                Spacer(Modifier.width(6.dp))
                Text(
                    if (isBackfillingRemote) "正在从服务器检索该联系人历史..." else "按联系人从服务器定向补齐更早邮件",
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandAccent
                )
            }
        }
    }
}

@Composable
internal fun ChatBubbleItemRow(bub: ChatBubbleMessage) {
    val colors = OmniTheme.colors
    val outgoing = bub.isOutgoing
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = if (outgoing) Arrangement.End else Arrangement.Start
    ) {
        Column(
            modifier = Modifier.fillMaxWidth(0.84f).clip(RoundedCornerShape(16.dp))
                .background(if (outgoing) colors.bgSelected else colors.bgCard)
                .border(1.dp, if (outgoing) colors.borderSelected else colors.borderDefault, RoundedCornerShape(16.dp))
                .padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(5.dp)
        ) {
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                Text(bub.senderName, style = OmniTheme.typography.microTabular, color = if (outgoing) colors.brandAccent else colors.textMuted)
                Text(bub.timeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
            }
            Text(bub.strippedText, style = OmniTheme.typography.bodyReading, color = colors.textInk)
            bub.attachmentNames.forEach { file ->
                Row(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp)).background(colors.bgSurface).padding(8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.Description, null, tint = colors.brandAccent, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(file, style = OmniTheme.typography.microTabular, color = colors.textInk)
                }
            }
            if (bub.subjectTag.isNotBlank()) {
                Text("原主题：${bub.subjectTag}", style = OmniTheme.typography.microTabular, color = colors.textMuted)
            }
        }
    }
}

package app.omnimail.android.ui.inbox

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Archive
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.DeleteOutline
import androidx.compose.material.icons.rounded.DoneAll
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 03.04：长按进入批量多选与 AI 汇总整理栏。
 */
@Composable
fun BatchSelectionActionBar(
    selectedCount: Int,
    onClear: () -> Unit,
    onMarkRead: () -> Unit,
    onArchive: () -> Unit,
    onDelete: () -> Unit,
    onAiSummarizeBatch: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(16.dp)

    Column(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 6.dp)
            .clip(shape)
            .background(colors.bgSelected)
            .border(1.dp, colors.borderSelected, shape)
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(
                imageVector = Icons.Rounded.Close,
                contentDescription = "退出多选",
                tint = colors.textInk,
                modifier = Modifier.size(20.dp).clickable(onClick = onClear)
            )
            Spacer(Modifier.width(8.dp))
            Text(
                text = "已选择 $selectedCount 封邮件",
                style = OmniTheme.typography.subjectEmphasis,
                color = colors.textInk,
                modifier = Modifier.weight(1f)
            )
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandAi)
                    .clickable(onClick = onAiSummarizeBatch)
                    .padding(horizontal = 10.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandPrimaryInk, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text("AI 批量汇总", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
            }
        }
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            BatchBtn(Icons.Rounded.DoneAll, "标为已读", onMarkRead, Modifier.weight(1f))
            BatchBtn(Icons.Rounded.Archive, "批量归档", onArchive, Modifier.weight(1f))
            BatchBtn(Icons.Rounded.DeleteOutline, "移至废纸篓", onDelete, Modifier.weight(1f))
        }
    }
}

@Composable
private fun BatchBtn(
    icon: ImageVector,
    label: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    Row(
        modifier = modifier
            .clip(RoundedCornerShape(10.dp))
            .background(colors.bgCard)
            .border(1.dp, colors.borderDefault, RoundedCornerShape(10.dp))
            .clickable(onClick = onClick)
            .padding(vertical = 7.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.Center
    ) {
        Icon(icon, contentDescription = label, tint = colors.textBody, modifier = Modifier.size(15.dp))
        Spacer(Modifier.width(4.dp))
        Text(label, style = OmniTheme.typography.microTabular, color = colors.textBody)
    }
}

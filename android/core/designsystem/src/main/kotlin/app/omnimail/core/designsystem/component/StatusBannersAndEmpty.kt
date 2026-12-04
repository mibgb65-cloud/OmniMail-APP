package app.omnimail.core.designsystem.component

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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Undo
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.CloudOff
import androidx.compose.material.icons.rounded.TaskAlt
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 09.01/02：Inbox Zero 收件箱清零空态卡片。
 */
@Composable
fun EmptyInboxZeroCard(
    title: String = "Inbox Zero · 今日收件箱已清零",
    subtitle: String = "所有邮件均已妥善归档或纳入日程。本地加密索引保持实时待命。",
    primaryActionLabel: String? = "重置筛选或接入新邮箱",
    onPrimaryAction: (() -> Unit)? = null,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    Column(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 24.dp, vertical = 42.dp),
        horizontalAlignment = Alignment.CenterHorizontally
    ) {
        Box(
            modifier = Modifier
                .size(64.dp)
                .clip(CircleShape)
                .background(colors.statusSuccessBg)
                .border(1.dp, colors.statusSuccess.copy(alpha = 0.35f), CircleShape),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Rounded.TaskAlt,
                contentDescription = "已清零",
                tint = colors.statusSuccess,
                modifier = Modifier.size(32.dp)
            )
        }
        Spacer(Modifier.height(14.dp))
        Text(
            text = title,
            style = OmniTheme.typography.sectionTitle,
            color = colors.textInk,
            textAlign = TextAlign.Center
        )
        Spacer(Modifier.height(6.dp))
        Text(
            text = subtitle,
            style = OmniTheme.typography.captionSummary,
            color = colors.textSecondary,
            textAlign = TextAlign.Center
        )
        if (primaryActionLabel != null && onPrimaryAction != null) {
            Spacer(Modifier.height(16.dp))
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.bgSelected)
                    .border(1.dp, colors.borderSelected, RoundedCornerShape(OmniTheme.radius.pill))
                    .clickable(onClick = onPrimaryAction)
                    .padding(horizontal = 16.dp, vertical = 9.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Add, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(4.dp))
                Text(primaryActionLabel, style = OmniTheme.typography.subjectEmphasis, color = colors.brandAccent)
            }
        }
    }
}

/**
 * 画板 09.03：离线 Local-First 无损工作横幅。
 */
@Composable
fun OfflineLocalFirstBanner(
    pendingOutboxCount: Int = 0,
    onRetryNetwork: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(OmniTheme.radius.md)
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp)
            .clip(shape)
            .background(colors.statusWarningBg)
            .border(1.dp, colors.statusWarning.copy(alpha = 0.4f), shape)
            .padding(horizontal = 12.dp, vertical = 9.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(Icons.Rounded.CloudOff, contentDescription = "离线模式", tint = colors.statusWarning, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(8.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = "当前处于离线 Local-First 无损工作模式",
                style = OmniTheme.typography.subjectEmphasis,
                color = colors.statusWarning
            )
            Text(
                text = if (pendingOutboxCount > 0) {
                    "全文检索与本地附件可用 · $pendingOutboxCount 封待发邮件将在联网后自动投递"
                } else {
                    "SQLite FTS 本地索引与已缓存附件可正常查阅、撰写与排程"
                },
                style = OmniTheme.typography.captionSummary,
                color = colors.textBody
            )
        }
        Text(
            text = "恢复联网",
            style = OmniTheme.typography.microTabular,
            color = colors.statusWarning,
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .clickable(onClick = onRetryNetwork)
                .padding(horizontal = 8.dp, vertical = 5.dp)
        )
    }
}

/**
 * 画板 03.05：滑动归档/稍后处理后的底部 6 秒可撤销浮动条。
 */
@Composable
fun UndoSnackbarBar(
    message: String,
    actionLabel: String = "撤销",
    onUndo: () -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 6.dp)
            .clip(RoundedCornerShape(14.dp))
            .background(colors.brandPrimary)
            .padding(horizontal = 14.dp, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Text(
            text = message,
            style = OmniTheme.typography.subjectEmphasis,
            color = colors.brandPrimaryInk,
            modifier = Modifier.weight(1f)
        )
        Row(
            modifier = Modifier
                .clip(RoundedCornerShape(8.dp))
                .background(colors.brandPrimaryInk.copy(alpha = 0.14f))
                .clickable {
                    onUndo()
                    onDismiss()
                }
                .padding(horizontal = 10.dp, vertical = 5.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.AutoMirrored.Rounded.Undo, contentDescription = actionLabel, tint = colors.brandPrimaryInk, modifier = Modifier.size(14.dp))
            Spacer(Modifier.width(4.dp))
            Text(actionLabel, style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
        }
    }
}

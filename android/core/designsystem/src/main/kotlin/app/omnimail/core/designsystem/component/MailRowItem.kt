package app.omnimail.core.designsystem.component

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.Archive
import androidx.compose.material.icons.rounded.Check
import app.omnimail.core.designsystem.icon.Schedule
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.SwipeToDismissBox
import androidx.compose.material3.SwipeToDismissBoxValue
import androidx.compose.material3.Text
import androidx.compose.material3.rememberSwipeToDismissBoxState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 统一邮件列表行组件：支持左右滑归档/稍后处理、长按多选、VIP徽章与内联动作芯片。
 */
@OptIn(ExperimentalMaterial3Api::class, ExperimentalFoundationApi::class)
@Composable
fun MailRowItem(
    message: MailMessage,
    isSelected: Boolean = false,
    isActiveInReader: Boolean = false,
    swipeRightLabel: String = "归档",
    swipeLeftLabel: String = "稍后处理",
    onClick: () -> Unit,
    onLongClick: () -> Unit,
    onStarToggle: () -> Unit,
    onCopyOtp: (String) -> Unit,
    onSwipeArchive: () -> Unit,
    onSwipeSnooze: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val dismissState = rememberSwipeToDismissBoxState(
        confirmValueChange = { value ->
            when (value) {
                SwipeToDismissBoxValue.StartToEnd -> {
                    onSwipeArchive()
                    false
                }
                SwipeToDismissBoxValue.EndToStart -> {
                    onSwipeSnooze()
                    false
                }
                SwipeToDismissBoxValue.Settled -> false
            }
        }
    )

    SwipeToDismissBox(
        state = dismissState,
        modifier = modifier.fillMaxWidth(),
        backgroundContent = {
            val dir = dismissState.dismissDirection
            val bg = when (dir) {
                SwipeToDismissBoxValue.StartToEnd -> colors.statusSuccessBg
                SwipeToDismissBoxValue.EndToStart -> colors.statusWarningBg
                SwipeToDismissBoxValue.Settled -> Color.Transparent
            }
            Row(
                modifier = Modifier.fillMaxSize().background(bg).padding(horizontal = 20.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = if (dir == SwipeToDismissBoxValue.StartToEnd) Arrangement.Start else Arrangement.End
            ) {
                if (dir == SwipeToDismissBoxValue.StartToEnd) {
                    Icon(Icons.Rounded.Archive, contentDescription = swipeRightLabel, tint = colors.statusSuccess)
                    Spacer(Modifier.width(6.dp))
                    Text(swipeRightLabel, style = OmniTheme.typography.subjectEmphasis, color = colors.statusSuccess)
                } else if (dir == SwipeToDismissBoxValue.EndToStart) {
                    Text(swipeLeftLabel, style = OmniTheme.typography.subjectEmphasis, color = colors.statusWarning)
                    Spacer(Modifier.width(6.dp))
                    Icon(Icons.Rounded.Schedule, contentDescription = swipeLeftLabel, tint = colors.statusWarning)
                }
            }
        }
    ) {
        val rowBg = if (isSelected || isActiveInReader) colors.bgSelected else colors.bgCard
        val avatarColor = parseHexColor(message.senderAvatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)

        Row(
            modifier = Modifier
                .fillMaxWidth()
                .background(rowBg)
                .combinedClickable(onClick = onClick, onLongClick = onLongClick)
                .padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.Top
        ) {
            Box(
                modifier = Modifier
                    .size(OmniTheme.touch.avatarSize)
                    .clip(RoundedCornerShape(12.dp))
                    .background(if (isSelected) colors.brandAccent else avatarColor.copy(alpha = 0.16f)),
                contentAlignment = Alignment.Center
            ) {
                if (isSelected) {
                    Icon(Icons.Rounded.Check, contentDescription = "已选", tint = Color.White, modifier = Modifier.size(18.dp))
                } else {
                    Text(message.senderAvatarText, style = OmniTheme.typography.senderUnread, color = avatarColor)
                }
            }
            Spacer(Modifier.width(11.dp))
            Column(modifier = Modifier.weight(1f)) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Row(
                        modifier = Modifier.weight(1f),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        if (message.isUnread) {
                            Box(Modifier.size(7.dp).clip(CircleShape).background(colors.brandAccent))
                            Spacer(Modifier.width(5.dp))
                        }
                        Text(
                            text = message.senderName,
                            style = if (message.isUnread) OmniTheme.typography.senderUnread else OmniTheme.typography.senderRead,
                            color = if (message.isUnread) colors.textInk else colors.textBody,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.weight(1f, fill = false)
                        )
                        if (message.isVip) {
                            Spacer(Modifier.width(5.dp))
                            Text(
                                text = "VIP",
                                style = OmniTheme.typography.microTabular,
                                color = colors.statusWarning,
                                modifier = Modifier.clip(RoundedCornerShape(5.dp)).background(colors.statusWarningBg).padding(horizontal = 5.dp, vertical = 1.dp)
                            )
                        }
                    }
                    Spacer(Modifier.width(8.dp))
                    Text(message.timeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
                }
                Spacer(Modifier.height(2.dp))
                Text(message.subject, style = OmniTheme.typography.subjectEmphasis, color = if (message.isUnread) colors.textInk else colors.textBody, maxLines = 1, overflow = TextOverflow.Ellipsis)
                if (message.otpSignal != null || message.attachments.isNotEmpty() || message.labels.isNotEmpty()) {
                    Spacer(Modifier.height(2.dp))
                    Text(message.snippet, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 2, overflow = TextOverflow.Ellipsis)
                }
                MailRowChips(message = message, onCopyOtp = onCopyOtp, onStarToggle = onStarToggle)
            }
        }
    }
}

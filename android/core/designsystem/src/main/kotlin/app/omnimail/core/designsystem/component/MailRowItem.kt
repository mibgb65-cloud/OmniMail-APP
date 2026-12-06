package app.omnimail.core.designsystem.component

import androidx.compose.animation.*
import androidx.compose.animation.core.tween
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.designsystem.icon.Archive
import app.omnimail.core.designsystem.icon.Schedule
import app.omnimail.core.designsystem.icon.StarBorder
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 画板 00.02 & 03.01：高保真邮件列表单元（未读实心头像/已读描边浅底头像、来源色标胶囊、蓝色未读时间、保留头像圆勾选多选态与按需底部胶囊）。
 */
@OptIn(ExperimentalMaterial3Api::class, ExperimentalFoundationApi::class)
@Composable
fun MailRowItem(
    message: MailMessage,
    isSelected: Boolean = false,
    batchModeActive: Boolean = false,
    isActiveInReader: Boolean = false,
    sourceTagLabel: String? = null,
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
                SwipeToDismissBoxValue.StartToEnd -> { onSwipeArchive(); false }
                SwipeToDismissBoxValue.EndToStart -> { onSwipeSnooze(); false }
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
        val rowBg by animateColorAsState(
            targetValue = if (isSelected || isActiveInReader) colors.bgSelected else colors.bgCard,
            animationSpec = tween(180, easing = OmniMotion.EmphasizedEasing),
            label = "mailRowBg"
        )
        val avatarColor = parseHexColor(message.senderAvatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
        val avatarShape = RoundedCornerShape(12.dp)

        Row(
            modifier = Modifier.fillMaxWidth().background(rowBg).combinedClickable(onClick = onClick, onLongClick = onLongClick).padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.Top
        ) {
            AnimatedVisibility(
                visible = batchModeActive || isSelected,
                enter = expandHorizontally(tween(180)) + fadeIn(tween(150)),
                exit = shrinkHorizontally(tween(150)) + fadeOut(tween(120))
            ) {
                Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = 9.dp, end = 9.dp)) {
                    Box(
                        modifier = Modifier.size(20.dp).clip(CircleShape).background(if (isSelected) colors.brandAccent else Color.Transparent)
                            .border(1.5.dp, if (isSelected) colors.brandAccent else colors.borderStrong, CircleShape),
                        contentAlignment = Alignment.Center
                    ) {
                        if (isSelected) Icon(Icons.Rounded.Check, contentDescription = "已选", tint = Color.White, modifier = Modifier.size(13.dp))
                    }
                }
            }

            Box(
                modifier = Modifier.size(OmniTheme.touch.avatarSize).clip(avatarShape)
                    .background(if (message.isUnread) avatarColor else avatarColor.copy(alpha = 0.13f))
                    .then(if (!message.isUnread) Modifier.border(1.dp, avatarColor.copy(alpha = 0.28f), avatarShape) else Modifier),
                contentAlignment = Alignment.Center
            ) {
                Text(message.senderAvatarText, style = OmniTheme.typography.senderUnread, color = if (message.isUnread) Color.White else avatarColor)
            }
            Spacer(Modifier.width(11.dp))
            Column(modifier = Modifier.weight(1f)) {
                Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Row(modifier = Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically) {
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
                        if (!sourceTagLabel.isNullOrBlank()) {
                            Spacer(Modifier.width(6.dp))
                            val tagShape = RoundedCornerShape(6.dp)
                            Text(
                                text = sourceTagLabel,
                                style = OmniTheme.typography.microTabular,
                                color = if (message.isUnread) colors.brandAccent else colors.textSecondary,
                                maxLines = 1,
                                modifier = Modifier
                                    .clip(tagShape)
                                    .background(if (message.isUnread) colors.bgSelected else colors.bgSurface)
                                    .border(1.dp, if (message.isUnread) colors.borderSelected.copy(alpha = 0.45f) else colors.borderDefault, tagShape)
                                    .padding(horizontal = 6.dp, vertical = 1.dp)
                            )
                        }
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
                    Spacer(Modifier.width(6.dp))
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        modifier = Modifier.clip(RoundedCornerShape(6.dp)).clickable(onClick = onStarToggle).padding(horizontal = 2.dp, vertical = 1.dp)
                    ) {
                        Icon(
                            imageVector = if (message.isStarred) Icons.Rounded.Star else Icons.Outlined.StarBorder,
                            contentDescription = "切换星标",
                            tint = if (message.isStarred) colors.statusWarning else colors.textMuted.copy(alpha = 0.45f),
                            modifier = Modifier.size(14.5.dp)
                        )
                        Spacer(Modifier.width(3.dp))
                        Text(
                            text = message.timeLabel,
                            style = OmniTheme.typography.microTabular.copy(fontWeight = if (message.isUnread) FontWeight.Bold else FontWeight.Medium),
                            color = if (message.isUnread) colors.brandAccent else colors.textMuted
                        )
                    }
                }
                Spacer(Modifier.height(2.5.dp))
                Text(message.subject, style = OmniTheme.typography.subjectEmphasis, color = if (message.isUnread) colors.textInk else colors.textBody, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Spacer(Modifier.height(2.dp))
                Text(message.snippet, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                MailRowChips(message = message, onCopyOtp = onCopyOtp)
            }
        }
    }
}

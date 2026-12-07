package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.ChatConversationKind
import app.omnimail.core.contract.model.ContactProfile
import app.omnimail.core.contract.model.PeopleChatThread
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.omniSegmentedSheetItem
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

@Composable
internal fun PeopleVipStripCard(
    vipContacts: List<ContactProfile>,
    threads: List<PeopleChatThread>,
    onOpenChatThread: (String) -> Unit,
    onOpenContacts: () -> Unit
) {
    val colors = OmniTheme.colors
    ElevatedSheetSurface {
        Row(
            modifier = Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(horizontal = 14.dp, vertical = 10.dp),
            horizontalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            vipContacts.forEach { c ->
                val av = parseHexColor(c.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                val matched = threads.firstOrNull { it.primaryEmail.equals(c.primaryEmail, true) }
                val unread = matched?.unreadCount ?: 0
                Column(
                    horizontalAlignment = Alignment.CenterHorizontally,
                    modifier = Modifier.width(52.dp).clickable {
                        if (matched != null) onOpenChatThread(matched.id) else onOpenContacts()
                    }
                ) {
                    Box(Modifier.size(42.dp)) {
                        Box(
                            modifier = Modifier.size(40.dp).align(Alignment.Center).clip(CircleShape).background(av.copy(alpha = 0.16f))
                                .border(if (c.isVip || unread > 0) 2.dp else 1.dp, if (c.isVip || unread > 0) colors.brandAccent else colors.borderDefault, CircleShape),
                            contentAlignment = Alignment.Center
                        ) {
                            Text(c.avatarText, style = OmniTheme.typography.senderUnread, color = av)
                        }
                        if (unread > 0) {
                            Box(
                                modifier = Modifier.align(Alignment.TopEnd).clip(CircleShape).background(colors.brandAccent).padding(horizontal = 4.5.dp, vertical = 1.dp),
                                contentAlignment = Alignment.Center
                            ) {
                                Text("${unread.coerceAtMost(99)}", fontSize = 9.5.sp, fontWeight = FontWeight.Bold, color = colors.bgCard)
                            }
                        }
                    }
                    Spacer(Modifier.height(4.dp))
                    Text(c.displayName, style = OmniTheme.typography.microTabular, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
}

@Composable
internal fun PeopleConversationRowItem(
    item: PeopleChatThread,
    isFirst: Boolean,
    isLast: Boolean,
    modifier: Modifier = Modifier,
    onClick: () -> Unit
) {
    val colors = OmniTheme.colors
    val av = parseHexColor(item.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
    val isMuted = item.kind == ChatConversationKind.SUBSCRIPTION_DIGEST
    val avatarShape = if (item.kind == ChatConversationKind.DIRECT) CircleShape else RoundedCornerShape(12.dp)

    Column(
        modifier = modifier.fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
            .omniSegmentedSheetItem(isFirst, isLast, colors.bgCard, colors.borderDefault, OmniTheme.radius.elevatedSheet)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().clickable(onClick = onClick).padding(horizontal = 14.dp, vertical = 12.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Box(Modifier.size(42.dp).clip(avatarShape).background(av.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                Text(item.avatarText, style = OmniTheme.typography.senderUnread, color = av)
            }
            Spacer(Modifier.width(12.dp))
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Text(item.title, style = OmniTheme.typography.senderUnread, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                    Spacer(Modifier.width(8.dp))
                    Text(item.timeLabel, style = OmniTheme.typography.microTabular, color = if (item.unreadCount > 0 && !isMuted) colors.brandAccent else colors.textMuted)
                }
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Text(
                        text = item.lastMessagePreview,
                        style = OmniTheme.typography.captionSummary,
                        color = if (item.unreadCount > 0 && !isMuted) colors.textInk else colors.textSecondary,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f)
                    )
                    if (item.unreadCount > 0) {
                        Spacer(Modifier.width(8.dp))
                        Box(
                            modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(if (isMuted) colors.bgSubtle else colors.brandAccent).padding(horizontal = 6.dp, vertical = 1.5.dp),
                            contentAlignment = Alignment.Center
                        ) {
                            Text("${item.unreadCount}", style = OmniTheme.typography.microTabular, color = if (isMuted) colors.textSecondary else colors.bgCard)
                        }
                    }
                }
            }
        }
        if (!isLast) {
            HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 68.dp))
        }
    }
}

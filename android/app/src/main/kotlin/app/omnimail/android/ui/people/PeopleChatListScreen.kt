package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.ChatConversationKind
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.OmniSearchBar
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.component.omniSegmentedSheetItem
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 画板 11.01/02：People Chat 对话收件箱主页（虚拟化 LazyColumn 会话列表 + VIP 置顶栏）。
 */
@Composable
fun PeopleChatListScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBackToUnifiedInbox: () -> Unit,
    onOpenChatThread: (String) -> Unit,
    onOpenContacts: () -> Unit
) {
    val colors = OmniTheme.colors
    val threads by bundle.peopleContacts.observePeopleThreads(spaceId).collectAsState(initial = emptyList())
    val contacts by bundle.peopleContacts.observeContacts(spaceId).collectAsState(initial = emptyList())
    var search by remember { mutableStateOf("") }
    var selectedKind by remember { mutableStateOf<ChatConversationKind?>(null) }

    val filtered = threads.filter { t ->
        (selectedKind == null || t.kind == selectedKind) &&
            (search.isBlank() || t.title.contains(search, true) || t.lastMessagePreview.contains(search, true))
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "对话收件箱",
            onBack = onBackToUnifiedInbox,
            backLabel = "收件箱",
            actions = {
                Row(modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgCard).border(1.dp, colors.borderDefault, RoundedCornerShape(999.dp)).padding(3.dp)) {
                    Text(
                        text = "邮件",
                        style = OmniTheme.typography.microTabular,
                        color = colors.textSecondary,
                        modifier = Modifier.clip(RoundedCornerShape(999.dp)).clickable(onClick = onBackToUnifiedInbox).padding(horizontal = 10.dp, vertical = 4.dp)
                    )
                    Text(
                        text = "对话",
                        style = OmniTheme.typography.microTabular,
                        color = colors.brandPrimaryInk,
                        modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.brandPrimary).padding(horizontal = 10.dp, vertical = 4.dp)
                    )
                }
            }
        )

        OmniSearchBar(query = search, onQueryChange = { search = it }, placeholder = "搜索联系人、聊天话题或 #标签...")

        Row(
            modifier = Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            listOf(
                null to "全部 ${threads.size}",
                ChatConversationKind.DIRECT to "真人对话 ${threads.count { it.kind == ChatConversationKind.DIRECT }}",
                ChatConversationKind.GROUP_DISCUSSION to "多人讨论 ${threads.count { it.kind == ChatConversationKind.GROUP_DISCUSSION }}",
                ChatConversationKind.SUBSCRIPTION_DIGEST to "通知收纳 ${threads.count { it.kind == ChatConversationKind.SUBSCRIPTION_DIGEST }}"
            ).forEach { (kind, label) ->
                val active = selectedKind == kind
                Box(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(if (active) colors.brandPrimary else colors.bgCard)
                        .border(1.dp, if (active) colors.brandPrimary else colors.borderDefault, RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable { selectedKind = kind }.padding(horizontal = 12.dp, vertical = 6.dp)
                ) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textInk)
                }
            }
        }

        LazyColumn(
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(bottom = 24.dp)
        ) {
            item(key = "vip-row") {
                ElevatedSheetSurface {
                    Column(Modifier.padding(14.dp)) {
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                            Text("★ VIP 特别关注人", style = OmniTheme.typography.microTabular, color = colors.statusWarning)
                            Text("管理通讯录 >", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable(onClick = onOpenContacts))
                        }
                        Spacer(Modifier.height(10.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(16.dp)) {
                            contacts.filter { !it.isBlocked }.forEach { c ->
                                val av = parseHexColor(c.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                                val matchedThread = threads.firstOrNull { it.primaryEmail.equals(c.primaryEmail, true) }
                                Column(
                                    horizontalAlignment = Alignment.CenterHorizontally,
                                    modifier = Modifier.clickable {
                                        if (matchedThread != null) onOpenChatThread(matchedThread.id) else onOpenContacts()
                                    }
                                ) {
                                    Box(
                                        modifier = Modifier.size(44.dp).clip(CircleShape).background(av.copy(alpha = 0.16f))
                                            .border(if (c.isVip) 2.dp else 1.dp, if (c.isVip) av else colors.borderDefault, CircleShape),
                                        contentAlignment = Alignment.Center
                                    ) {
                                        Text(c.avatarText, style = OmniTheme.typography.senderUnread, color = av)
                                    }
                                    Spacer(Modifier.height(4.dp))
                                    Text(c.displayName, style = OmniTheme.typography.microTabular, color = colors.textInk)
                                }
                            }
                        }
                    }
                }
                Spacer(Modifier.height(10.dp))
            }

            if (filtered.isEmpty()) {
                item(key = "people-empty") {
                    ElevatedSheetSurface {
                        EmptyInboxZeroCard(
                            title = if (search.isNotBlank()) "未找到匹配的对话" else "当前分类暂无对话",
                            subtitle = "切换至「全部」分类可浏览跨邮箱自动归并的全部往来会话。",
                            primaryActionLabel = if (selectedKind != null || search.isNotBlank()) "查看全部对话" else null,
                            onPrimaryAction = { selectedKind = null; search = "" }
                        )
                    }
                }
            } else itemsIndexed(filtered, key = { _, item -> item.id }) { idx, item ->
                val av = parseHexColor(item.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                Column(
                    modifier = Modifier.animateItem().fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                        .omniSegmentedSheetItem(idx == 0, idx == filtered.lastIndex, colors.bgCard, colors.borderDefault, OmniTheme.radius.elevatedSheet)
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth().clickable { onOpenChatThread(item.id) }.padding(14.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(Modifier.size(42.dp).clip(CircleShape).background(av.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                            Text(item.avatarText, style = OmniTheme.typography.senderUnread, color = av)
                        }
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                                Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically) {
                                    Text(item.title, style = OmniTheme.typography.senderUnread, color = colors.textInk, maxLines = 1, modifier = Modifier.weight(1f, fill = false))
                                    if (item.mergedAliases.isNotEmpty()) {
                                        Spacer(Modifier.width(6.dp))
                                        Text(
                                            text = "跨${1 + item.mergedAliases.size}邮箱",
                                            style = OmniTheme.typography.microTabular,
                                            color = colors.brandAccent,
                                            modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgSelected).padding(horizontal = 7.dp, vertical = 1.dp)
                                        )
                                    }
                                }
                                Spacer(Modifier.width(8.dp))
                                Text(item.timeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
                            }
                            Spacer(Modifier.height(3.dp))
                            Text(item.lastMessagePreview, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 2)
                        }
                        if (item.unreadCount > 0) {
                            Spacer(Modifier.width(8.dp))
                            Box(Modifier.size(20.dp).clip(CircleShape).background(colors.brandAccent), contentAlignment = Alignment.Center) {
                                Text("${item.unreadCount}", style = OmniTheme.typography.microTabular, color = colors.bgCard)
                            }
                        }
                    }
                    if (idx < filtered.lastIndex) {
                        HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 68.dp))
                    }
                }
            }
        }
    }
}

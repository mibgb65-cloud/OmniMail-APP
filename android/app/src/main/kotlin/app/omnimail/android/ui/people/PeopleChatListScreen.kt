package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.DpOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.ChatConversationKind
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.theme.OmniTheme

private enum class PeopleFilterMode { ALL, UNREAD, PEOPLE_ONLY, AUTOMATED_ONLY }

/**
 * 画板 11.01/02：People Chat 极简双行对话列表（大一统时间流 + 双色未读胶囊 + 轻量筛选菜单）。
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
    var filterMode by remember { mutableStateOf(PeopleFilterMode.ALL) }
    var menuExpanded by remember { mutableStateOf(false) }

    val filtered = threads.filter { t ->
        val modeMatch = when (filterMode) {
            PeopleFilterMode.ALL -> true
            PeopleFilterMode.UNREAD -> t.unreadCount > 0
            PeopleFilterMode.PEOPLE_ONLY -> t.kind != ChatConversationKind.SUBSCRIPTION_DIGEST
            PeopleFilterMode.AUTOMATED_ONLY -> t.kind == ChatConversationKind.SUBSCRIPTION_DIGEST
        }
        modeMatch && (search.isBlank() || t.title.contains(search, true) || t.lastMessagePreview.contains(search, true))
    }
    val vipContacts = contacts.filter { !it.isBlocked }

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

        Box(Modifier.fillMaxWidth().padding(bottom = 10.dp)) {
            OmniSearchBar(
                query = search,
                onQueryChange = { search = it },
                placeholder = "搜索联系人、对话消息…",
                onFilterClick = { menuExpanded = true }
            )
            Box(Modifier.align(Alignment.BottomEnd).padding(end = 16.dp)) {
                DropdownMenu(
                    expanded = menuExpanded,
                    onDismissRequest = { menuExpanded = false },
                    offset = DpOffset(0.dp, 4.dp),
                    containerColor = colors.bgCard
                ) {
                    listOf(
                        PeopleFilterMode.ALL to "全部对话 (${threads.size})",
                        PeopleFilterMode.UNREAD to "仅看未读 (${threads.count { it.unreadCount > 0 }})",
                        PeopleFilterMode.PEOPLE_ONLY to "仅真人与多人讨论 (${threads.count { it.kind != ChatConversationKind.SUBSCRIPTION_DIGEST }})",
                        PeopleFilterMode.AUTOMATED_ONLY to "仅通知与订阅 (${threads.count { it.kind == ChatConversationKind.SUBSCRIPTION_DIGEST }})"
                    ).forEach { (mode, label) ->
                        val active = filterMode == mode
                        DropdownMenuItem(
                            text = {
                                Text(
                                    text = label,
                                    fontSize = 13.sp,
                                    fontWeight = if (active) FontWeight.Bold else FontWeight.Medium,
                                    color = if (active) colors.brandAccent else colors.textInk
                                )
                            },
                            onClick = { filterMode = mode; menuExpanded = false }
                        )
                    }
                }
            }
        }

        LazyColumn(modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 24.dp)) {
            if (vipContacts.isNotEmpty() && filterMode != PeopleFilterMode.AUTOMATED_ONLY) {
                item(key = "vip-row") {
                    PeopleVipStripCard(vipContacts, threads, onOpenChatThread, onOpenContacts)
                    Spacer(Modifier.height(10.dp))
                }
            }

            if (filtered.isEmpty()) {
                item(key = "people-empty") {
                    ElevatedSheetSurface {
                        EmptyInboxZeroCard(
                            title = if (search.isNotBlank()) "未找到匹配的对话" else "当前筛选暂无对话",
                            subtitle = "切换至「全部对话」可浏览跨邮箱自动归并的全部往来会话。",
                            primaryActionLabel = if (filterMode != PeopleFilterMode.ALL || search.isNotBlank()) "查看全部对话" else null,
                            onPrimaryAction = { filterMode = PeopleFilterMode.ALL; search = "" }
                        )
                    }
                }
            } else itemsIndexed(filtered, key = { _, item -> item.id }) { idx, item ->
                PeopleConversationRowItem(
                    item = item,
                    isFirst = idx == 0,
                    isLast = idx == filtered.lastIndex,
                    modifier = Modifier.animateItem(),
                    onClick = { onOpenChatThread(item.id) }
                )
            }
        }
    }
}

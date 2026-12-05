package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.contract.model.ChatBubblePage
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.icon.FolderShared
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 11.03 & 11.04：联系人沉浸对话气泡流（游标分页 + 锚点保持上拉加载 + 按联系人定向历史补齐）。
 */
@Composable
fun PeopleChatDetailScreen(
    spaceId: String,
    chatThreadId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val listState = rememberLazyListState()
    val threads by bundle.peopleContacts.observePeopleThreads(spaceId).collectAsState(initial = emptyList())
    val thread = threads.firstOrNull { it.id == chatThreadId } ?: threads.firstOrNull()
    val liveStream by bundle.peopleContacts.observeChatBubbles(chatThreadId).collectAsState(initial = emptyList())
    val accounts by bundle.workspaceAccounts.observeAccounts(spaceId).collectAsState(initial = emptyList())

    var olderBubbles by remember(chatThreadId) { mutableStateOf<List<ChatBubbleMessage>>(emptyList()) }
    var headPage by remember(chatThreadId) { mutableStateOf(ChatBubblePage()) }
    var nextCursor by remember(chatThreadId) { mutableStateOf<String?>(null) }
    var hasMoreLocal by remember(chatThreadId) { mutableStateOf(false) }
    var isBackfillingRemote by remember(chatThreadId) { mutableStateOf(false) }
    var initialScrolled by remember(chatThreadId) { mutableStateOf(false) }
    var replyText by remember { mutableStateOf("") }
    var showDossierSheet by remember { mutableStateOf(false) }

    val displayed = remember(olderBubbles, headPage.items) {
        (olderBubbles + headPage.items).distinctBy { it.id }
    }

    LaunchedEffect(chatThreadId, liveStream.size) {
        val latest = bundle.peopleContacts.loadChatBubblesPage(chatThreadId, beforeCursor = null)
        headPage = latest
        if (olderBubbles.isEmpty()) {
            nextCursor = latest.nextCursor
            hasMoreLocal = latest.hasMoreLocal
        }
        if (latest.items.isNotEmpty()) {
            if (!initialScrolled) {
                initialScrolled = true
                listState.scrollToItem((olderBubbles.size + latest.items.size - 1).coerceAtLeast(0))
            }
            val ids = latest.items.map { it.id }.filter { it.startsWith("msg-") || it.startsWith("imap-") }
            if (ids.isNotEmpty()) runCatching { bundle.mail.toggleRead(ids, markUnread = false) }
        }
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = thread?.title ?: "对话详情",
            subtitle = "已聚合 ${1 + (thread?.mergedAliases?.size ?: 0)} 个邮箱身份 · 游标分页已启用",
            onBack = onBack,
            actions = {
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.bgSelected)
                        .border(1.dp, colors.borderSelected, RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable { showDossierSheet = true }.padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.FolderShared, null, tint = colors.brandAccent, modifier = Modifier.size(15.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("档案", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                }
            }
        )

        LazyColumn(
            state = listState,
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(horizontal = 16.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            item(key = "chat-history-header") {
                ChatHistoryActionHeader(
                    hasMoreLocal = hasMoreLocal,
                    totalLocalCount = headPage.totalLocalCount,
                    loadedCount = displayed.size,
                    canBackfillRemote = headPage.canBackfillRemote,
                    isBackfillingRemote = isBackfillingRemote,
                    onLoadOlderLocal = {
                        val cursor = nextCursor ?: return@ChatHistoryActionHeader
                        scope.launch {
                            val prevIdx = listState.firstVisibleItemIndex
                            val prevOffset = listState.firstVisibleItemScrollOffset
                            val older = bundle.peopleContacts.loadChatBubblesPage(chatThreadId, beforeCursor = cursor)
                            val added = older.items.filter { n -> olderBubbles.none { it.id == n.id } && headPage.items.none { it.id == n.id } }
                            olderBubbles = added + olderBubbles
                            nextCursor = older.nextCursor
                            hasMoreLocal = older.hasMoreLocal
                            if (added.isNotEmpty()) listState.scrollToItem(prevIdx + added.size, prevOffset)
                        }
                    },
                    onBackfillRemote = {
                        if (isBackfillingRemote) return@ChatHistoryActionHeader
                        isBackfillingRemote = true
                        scope.launch {
                            val count = runCatching { bundle.peopleContacts.backfillContactHistory(spaceId, chatThreadId) }.getOrDefault(0)
                            val refreshed = bundle.peopleContacts.loadChatBubblesPage(chatThreadId, beforeCursor = null)
                            headPage = refreshed; olderBubbles = emptyList()
                            nextCursor = refreshed.nextCursor; hasMoreLocal = refreshed.hasMoreLocal
                            isBackfillingRemote = false
                            onNotify(if (count > 0) "已从服务器静默补齐 $count 封更早往来邮件" else "服务器暂无该联系人更早往来邮件")
                        }
                    }
                )
            }

            items(displayed, key = { it.id }) { bub ->
                ChatBubbleItemRow(bub)
            }
        }

        Column(
            modifier = Modifier.fillMaxWidth().background(colors.bgCard)
                .border(1.dp, colors.borderDefault).navigationBarsPadding().padding(horizontal = 14.dp, vertical = 8.dp)
        ) {
            Text("自动匹配 ${accounts.firstOrNull()?.email ?: "默认邮箱"} 发信身份", style = OmniTheme.typography.microTabular, color = colors.textMuted)
            Spacer(Modifier.height(4.dp))
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(value = replyText, onValueChange = { replyText = it }, placeholder = { Text("像聊天一样直接回复邮件...") }, singleLine = true, modifier = Modifier.weight(1f))
                Box(
                    modifier = Modifier.height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
                        .clickable {
                            if (replyText.isNotBlank()) {
                                val textToSend = replyText; replyText = ""
                                scope.launch {
                                    runCatching { bundle.peopleContacts.sendChatReply(chatThreadId, accounts.firstOrNull()?.id ?: "acc-gmail", textToSend) }
                                        .onSuccess { listState.animateScrollToItem(displayed.size); onNotify("气泡回复已发送") }
                                        .onFailure { onNotify(it.message ?: "回复发送未通过校验") }
                                }
                            }
                        }.padding(horizontal = 18.dp),
                    contentAlignment = Alignment.Center
                ) { Text("发送", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk) }
            }
        }
    }

    if (showDossierSheet && thread != null) {
        ContactDossierSheet(thread = thread, onDismiss = { showDossierSheet = false }) {
            onNotify("已根据往来邮件创建「移动端联调讨论群」")
            showDossierSheet = false
        }
    }
}

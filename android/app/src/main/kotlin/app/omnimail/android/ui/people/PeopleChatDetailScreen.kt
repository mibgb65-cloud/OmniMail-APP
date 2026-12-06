package app.omnimail.android.ui.people

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowLeft
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.providerShortBrandName
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.*
import kotlinx.coroutines.launch

/**
 * 画板 11.03：联系人沉浸对话气泡流（白底联系人顶栏 + 话题与服务器补齐条 + 游标分页 + 悬浮圆角回复卡）。
 */
@Composable
fun PeopleChatDetailScreen(
    spaceId: String,
    chatThreadId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onNotify: (String) -> Unit
) {
    val c = OmniTheme.colors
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

    val displayed = remember(olderBubbles, headPage.items) { (olderBubbles + headPage.items).distinctBy { it.id } }

    LaunchedEffect(chatThreadId, liveStream.size) {
        val latest = bundle.peopleContacts.loadChatBubblesPage(chatThreadId, beforeCursor = null)
        headPage = latest
        if (olderBubbles.isEmpty()) {
            nextCursor = latest.nextCursor; hasMoreLocal = latest.hasMoreLocal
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

    val pill = RoundedCornerShape(999.dp)
    val av = parseHexColor(thread?.avatarHex ?: "#2563EB", c.brandAccent, ensureReadableOnDark = c.isDark)
    val latestSubject = displayed.lastOrNull()?.subjectTag?.ifBlank { thread?.title ?: "会话" } ?: (thread?.title ?: "会话")
    val activeAcc = accounts.firstOrNull()

    Column(Modifier.fillMaxSize().background(c.bgCanvas).imePadding()) {
        Column(Modifier.fillMaxWidth().background(c.bgCard).statusBarsPadding()) {
            Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.AutoMirrored.Rounded.KeyboardArrowLeft, contentDescription = "返回", tint = c.brandAccent, modifier = Modifier.size(28.dp).clip(CircleShape).clickable(onClick = onBack).padding(2.dp))
                Spacer(Modifier.width(4.dp))
                Box(Modifier.size(38.dp).clip(CircleShape).background(av.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                    Text(thread?.avatarText ?: "信", fontSize = 15.sp, fontWeight = FontWeight.Bold, color = av)
                }
                Spacer(Modifier.width(10.dp))
                Column(Modifier.weight(1f)) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        Text(thread?.title ?: "对话详情", fontSize = 16.sp, fontWeight = FontWeight.Bold, color = c.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Text("VIP", fontSize = 10.sp, fontWeight = FontWeight.Bold, color = Color(0xFFB45309), modifier = Modifier.clip(pill).background(if (c.isDark) Color(0xFF3F2B12) else Color(0xFFFEF3C7)).padding(horizontal = 7.dp, vertical = 1.5.dp))
                    }
                    Text("已聚合 ${1 + (thread?.mergedAliases?.size ?: 0)} 个邮箱身份", fontSize = 11.5.sp, color = c.textSecondary, maxLines = 1)
                }
                Row(
                    modifier = Modifier.clip(pill).background(c.bgSelected).clickable { showDossierSheet = true }.padding(horizontal = 11.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)
                ) {
                    Icon(Icons.Rounded.FolderShared, null, tint = c.brandAccent, modifier = Modifier.size(14.dp))
                    Text("档案", fontSize = 12.sp, fontWeight = FontWeight.Bold, color = c.brandAccent)
                }
            }
            HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f))
            Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()).padding(horizontal = 14.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                Text("全部往来 ${headPage.totalLocalCount.coerceAtLeast(displayed.size)}", fontSize = 11.5.sp, fontWeight = FontWeight.SemiBold, color = c.textInk, modifier = Modifier.clip(pill).background(c.bgSubtle).padding(horizontal = 10.dp, vertical = 4.dp))
                Text("# ${latestSubject.take(12)}", fontSize = 11.5.sp, fontWeight = FontWeight.Bold, color = c.brandAccent, modifier = Modifier.clip(pill).background(c.bgSelected).border(1.dp, c.brandAccent.copy(alpha = 0.45f), pill).padding(horizontal = 10.dp, vertical = 4.dp))
                if (headPage.canBackfillRemote) {
                    Row(
                        modifier = Modifier.clip(pill).background(c.bgSelected).border(1.dp, c.brandAccent.copy(alpha = 0.35f), pill)
                            .clickable(enabled = !isBackfillingRemote) {
                                isBackfillingRemote = true
                                scope.launch {
                                    val cnt = runCatching { bundle.peopleContacts.backfillContactHistory(spaceId, chatThreadId) }.getOrDefault(0)
                                    val refreshed = bundle.peopleContacts.loadChatBubblesPage(chatThreadId, beforeCursor = null)
                                    headPage = refreshed; olderBubbles = emptyList(); nextCursor = refreshed.nextCursor; hasMoreLocal = refreshed.hasMoreLocal; isBackfillingRemote = false
                                    onNotify(if (cnt > 0) "已从服务器静默补齐 $cnt 封更早往来邮件" else "服务器暂无该联系人更早往来邮件")
                                }
                            }.padding(horizontal = 10.dp, vertical = 4.dp),
                        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        if (isBackfillingRemote) CircularProgressIndicator(Modifier.size(11.dp), strokeWidth = 1.8.dp, color = c.brandAccent)
                        else Icon(Icons.Rounded.Refresh, null, tint = c.brandAccent, modifier = Modifier.size(13.dp))
                        Text(if (isBackfillingRemote) "补齐中..." else "服务器补齐", fontSize = 11.5.sp, fontWeight = FontWeight.Bold, color = c.brandAccent)
                    }
                }
            }
            HorizontalDivider(color = c.borderDefault)
        }

        LazyColumn(state = listState, modifier = Modifier.weight(1f), contentPadding = PaddingValues(horizontal = 16.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            item(key = "chat-history-header") {
                ChatHistoryActionHeader(hasMoreLocal = hasMoreLocal, totalLocalCount = headPage.totalLocalCount, loadedCount = displayed.size) {
                    val cursor = nextCursor ?: return@ChatHistoryActionHeader
                    scope.launch {
                        val prevIdx = listState.firstVisibleItemIndex; val prevOffset = listState.firstVisibleItemScrollOffset
                        val older = bundle.peopleContacts.loadChatBubblesPage(chatThreadId, beforeCursor = cursor)
                        val added = older.items.filter { n -> olderBubbles.none { it.id == n.id } && headPage.items.none { it.id == n.id } }
                        olderBubbles = added + olderBubbles; nextCursor = older.nextCursor; hasMoreLocal = older.hasMoreLocal
                        if (added.isNotEmpty()) listState.scrollToItem(prevIdx + added.size, prevOffset)
                    }
                }
            }
            items(displayed, key = { it.id }) { bub -> ChatBubbleItemRow(bub) }
        }

        val dockShape = RoundedCornerShape(22.dp)
        Column(
            modifier = Modifier.navigationBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp).fillMaxWidth()
                .shadow(if (c.isDark) 0.dp else 4.dp, dockShape, clip = false)
                .clip(dockShape).background(c.bgCard).border(1.dp, c.borderDefault, dockShape)
                .padding(horizontal = 14.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                Text("自动延续 Re: $latestSubject", fontSize = 11.5.sp, color = c.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                Text("${activeAcc?.let { providerShortBrandName(it.provider, it.displayName) } ?: "默认邮箱"} 发出", fontSize = 11.5.sp, fontWeight = FontWeight.Bold, color = c.brandAccent)
            }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Icon(Icons.Rounded.AttachFile, contentDescription = null, tint = c.textSecondary, modifier = Modifier.size(19.dp))
                BasicTextField(
                    value = replyText, onValueChange = { replyText = it }, singleLine = true,
                    textStyle = TextStyle(color = c.textInk, fontSize = 14.5.sp), cursorBrush = SolidColor(c.brandAccent), modifier = Modifier.weight(1f),
                    decorationBox = { inner -> if (replyText.isEmpty()) Text("像聊天一样直接回复邮件...", fontSize = 14.sp, color = c.textMuted); inner() }
                )
                Row(
                    modifier = Modifier.height(36.dp).clip(pill).background(c.brandPrimary)
                        .clickable {
                            if (replyText.isNotBlank()) {
                                val textToSend = replyText; replyText = ""
                                scope.launch {
                                    runCatching { bundle.peopleContacts.sendChatReply(chatThreadId, activeAcc?.id ?: "acc-gmail", textToSend) }
                                        .onSuccess { listState.animateScrollToItem(displayed.size); onNotify("气泡回复已发送") }
                                        .onFailure { onNotify(it.message ?: "回复发送未通过校验") }
                                }
                            }
                        }.padding(horizontal = 14.dp),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)
                ) {
                    Icon(Icons.AutoMirrored.Rounded.Send, null, tint = c.brandPrimaryInk, modifier = Modifier.size(14.dp))
                    Text("发送", fontSize = 13.sp, fontWeight = FontWeight.Bold, color = c.brandPrimaryInk)
                }
            }
        }
    }

    if (showDossierSheet && thread != null) {
        ContactDossierSheet(thread = thread, onDismiss = { showDossierSheet = false }) {
            onNotify("已根据往来邮件创建「移动端联调讨论群」"); showDossierSheet = false
        }
    }
}

package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.icon.Description
import app.omnimail.core.designsystem.icon.FolderShared
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 11.03 & 11.04：联系人沉浸对话气泡流（LazyColumn 自动滚底 + 软键盘 imePadding + 往来档案抽屉）。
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
    val bubbles by bundle.peopleContacts.observeChatBubbles(chatThreadId).collectAsState(initial = emptyList())
    val accounts by bundle.workspaceAccounts.observeAccounts(spaceId).collectAsState(initial = emptyList())
    var replyText by remember { mutableStateOf("") }
    var showDossierSheet by remember { mutableStateOf(false) }

    LaunchedEffect(bubbles.size) {
        if (bubbles.isNotEmpty()) {
            listState.animateScrollToItem(bubbles.lastIndex)
            val ids = bubbles.map { it.id }.filter { it.startsWith("msg-") || it.startsWith("imap-") }
            if (ids.isNotEmpty()) runCatching { bundle.mail.toggleRead(ids, markUnread = false) }
        }
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = thread?.title ?: "对话详情",
            subtitle = "已聚合 ${1 + (thread?.mergedAliases?.size ?: 0)} 个邮箱身份 · 引用已剥离",
            onBack = onBack,
            actions = {
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.bgSelected)
                        .border(1.dp, colors.borderSelected, RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable { showDossierSheet = true }.padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.FolderShared, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(15.dp))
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
            items(bubbles, key = { it.id }) { bub ->
                val outgoing = bub.isOutgoing
                Row(
                    modifier = Modifier.animateItem().fillMaxWidth(),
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
                                Icon(Icons.Rounded.Description, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(16.dp))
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
        }

        Column(
            modifier = Modifier.fillMaxWidth().background(colors.bgCard)
                .border(1.dp, colors.borderDefault).navigationBarsPadding().padding(horizontal = 14.dp, vertical = 8.dp)
        ) {
            Text("自动匹配 ${accounts.firstOrNull()?.email ?: "Gmail"} 发信身份", style = OmniTheme.typography.microTabular, color = colors.textMuted)
            Spacer(Modifier.height(4.dp))
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(value = replyText, onValueChange = { replyText = it }, placeholder = { Text("像聊天一样直接回复邮件...") }, singleLine = true, modifier = Modifier.weight(1f))
                Box(
                    modifier = Modifier.height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
                        .clickable {
                            if (replyText.isNotBlank()) {
                                val textToSend = replyText; replyText = ""
                                scope.launch {
                                    runCatching { bundle.peopleContacts.sendChatReply(chatThreadId, accounts.firstOrNull()?.id ?: "acc-gmail", textToSend) }
                                        .onSuccess { onNotify("气泡回复已发送") }
                                        .onFailure { onNotify(it.message ?: "回复发送未通过校验") }
                                }
                            }
                        }.padding(horizontal = 16.dp),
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

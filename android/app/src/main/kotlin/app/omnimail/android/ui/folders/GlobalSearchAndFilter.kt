package app.omnimail.android.ui.folders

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
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.MailRowItem
import app.omnimail.core.designsystem.component.OmniSearchBar
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 06.05 & 06.06：全局离线毫秒级全文搜索页（LazyColumn 虚拟化列表）与多维组合筛选底部浮层。
 */
@Composable
fun GlobalSearchScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onOpenMessage: (String) -> Unit
) {
    val colors = OmniTheme.colors
    var keyword by remember { mutableStateOf("") }
    var unreadOnly by remember { mutableStateOf(false) }
    var starredOnly by remember { mutableStateOf(false) }
    var hasAttachmentOnly by remember { mutableStateOf(false) }
    var vipOnly by remember { mutableStateOf(false) }
    var showFilterSheet by remember { mutableStateOf(false) }
    var results by remember { mutableStateOf<List<MailMessage>>(emptyList()) }

    LaunchedEffect(keyword, unreadOnly, starredOnly, hasAttachmentOnly, vipOnly, spaceId) {
        val q = MailSearchQuery(
            keyword = keyword.take(120), spaceId = spaceId,
            unreadOnly = unreadOnly, starredOnly = starredOnly, hasAttachmentOnly = hasAttachmentOnly, vipOnly = vipOnly
        )
        runCatching { bundle.mail.searchMessages(q) }.onSuccess { results = it }
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = "SQLite FTS 毫秒级检索",
            subtitle = "本地全文索引 · 命中 ${results.size} 封邮件",
            onBack = onBack
        )
        OmniSearchBar(
            query = keyword,
            onQueryChange = { keyword = it },
            placeholder = "输入关键词：Figma / 验证码 / 发票 / #研发...",
            onFilterClick = { showFilterSheet = true }
        )
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            listOf("设计评审", "482916", "PR #418", "PDF").forEach { tag ->
                Text(
                    text = tag,
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandAccent,
                    modifier = Modifier.clip(RoundedCornerShape(8.dp)).background(colors.bgSelected)
                        .border(1.dp, colors.borderSelected, RoundedCornerShape(8.dp))
                        .clickable { keyword = tag }.padding(horizontal = 10.dp, vertical = 5.dp)
                )
            }
        }
        if (results.isEmpty()) {
            ElevatedSheetSurface {
                EmptyInboxZeroCard(
                    title = "未命中匹配邮件",
                    subtitle = "尝试放宽多维组合筛选条件或更换检索词。",
                    primaryActionLabel = "重置筛选",
                    onPrimaryAction = { keyword = ""; unreadOnly = false; starredOnly = false; hasAttachmentOnly = false; vipOnly = false }
                )
            }
        } else {
            LazyColumn(modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 24.dp)) {
                itemsIndexed(results, key = { _, msg -> msg.id }) { idx, msg ->
                    val shape = when {
                        results.size == 1 -> RoundedCornerShape(OmniTheme.radius.elevatedSheet)
                        idx == 0 -> RoundedCornerShape(topStart = OmniTheme.radius.elevatedSheet, topEnd = OmniTheme.radius.elevatedSheet)
                        idx == results.lastIndex -> RoundedCornerShape(bottomStart = OmniTheme.radius.elevatedSheet, bottomEnd = OmniTheme.radius.elevatedSheet)
                        else -> RoundedCornerShape(0.dp)
                    }
                    Column(
                        modifier = Modifier.animateItem().fillMaxWidth().padding(horizontal = OmniTheme.spacing.sm)
                            .clip(shape).background(colors.bgCard).border(1.dp, colors.borderDefault, shape)
                    ) {
                        MailRowItem(
                            message = msg,
                            onClick = { onOpenMessage(msg.id) },
                            onLongClick = {},
                            onStarToggle = {},
                            onCopyOtp = {},
                            onSwipeArchive = {},
                            onSwipeSnooze = {}
                        )
                        if (idx < results.lastIndex) {
                            HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 62.dp))
                        }
                    }
                }
            }
        }
    }

    if (showFilterSheet) {
        AdvancedFilterBottomSheet(
            unreadOnly = unreadOnly,
            starredOnly = starredOnly,
            hasAttachmentOnly = hasAttachmentOnly,
            vipOnly = vipOnly,
            onUpdate = { u, s, a, v -> unreadOnly = u; starredOnly = s; hasAttachmentOnly = a; vipOnly = v },
            onDismiss = { showFilterSheet = false }
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AdvancedFilterBottomSheet(
    unreadOnly: Boolean,
    starredOnly: Boolean,
    hasAttachmentOnly: Boolean,
    vipOnly: Boolean,
    onUpdate: (Boolean, Boolean, Boolean, Boolean) -> Unit,
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = colors.bgCard,
        shape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    ) {
        Column(Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text("多维组合筛选", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            FilterToggleRow("仅显示未读邮件", unreadOnly) { onUpdate(it, starredOnly, hasAttachmentOnly, vipOnly) }
            FilterToggleRow("仅显示星标重点邮件", starredOnly) { onUpdate(unreadOnly, it, hasAttachmentOnly, vipOnly) }
            FilterToggleRow("仅包含本地附件", hasAttachmentOnly) { onUpdate(unreadOnly, starredOnly, it, vipOnly) }
            FilterToggleRow("仅显示 VIP 特别关注发件人", vipOnly) { onUpdate(unreadOnly, starredOnly, hasAttachmentOnly, it) }
            Spacer(Modifier.height(6.dp))
            Box(
                modifier = Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandPrimary).clickable(onClick = onDismiss),
                contentAlignment = Alignment.Center
            ) {
                Text("应用筛选条件", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
            Spacer(Modifier.height(10.dp))
        }
    }
}

@Composable
private fun FilterToggleRow(label: String, checked: Boolean, onChecked: (Boolean) -> Unit) {
    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
        Text(label, style = OmniTheme.typography.bodyReading, color = OmniTheme.colors.textInk)
        Switch(checked = checked, onCheckedChange = onChecked)
    }
}

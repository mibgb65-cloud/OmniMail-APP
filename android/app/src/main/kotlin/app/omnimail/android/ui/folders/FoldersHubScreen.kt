package app.omnimail.android.ui.folders

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 06.01：文件夹与生产力中枢（3 列生产力指标卡 + 2×2 彩色圆角 Bento + 分组信箱 + #标签与智能体邮箱）。
 */
@Composable
fun FoldersHubScreen(
    state: OmniSessionUiState,
    isDualPane: Boolean = false,
    onOpenWorkspaceSheet: () -> Unit,
    onNavigate: (OmniScreenRoute) -> Unit
) {
    val colors = OmniTheme.colors
    val isDark = colors.isDark
    val wsName = state.activeWorkspace?.name ?: "工作空间"
    fun countOf(kind: SystemFolderKind): Int = state.folderCounters.firstOrNull { it.folder == kind }?.totalCount ?: 0

    val starredCount = countOf(SystemFolderKind.STARRED).coerceAtLeast(state.inboxMessages.count { it.isStarred })
    val attachmentCount = state.inboxMessages.sumOf { it.attachments.size }.coerceAtLeast(1)
    val snoozedCount = countOf(SystemFolderKind.SNOOZED)
    val activeOutbox = state.outboxJobs.count { it.state != OutboxJobState.SENT }
    val chatCount = state.inboxMessages.map { it.senderEmail }.distinct().size.coerceAtLeast(1)
    val labelCounts = state.inboxMessages.flatMap { it.labels }.groupingBy { it }.eachCount()
    val displayLabels = if (labelCounts.isNotEmpty()) labelCounts.entries.take(3).map { it.key to it.value }
    else listOf("发票与月度财务回单" to 0, "设计评审" to 0)
    val cardShape = RoundedCornerShape(18.dp)

    Column(
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas)
            .statusBarsPadding().verticalScroll(rememberScrollState())
    ) {
        FoldersHubTopBar(
            workspaceName = wsName,
            onWorkspaceClick = onOpenWorkspaceSheet,
            onNewTagClick = { onNavigate(OmniScreenRoute.AutomationHub) }
        )
        OmniSearchBar(
            query = "",
            onQueryChange = {},
            placeholder = "搜索邮件、日程、联系人或本地附件...",
            readOnlyTrigger = true,
            onSearchBarClick = { onNavigate(OmniScreenRoute.GlobalSearch()) },
            onFilterClick = { onNavigate(OmniScreenRoute.GlobalSearch()) }
        )
        Spacer(Modifier.height(6.dp))

        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            ProductivityMetricTile(Icons.Rounded.Forum, colors.brandAccent, "$chatCount", colors.brandAccent, "对话收件箱", emphasizedBorder = true, modifier = Modifier.weight(1f)) {
                onNavigate(OmniScreenRoute.PeopleChatList)
            }
            ProductivityMetricTile(Icons.Rounded.CalendarMonth, colors.statusSuccess, "今日日程", colors.statusSuccess, "日历与日程", modifier = Modifier.weight(1f)) {
                onNavigate(OmniScreenRoute.CalendarAgenda)
            }
            ProductivityMetricTile(Icons.Rounded.Contacts, colors.brandAi, "${chatCount.coerceAtLeast(3)}", colors.textSecondary, "通讯录 VIP", modifier = Modifier.weight(1f)) {
                onNavigate(OmniScreenRoute.ContactsDirectory)
            }
        }
        Spacer(Modifier.height(10.dp))

        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            ColoredFolderBentoCard(
                icon = Icons.Outlined.StarBorder, iconTint = Color(0xFFD97706),
                tileBg = if (isDark) Color(0xFF3F2B12) else Color(0xFFFEF3C7),
                title = "星标邮件", count = starredCount, countColor = colors.textInk, modifier = Modifier.weight(1f)
            ) { onNavigate(OmniScreenRoute.FolderMessages(SystemFolderKind.STARRED, "星标邮件")) }
            ColoredFolderBentoCard(
                icon = Icons.Rounded.AttachFile, iconTint = colors.brandAccent,
                tileBg = colors.bgSelected,
                title = "本地附件库", count = attachmentCount, countColor = colors.brandAccent, modifier = Modifier.weight(1f)
            ) { onNavigate(OmniScreenRoute.AttachmentVault) }
        }
        Spacer(Modifier.height(10.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            ColoredFolderBentoCard(
                icon = Icons.Rounded.Schedule, iconTint = colors.brandAi,
                tileBg = colors.bgAiSurface,
                title = "稍后处理", count = snoozedCount, countColor = colors.textInk, modifier = Modifier.weight(1f)
            ) { onNavigate(OmniScreenRoute.FolderMessages(SystemFolderKind.SNOOZED, "稍后处理")) }
            ColoredFolderBentoCard(
                icon = Icons.AutoMirrored.Rounded.Send, iconTint = colors.statusSuccess,
                tileBg = if (isDark) Color(0xFF0E2E22) else Color(0xFFDCFCE7),
                title = "待发送队列", count = activeOutbox, countColor = colors.statusSuccess, modifier = Modifier.weight(1f)
            ) { onNavigate(OmniScreenRoute.Outbox) }
        }

        Spacer(Modifier.height(12.dp))
        Column(
            modifier = Modifier.padding(horizontal = 16.dp).fillMaxWidth()
                .shadow(if (isDark) 0.dp else 1.5.dp, cardShape, clip = false)
                .clip(cardShape).background(colors.bgCard).border(1.dp, colors.borderDefault, cardShape)
        ) {
            val draftCnt = countOf(SystemFolderKind.DRAFTS)
            GroupedMailboxRow(Icons.Rounded.Edit, "草稿箱", draftCnt, highlightCount = draftCnt > 0) {
                onNavigate(OmniScreenRoute.FolderMessages(SystemFolderKind.DRAFTS, "草稿箱"))
            }
            GroupedMailboxRow(Icons.AutoMirrored.Rounded.Send, "已发送邮件", countOf(SystemFolderKind.SENT)) {
                onNavigate(OmniScreenRoute.FolderMessages(SystemFolderKind.SENT, "已发送邮件"))
            }
            GroupedMailboxRow(Icons.Rounded.Archive, "归档资料库", countOf(SystemFolderKind.ARCHIVE), showDivider = false) {
                onNavigate(OmniScreenRoute.FolderMessages(SystemFolderKind.ARCHIVE, "归档资料库"))
            }
        }

        Spacer(Modifier.height(10.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            listOf(
                Triple(Icons.Rounded.GppMaybe, "垃圾邮件", SystemFolderKind.SPAM),
                Triple(Icons.Rounded.DeleteOutline, "回收站", SystemFolderKind.TRASH)
            ).forEach { (icon, label, folder) ->
                val pill = RoundedCornerShape(16.dp)
                Row(
                    modifier = Modifier.weight(1f).height(46.dp)
                        .shadow(if (isDark) 0.dp else 1.dp, pill, clip = false)
                        .clip(pill).background(colors.bgCard).border(1.dp, colors.borderDefault, pill)
                        .clickable { onNavigate(OmniScreenRoute.FolderMessages(folder, label)) }
                        .padding(horizontal = 14.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(icon, contentDescription = label, tint = colors.textSecondary, modifier = Modifier.size(17.dp))
                    Spacer(Modifier.width(8.dp))
                    Text(label, fontSize = 13.5.sp, fontWeight = FontWeight.Medium, color = colors.textInk, modifier = Modifier.weight(1f))
                    Text("${countOf(folder)}", fontSize = 13.sp, color = colors.textSecondary)
                }
            }
        }

        Spacer(Modifier.height(16.dp))
        Row(Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            Text("标签、收纳匣与智能体邮箱", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary, modifier = Modifier.weight(1f))
            Text("自动化规则 >", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent, modifier = Modifier.clickable { onNavigate(OmniScreenRoute.AutomationHub) })
        }
        Column(
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 4.dp).fillMaxWidth()
                .shadow(if (isDark) 0.dp else 1.5.dp, cardShape, clip = false)
                .clip(cardShape).background(colors.bgCard).border(1.dp, colors.borderDefault, cardShape)
        ) {
            val dotPalette = listOf(Color(0xFF10B981), Color(0xFF2563EB), Color(0xFFF59E0B))
            displayLabels.forEachIndexed { idx, (tag, cnt) ->
                LabelAndAgentRow(dotPalette[idx % dotPalette.size], tag, "$cnt 封") {
                    onNavigate(OmniScreenRoute.GlobalSearch("#$tag"))
                }
            }
            Row(
                modifier = Modifier.fillMaxWidth().height(52.dp).clickable { onNavigate(OmniScreenRoute.AutomationHub) }.padding(horizontal = 14.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                ProviderBrandTile(provider = MailProviderType.WORKBUDDY_AGENT, size = 26.dp, cornerRadius = 8.dp)
                Spacer(Modifier.width(10.dp))
                Text("WorkBuddy 智能体邮箱", fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = colors.textInk, modifier = Modifier.weight(1f))
                Text("自动化就绪", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.statusSuccess)
            }
        }
        DockClearanceSpacer(showDockClearance = !isDualPane)
    }
}

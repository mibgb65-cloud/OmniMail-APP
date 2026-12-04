package app.omnimail.android.ui.folders

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.AutoMode
import androidx.compose.material.icons.rounded.CalendarMonth
import androidx.compose.material.icons.rounded.Contacts
import androidx.compose.material.icons.rounded.FolderSpecial
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.Inventory2
import androidx.compose.material.icons.rounded.Outbox
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.OmniSearchBar
import app.omnimail.core.designsystem.component.WorkspaceHeader
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 06.01/02：文件夹与生产力中枢（系统文件夹计数 + 对话收件箱/通讯录/日历/自动化/附件中心入口）。
 */
@Composable
fun FoldersHubScreen(
    state: OmniSessionUiState,
    onOpenWorkspaceSheet: () -> Unit,
    onNavigate: (OmniScreenRoute) -> Unit
) {
    val colors = OmniTheme.colors
    val ws = state.activeWorkspace

    Column(
        modifier = Modifier.fillMaxSize().background(colors.bgCanvas)
            .statusBarsPadding().verticalScroll(rememberScrollState())
    ) {
        WorkspaceHeader(
            title = "文件夹与生产力中枢",
            subtitle = "${ws?.name ?: "工作空间"} · 全文索引与本地加密归档",
            unreadBadgeCount = state.folderCounters.firstOrNull { it.folder == SystemFolderKind.INBOX }?.unreadCount ?: 0,
            workspaceAvatarText = ws?.name?.take(1) ?: "工",
            workspaceAccentHex = ws?.accentHex ?: "#2563EB",
            onWorkspaceClick = onOpenWorkspaceSheet
        )
        OmniSearchBar(
            query = "",
            onQueryChange = {},
            placeholder = "离线毫秒级检索邮件、附件、联系人...",
            readOnlyTrigger = true,
            onSearchBarClick = { onNavigate(OmniScreenRoute.GlobalSearch) },
            onFilterClick = { onNavigate(OmniScreenRoute.GlobalSearch) }
        )
        Spacer(Modifier.height(10.dp))

        ElevatedSheetSurface {
            Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text("生产力模块快捷入口", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    HubTile(Icons.Rounded.Forum, "对话收件箱", "People Chat 气泡流", Modifier.weight(1f)) {
                        onNavigate(OmniScreenRoute.PeopleChatList)
                    }
                    HubTile(Icons.Rounded.Contacts, "通讯录与VIP", "重复检测一键合并", Modifier.weight(1f)) {
                        onNavigate(OmniScreenRoute.ContactsDirectory)
                    }
                }
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    HubTile(Icons.Rounded.CalendarMonth, "日历与日程", "会议 RSVP 与 AI 入历", Modifier.weight(1f)) {
                        onNavigate(OmniScreenRoute.CalendarAgenda)
                    }
                    HubTile(Icons.Rounded.AutoMode, "自动化与订阅", "规则 / 休假 / 智能体邮箱", Modifier.weight(1f)) {
                        onNavigate(OmniScreenRoute.AutomationHub)
                    }
                }
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    HubTile(Icons.Rounded.Inventory2, "本地附件中心", "只读沙箱离线查阅", Modifier.weight(1f)) {
                        onNavigate(OmniScreenRoute.AttachmentVault)
                    }
                    HubTile(Icons.Rounded.Outbox, "待发送队列", "${state.outboxJobs.size} 项缓冲任务", Modifier.weight(1f)) {
                        onNavigate(OmniScreenRoute.Outbox)
                    }
                }
            }
        }

        Spacer(Modifier.height(12.dp))
        ElevatedSheetSurface {
            Column(Modifier.padding(vertical = 8.dp)) {
                Text(
                    text = "系统文件夹与智能分类",
                    style = OmniTheme.typography.sectionTitle,
                    color = colors.textInk,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
                )
                state.folderCounters.forEachIndexed { index, item ->
                    Row(
                        modifier = Modifier.fillMaxWidth()
                            .clickable {
                                if (item.folder == SystemFolderKind.OUTBOX) {
                                    onNavigate(OmniScreenRoute.Outbox)
                                } else {
                                    onNavigate(OmniScreenRoute.FolderMessages(item.folder, item.title))
                                }
                            }
                            .padding(horizontal = 16.dp, vertical = 13.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.Rounded.FolderSpecial, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(12.dp))
                        Text(item.title, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, modifier = Modifier.weight(1f))
                        if (item.unreadCount > 0) {
                            Text(
                                text = "${item.unreadCount} 未读",
                                style = OmniTheme.typography.microTabular,
                                color = colors.brandAccent,
                                modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgSelected).padding(horizontal = 8.dp, vertical = 2.dp)
                            )
                            Spacer(Modifier.width(6.dp))
                        }
                        Text("${item.totalCount}", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                        Spacer(Modifier.width(4.dp))
                        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = colors.textMuted, modifier = Modifier.size(18.dp))
                    }
                    if (index < state.folderCounters.lastIndex) {
                        HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 48.dp))
                    }
                }
            }
        }
        Spacer(Modifier.height(OmniTheme.spacing.dockBottomClearance))
    }
}

@Composable
private fun HubTile(icon: ImageVector, title: String, desc: String, modifier: Modifier, onClick: () -> Unit) {
    val colors = OmniTheme.colors
    Column(
        modifier = modifier.clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
            .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp))
            .clickable(onClick = onClick).padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp)
    ) {
        Box(Modifier.size(32.dp).clip(RoundedCornerShape(10.dp)).background(colors.bgSelected), contentAlignment = Alignment.Center) {
            Icon(icon, contentDescription = title, tint = colors.brandAccent, modifier = Modifier.size(18.dp))
        }
        Text(title, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
        Text(desc, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 1)
    }
}

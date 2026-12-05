package app.omnimail.android.ui.contacts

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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.MergeType
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor
import kotlinx.coroutines.launch

/**
 * 画板 12.01 ~ 12.04：通讯录目录、重复联系人检测一键合并与联系人 VIP / 黑名单详情页。
 */
@Composable
fun ContactsDirectoryScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onOpenContactDetail: (String) -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val contacts by bundle.peopleContacts.observeContacts(spaceId).collectAsState(initial = emptyList())
    val duplicates by bundle.peopleContacts.observeDuplicateCandidates(spaceId).collectAsState(initial = emptyList())

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar("本地加密通讯录", "共 ${contacts.size} 位往来联系人 · VIP 与反垃圾控制", onBack)
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            duplicates.forEach { dup ->
                ElevatedSheetSurface {
                    Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.AutoMirrored.Rounded.MergeType, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(22.dp))
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text("检测到重复身份：${dup.primaryName}", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                            Text("${dup.reason}（${dup.emails.joinToString()}）", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                        }
                        Box(
                            modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.brandAi)
                                .clickable { scope.launch { bundle.peopleContacts.mergeDuplicateGroup(dup.groupId); onNotify("已合并重复联系人邮箱别名") } }
                                .padding(horizontal = 12.dp, vertical = 7.dp)
                        ) {
                            Text("一键合并", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
                        }
                    }
                }
            }

            ElevatedSheetSurface {
                contacts.forEachIndexed { idx, c ->
                    val av = parseHexColor(c.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                    Row(
                        modifier = Modifier.fillMaxWidth().clickable { onOpenContactDetail(c.id) }.padding(14.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(Modifier.size(40.dp).clip(CircleShape).background(av.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                            Text(c.avatarText, style = OmniTheme.typography.senderUnread, color = av)
                        }
                        Spacer(Modifier.width(12.dp))
                        Column(Modifier.weight(1f)) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Text("${c.displayName} · ${c.organization}", style = OmniTheme.typography.senderUnread, color = colors.textInk)
                                if (c.isVip) {
                                    Spacer(Modifier.width(6.dp))
                                    Text("VIP", style = OmniTheme.typography.microTabular, color = colors.statusWarning)
                                }
                                if (c.isBlocked) {
                                    Spacer(Modifier.width(6.dp))
                                    Text("已拉黑", style = OmniTheme.typography.microTabular, color = colors.statusDanger)
                                }
                            }
                            Text(c.primaryEmail, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                        }
                        Text("${c.interactionCount} 封", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                    }
                    if (idx < contacts.lastIndex) HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 66.dp))
                }
            }
        }
    }
}

@Composable
fun ContactDetailScreen(
    spaceId: String,
    contactId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onComposeTo: (String) -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val contacts by bundle.peopleContacts.observeContacts(spaceId).collectAsState(initial = emptyList())
    val contact = contacts.firstOrNull { it.id == contactId } ?: run {
        Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
            SecondaryTopBar("联系人档案详情", "正在读取本地加密通讯录…", onBack)
        }
        return
    }
    val av = parseHexColor(contact.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar("联系人档案详情", contact.organization, onBack)
        ElevatedSheetSurface {
            Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Box(Modifier.size(52.dp).clip(CircleShape).background(av.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                        Text(contact.avatarText, style = OmniTheme.typography.pageTitle, color = av)
                    }
                    Spacer(Modifier.width(12.dp))
                    Column {
                        Text(contact.displayName, style = OmniTheme.typography.pageTitle, color = colors.textInk)
                        Text(contact.primaryEmail, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                    }
                }
                if (contact.aliases.isNotEmpty()) {
                    Text("已归并别名：${contact.aliases.joinToString(", ")}", style = OmniTheme.typography.captionSummary, color = colors.brandAccent)
                }
                HorizontalDivider(color = colors.borderDefault)
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                    Column {
                        Text("设为 VIP 特别关注人", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                        Text("收件箱高亮徽章并优先置顶至对话收件箱", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                    }
                    Switch(checked = contact.isVip, onCheckedChange = { scope.launch { bundle.peopleContacts.toggleVip(contact.id); onNotify("已更新 VIP 状态") } })
                }
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                    Column {
                        Text("加入本地发件人黑名单", style = OmniTheme.typography.subjectEmphasis, color = colors.statusDanger)
                        Text("后续来信自动静默移入垃圾箱并禁用通知", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                    }
                    Switch(checked = contact.isBlocked, onCheckedChange = { scope.launch { bundle.peopleContacts.toggleBlocked(contact.id); onNotify("已更新拦截状态") } })
                }
                Spacer(Modifier.height(4.dp))
                Box(
                    modifier = Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandPrimary).clickable { onComposeTo(contact.primaryEmail) },
                    contentAlignment = Alignment.Center
                ) {
                    Text("向 ${contact.displayName} 撰写加密邮件", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                }
            }
        }
    }
}

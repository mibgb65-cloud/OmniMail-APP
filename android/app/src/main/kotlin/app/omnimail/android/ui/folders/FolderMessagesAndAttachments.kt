package app.omnimail.android.ui.folders

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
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
import app.omnimail.android.ui.detail.AttachmentSafePreviewSheet
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.MailRowItem
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.icon.Description
import app.omnimail.core.designsystem.icon.VerifiedUser
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 06.03：稍后处理 / 星标 / 通知收纳匣等子文件夹虚拟化邮件列表视图。
 */
@Composable
fun FolderMessagesScreen(
    spaceId: String,
    folder: SystemFolderKind,
    title: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onOpenMessage: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val messages by bundle.mail.observeMessages(spaceId, folder = folder).collectAsState(initial = emptyList())

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = title,
            subtitle = "共 ${messages.size} 封 · 本地加密索引",
            onBack = onBack
        )
        if (messages.isEmpty()) {
            ElevatedSheetSurface {
                EmptyInboxZeroCard(
                    title = "「$title」暂无邮件",
                    subtitle = "滑动归档或稍后处理的邮件会自动流转至对应文件夹。",
                    primaryActionLabel = null
                )
            }
        } else {
            LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(bottom = 24.dp)
            ) {
                itemsIndexed(messages, key = { _, msg -> msg.id }) { idx, msg ->
                    val shape = when {
                        messages.size == 1 -> RoundedCornerShape(OmniTheme.radius.elevatedSheet)
                        idx == 0 -> RoundedCornerShape(topStart = OmniTheme.radius.elevatedSheet, topEnd = OmniTheme.radius.elevatedSheet)
                        idx == messages.lastIndex -> RoundedCornerShape(bottomStart = OmniTheme.radius.elevatedSheet, bottomEnd = OmniTheme.radius.elevatedSheet)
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
                            onStarToggle = { scope.launch { bundle.mail.toggleStar(msg.id) } },
                            onCopyOtp = {},
                            onSwipeArchive = { scope.launch { bundle.mail.archiveMessages(listOf(msg.id)) } },
                            onSwipeSnooze = { scope.launch { bundle.mail.snoozeMessages(listOf(msg.id), "明早 09:00") } }
                        )
                        if (idx < messages.lastIndex) {
                            HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(start = 62.dp))
                        }
                    }
                }
            }
        }
    }
}

/**
 * 画板 06.04：本地加密附件中心（跨邮箱聚合已缓存附件 + 点击只读沙箱预览）。
 */
@Composable
fun AttachmentVaultScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onOpenSourceMail: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val attachments by bundle.mail.observeAttachments(spaceId).collectAsState(initial = emptyList())
    var previewTarget by remember { mutableStateOf<MailAttachment?>(null) }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "本地加密附件中心",
            subtitle = "AES-256 沙箱缓存 · 共 ${attachments.size} 个文件可离线查阅",
            onBack = onBack
        )
        if (attachments.isEmpty()) {
            ElevatedSheetSurface {
                EmptyInboxZeroCard(title = "暂无已缓存附件", subtitle = "收到的 PDF 与文档附件将加密缓存在当前空间。", primaryActionLabel = null)
            }
        } else {
            LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(horizontal = 16.dp, vertical = 8.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                items(attachments, key = { it.id }) { att ->
                    Row(
                        modifier = Modifier.animateItem().fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgCard)
                            .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp))
                            .clickable { previewTarget = att }.padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.Rounded.Description, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(24.dp))
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text(att.fileName, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                            Text("${att.sizeLabel} · ${att.safePreviewSummary}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                        }
                        Column(horizontalAlignment = Alignment.End) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.VerifiedUser, contentDescription = null, tint = colors.statusSuccess, modifier = Modifier.size(13.dp))
                                Spacer(Modifier.width(2.dp))
                                Text("已缓存", style = OmniTheme.typography.microTabular, color = colors.statusSuccess)
                            }
                            Text(
                                text = "溯源原信 >",
                                style = OmniTheme.typography.microTabular,
                                color = colors.brandAccent,
                                modifier = Modifier.clickable { onOpenSourceMail(att.messageId) }.padding(top = 4.dp)
                            )
                        }
                    }
                }
            }
        }
    }

    previewTarget?.let { AttachmentSafePreviewSheet(it) { previewTarget = null } }
}

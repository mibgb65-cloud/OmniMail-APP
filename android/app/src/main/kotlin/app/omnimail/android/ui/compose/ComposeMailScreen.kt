package app.omnimail.android.ui.compose

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.ScheduleSend
import androidx.compose.material.icons.automirrored.rounded.Send
import app.omnimail.core.designsystem.icon.AttachFile
import app.omnimail.core.designsystem.icon.AutoAwesome
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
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
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.DraftTonePreset
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 05.01 ~ 05.04：撰写新邮件、身份锁定提示、AI 语气润色、定时发送与漏添附件防呆确认弹层。
 */
@Composable
fun ComposeMailScreen(
    spaceId: String,
    route: OmniScreenRoute.Compose,
    bundle: OmniMailRepositoryBundle,
    onClose: () -> Unit,
    onSentNavigateOutbox: () -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val accounts by bundle.workspaceAccounts.observeAccounts(spaceId).collectAsState(initial = emptyList())

    var selectedAccountId by remember(accounts, route.lockedAccountId) {
        mutableStateOf(route.lockedAccountId ?: accounts.firstOrNull()?.id ?: "acc-gmail")
    }
    var toInput by remember { mutableStateOf(route.initialTo.ifBlank { "zhixia.lin@design.studio" }) }
    var ccInput by remember { mutableStateOf("") }
    var subject by remember { mutableStateOf(route.initialSubject) }
    var body by remember { mutableStateOf(route.initialBody) }
    var attachments by remember { mutableStateOf<List<String>>(emptyList()) }
    var scheduledTomorrow by remember { mutableStateOf(false) }
    var showAttachmentGuardDialog by remember { mutableStateOf(false) }

    fun buildDraft() = ComposeDraft(
        "draft-live", spaceId, selectedAccountId, route.lockedAccountId != null,
        toInput.split(",", ";", " ").map { it.trim() }.filter { it.isNotBlank() },
        ccInput.split(",", ";", " ").map { it.trim() }.filter { it.isNotBlank() },
        emptyList(), subject, body, attachments,
        if (scheduledTomorrow) System.currentTimeMillis() + 43_200_000L else null,
        route.replyToMessageId
    )

    fun submitDraft(bypassAttachmentGuard: Boolean) {
        val draft = buildDraft()
        val guard = bundle.composeOutbox.inspectPreSendGuard(draft)
        if (!bypassAttachmentGuard && guard.mentionsAttachmentWithoutFile) {
            showAttachmentGuardDialog = true
            return
        }
        scope.launch {
            runCatching { bundle.composeOutbox.enqueueSend(draft) }
                .onSuccess {
                    onNotify(if (scheduledTomorrow) "定时邮件已排入待发送队列" else "已投入待发送队列（支持 10 秒撤回）")
                    onSentNavigateOutbox()
                }
                .onFailure { onNotify(it.message ?: "发信草稿未通过收件人或身份校验") }
        }
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = if (route.replyToMessageId != null) "回复邮件" else "撰写新邮件",
            subtitle = if (scheduledTomorrow) "已设定明早 09:00 定时投递" else "发送进入本地 Outbox 缓冲队列",
            onBack = {
                scope.launch {
                    runCatching { bundle.composeOutbox.saveDraft(buildDraft()) }
                        .onFailure { onNotify(it.message ?: "草稿保存未通过校验") }
                    onClose()
                }
            },
            actions = {
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(if (scheduledTomorrow) colors.bgSelected else colors.bgCard)
                        .border(1.dp, if (scheduledTomorrow) colors.borderSelected else colors.borderDefault, RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable { scheduledTomorrow = !scheduledTomorrow }
                        .padding(horizontal = 10.dp, vertical = 7.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.AutoMirrored.Rounded.ScheduleSend, contentDescription = "定时", tint = colors.brandAccent, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(4.dp))
                    Text(if (scheduledTomorrow) "明早9点" else "定时", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                }
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
                        .clickable { submitDraft(false) }.padding(horizontal = 14.dp, vertical = 8.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.AutoMirrored.Rounded.Send, contentDescription = "发送", tint = colors.brandPrimaryInk, modifier = Modifier.size(15.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("发送", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                }
            }
        )

        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp)) {
            ElevatedSheetSurface {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                        if (route.lockedAccountId != null) {
                            Icon(Icons.Rounded.Lock, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(15.dp))
                            Text("原收件身份已锁定", style = OmniTheme.typography.microTabular, color = colors.brandAi)
                        }
                        accounts.forEach { acc ->
                            val sel = acc.id == selectedAccountId
                            Box(Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(if (sel) colors.brandPrimary else colors.bgSurface).clickable(enabled = route.lockedAccountId == null) { selectedAccountId = acc.id }.padding(horizontal = 10.dp, vertical = 5.dp)) {
                                Text(acc.email, style = OmniTheme.typography.microTabular, color = if (sel) colors.brandPrimaryInk else colors.textSecondary)
                            }
                        }
                    }
                    OutlinedTextField(value = toInput, onValueChange = { toInput = it }, label = { Text("收件人（支持多个逗号分隔）") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(value = ccInput, onValueChange = { ccInput = it }, label = { Text("抄送 Cc（可选）") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(value = subject, onValueChange = { subject = it }, label = { Text("邮件主题") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(body, { body = it }, label = { Text("正文（试着输入「请查收附件」测试漏添附件防呆守卫）") }, minLines = 6, modifier = Modifier.fillMaxWidth())
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                        Row(Modifier.clip(RoundedCornerShape(10.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(10.dp)).clickable { attachments = attachments + "OmniMail-Spec-Attachment-${attachments.size + 1}.pdf" }.padding(horizontal = 10.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.AttachFile, contentDescription = null, tint = colors.textInk, modifier = Modifier.size(15.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("添加附件 (${attachments.size})", style = OmniTheme.typography.microTabular, color = colors.textInk)
                        }
                        listOf(
                            DraftTonePreset.CONCISE to "精简",
                            DraftTonePreset.POLITE to "得体",
                            DraftTonePreset.FORMAL to "正式"
                        ).forEach { (preset, label) ->
                            Row(
                                modifier = Modifier.clip(RoundedCornerShape(10.dp)).background(colors.bgAiSurface)
                                    .clickable { scope.launch { runCatching { bundle.aiAssistant.refineDraftBody(body, preset) }.onSuccess { body = it }.onFailure { onNotify(it.message ?: "润色失败") } } }
                                    .padding(horizontal = 9.dp, vertical = 7.dp),
                                verticalAlignment = Alignment.CenterVertically
                            ) {
                                Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(13.dp))
                                Spacer(Modifier.width(3.dp))
                                Text(label, style = OmniTheme.typography.microTabular, color = colors.brandAi)
                            }
                        }
                    }
                    attachments.forEach { name ->
                        Text("已挂载：$name", style = OmniTheme.typography.captionSummary, color = colors.brandAccent)
                    }
                }
            }
        }
    }

    if (showAttachmentGuardDialog) {
        MissingAttachmentGuardDialog(
            onAddAttachment = { attachments = attachments + "Design-Checklist-v2.pdf"; showAttachmentGuardDialog = false },
            onSendAnyway = { showAttachmentGuardDialog = false; submitDraft(bypassAttachmentGuard = true) },
            onDismiss = { showAttachmentGuardDialog = false }
        )
    }
}

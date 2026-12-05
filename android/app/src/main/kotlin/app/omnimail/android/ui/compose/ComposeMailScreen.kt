package app.omnimail.android.ui.compose

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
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
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Lock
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.DraftTonePreset
import app.omnimail.core.contract.model.StagedAttachmentRef
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.icon.AttachFile
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.ScheduleSend
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 05.01 ~ 05.04：撰写新邮件（支持系统 OpenDocument 真实附件流、身份锁定、AI 润色与防呆确认）。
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
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val accounts by bundle.workspaceAccounts.observeAccounts(spaceId).collectAsState(initial = emptyList())
    val settings by bundle.settingsSecurity.observeSettings().collectAsState(initial = AppSettingsSnapshot())
    var selectedAccountId by remember(accounts, route.lockedAccountId) {
        mutableStateOf(route.lockedAccountId ?: accounts.firstOrNull { !it.email.endsWith("@omnimail.dev", true) }?.id ?: accounts.firstOrNull()?.id ?: "acc-gmail")
    }
    var toInput by remember { mutableStateOf(route.initialTo) }
    var ccInput by remember { mutableStateOf("") }
    var subject by remember { mutableStateOf(route.initialSubject) }
    var body by remember { mutableStateOf(route.initialBody) }
    var signatureSeeded by remember { mutableStateOf(route.initialBody.isNotBlank()) }
    LaunchedEffect(settings.mailSignature) {
        val sig = settings.mailSignature.trim()
        if (!signatureSeeded && body.isBlank() && sig.isNotBlank()) { body = "\n\n-- \n$sig"; signatureSeeded = true }
    }
    var attachmentRefs by remember { mutableStateOf<List<StagedAttachmentRef>>(emptyList()) }
    var scheduledTomorrow by remember { mutableStateOf(false) }
    var showAttachmentGuardDialog by remember { mutableStateOf(false) }

    val filePicker = rememberLauncherForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) { uris ->
        if (uris.isEmpty()) return@rememberLauncherForActivityResult
        scope.launch {
            uris.forEach { uri ->
                runCatching {
                    val picked = readUriPayload(context, uri)
                    bundle.composeOutbox.stageAttachment(spaceId, picked.fileName, picked.mimeType, picked.bytes)
                }.onSuccess { staged ->
                    attachmentRefs = attachmentRefs + staged
                    onNotify("已挂载附件：${staged.fileName}（${staged.sizeLabel}）")
                }.onFailure { err -> onNotify(err.message ?: "读取附件失败（上限 15MB）") }
            }
        }
    }

    fun buildDraft() = ComposeDraft(
        id = "draft-live", spaceId = spaceId, fromAccountId = selectedAccountId, identityLocked = route.lockedAccountId != null,
        to = toInput.split(",", ";", " ").map { it.trim() }.filter { it.isNotBlank() },
        cc = ccInput.split(",", ";", " ").map { it.trim() }.filter { it.isNotBlank() },
        subject = subject, body = body, attachmentRefs = attachmentRefs,
        scheduledEpochMs = if (scheduledTomorrow) System.currentTimeMillis() + 43_200_000L else null, replyToMessageId = route.replyToMessageId
    )

    fun submitDraft(bypassAttachmentGuard: Boolean) {
        val draft = buildDraft()
        if (!bypassAttachmentGuard && bundle.composeOutbox.inspectPreSendGuard(draft).mentionsAttachmentWithoutFile) {
            showAttachmentGuardDialog = true; return
        }
        scope.launch {
            runCatching { bundle.composeOutbox.enqueueSend(draft) }
                .onSuccess { onNotify(if (scheduledTomorrow) "定时邮件已排入待发送队列" else "已投入待发送队列（支持撤回窗口）"); onSentNavigateOutbox() }
                .onFailure { onNotify(it.message ?: "请检查收件人邮箱地址格式") }
        }
    }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        SecondaryTopBar(
            title = if (route.replyToMessageId != null) "回复邮件" else "撰写新邮件",
            subtitle = if (scheduledTomorrow) "已设定明早 09:00 定时投递" else "发送进入本地 Outbox 缓冲队列",
            onBack = { scope.launch { if (toInput.isNotBlank() || subject.isNotBlank() || body.isNotBlank()) runCatching { bundle.composeOutbox.saveDraft(buildDraft()) }; onClose() } },
            actions = {
                Row(Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(if (scheduledTomorrow) colors.bgSelected else colors.bgCard)
                    .border(1.dp, if (scheduledTomorrow) colors.borderSelected else colors.borderDefault, RoundedCornerShape(OmniTheme.radius.pill))
                    .clickable { scheduledTomorrow = !scheduledTomorrow }.padding(horizontal = 10.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.AutoMirrored.Rounded.ScheduleSend, "定时", tint = colors.brandAccent, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(4.dp))
                    Text(if (scheduledTomorrow) "明早9点" else "定时", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                }
                Row(Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
                    .clickable { submitDraft(false) }.padding(horizontal = 14.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.AutoMirrored.Rounded.Send, "发送", tint = colors.brandPrimaryInk, modifier = Modifier.size(15.dp))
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
                            Icon(Icons.Rounded.Lock, null, tint = colors.brandAi, modifier = Modifier.size(15.dp))
                            Text("原收件身份已锁定", style = OmniTheme.typography.microTabular, color = colors.brandAi)
                        }
                        accounts.forEach { acc ->
                            val sel = acc.id == selectedAccountId
                            Box(Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(if (sel) colors.brandPrimary else colors.bgSurface)
                                .clickable(enabled = route.lockedAccountId == null) { selectedAccountId = acc.id }.padding(horizontal = 10.dp, vertical = 5.dp)) {
                                Text(acc.email, style = OmniTheme.typography.microTabular, color = if (sel) colors.brandPrimaryInk else colors.textSecondary)
                            }
                        }
                    }
                    val fieldShape = RoundedCornerShape(OmniTheme.radius.md)
                    OutlinedTextField(toInput, { toInput = it }, label = { Text("收件人邮箱（多个用逗号分隔）") }, placeholder = { Text("user@example.com") }, singleLine = true, shape = fieldShape, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(ccInput, { ccInput = it }, label = { Text("抄送 Cc（可选）") }, singleLine = true, shape = fieldShape, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(subject, { subject = it }, label = { Text("邮件主题") }, singleLine = true, shape = fieldShape, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(body, { body = it }, label = { Text("邮件正文（支持漏添附件防呆检测）") }, minLines = 6, shape = fieldShape, modifier = Modifier.fillMaxWidth())
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                        Row(Modifier.clip(RoundedCornerShape(10.dp)).background(colors.bgSurface).border(1.dp, colors.borderDefault, RoundedCornerShape(10.dp))
                            .clickable { filePicker.launch(arrayOf("*/*")) }.padding(horizontal = 10.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.AttachFile, null, tint = colors.textInk, modifier = Modifier.size(15.dp))
                            Spacer(Modifier.width(4.dp))
                            Text("选择文件 (${attachmentRefs.size})", style = OmniTheme.typography.microTabular, color = colors.textInk)
                        }
                        listOf(DraftTonePreset.CONCISE to "精简", DraftTonePreset.POLITE to "得体", DraftTonePreset.FORMAL to "正式").forEach { (preset, label) ->
                            Row(Modifier.clip(RoundedCornerShape(10.dp)).background(colors.bgAiSurface)
                                .clickable { scope.launch { runCatching { bundle.aiAssistant.refineDraftBody(body, preset) }.onSuccess { body = it } } }
                                .padding(horizontal = 9.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.AutoAwesome, null, tint = colors.brandAi, modifier = Modifier.size(13.dp))
                                Spacer(Modifier.width(3.dp))
                                Text(label, style = OmniTheme.typography.microTabular, color = colors.brandAi)
                            }
                        }
                    }
                    attachmentRefs.forEach { ref ->
                        Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).background(colors.bgSurface).padding(horizontal = 10.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                            Text("${ref.fileName} (${ref.sizeLabel})", style = OmniTheme.typography.captionSummary, color = colors.brandAccent, modifier = Modifier.weight(1f))
                            Icon(Icons.Rounded.Close, "移除附件", tint = colors.textMuted, modifier = Modifier.size(16.dp).clickable { attachmentRefs = attachmentRefs.filterNot { it.id == ref.id } })
                        }
                    }
                }
            }
        }
    }

    if (showAttachmentGuardDialog) {
        MissingAttachmentGuardDialog({ showAttachmentGuardDialog = false; filePicker.launch(arrayOf("*/*")) },
            { showAttachmentGuardDialog = false; submitDraft(bypassAttachmentGuard = true) }) { showAttachmentGuardDialog = false }
    }
}

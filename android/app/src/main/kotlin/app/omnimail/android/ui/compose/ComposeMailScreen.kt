package app.omnimail.android.ui.compose

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 05.01 ~ 05.04：无边框圆角模态写信抽屉（发件人胶囊、收件人、可折叠抄送、主题、竖线签名与底部悬浮工具坞）。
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
    var showCcField by remember { mutableStateOf(false) }
    var subject by remember { mutableStateOf(route.initialSubject) }
    var body by remember { mutableStateOf(route.initialBody) }
    var attachmentRefs by remember { mutableStateOf<List<StagedAttachmentRef>>(emptyList()) }
    var scheduledTomorrow by remember { mutableStateOf(false) }
    var showAttachmentGuardDialog by remember { mutableStateOf(false) }
    var showAiToneStrip by remember { mutableStateOf(false) }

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

    val signatureText = settings.mailSignature.trim()
    fun buildDraft(): ComposeDraft {
        val mergedBody = if (signatureText.isNotBlank() && !body.contains(signatureText)) {
            "${body.trimEnd()}\n\n-- \n$signatureText"
        } else body
        return ComposeDraft(
            id = "draft-live", spaceId = spaceId, fromAccountId = selectedAccountId, identityLocked = route.lockedAccountId != null,
            to = toInput.split(",", ";", " ").map { it.trim() }.filter { it.isNotBlank() },
            cc = ccInput.split(",", ";", " ").map { it.trim() }.filter { it.isNotBlank() },
            subject = subject, body = mergedBody, attachmentRefs = attachmentRefs,
            scheduledEpochMs = if (scheduledTomorrow) System.currentTimeMillis() + 43_200_000L else null, replyToMessageId = route.replyToMessageId
        )
    }

    fun submitDraft(bypassAttachmentGuard: Boolean) {
        val draft = buildDraft()
        if (!bypassAttachmentGuard && bundle.composeOutbox.inspectPreSendGuard(draft).mentionsAttachmentWithoutFile) {
            showAttachmentGuardDialog = true; return
        }
        scope.launch {
            runCatching { bundle.composeOutbox.enqueueSend(draft) }
                .onSuccess { onNotify(if (scheduledTomorrow) "定时邮件已排入待发送队列" else "已投入待发送队列（支持撤回窗口）"); onSentNavigateOutbox() }
                .onFailure { onNotify(it.message ?: "请检查收件人邮箱地址与主题") }
        }
    }

    Box(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding().imePadding()) {
        val sheetShape = RoundedCornerShape(topStart = 26.dp, topEnd = 26.dp)
        Column(
            modifier = Modifier.fillMaxSize().padding(top = 6.dp).clip(sheetShape)
                .background(colors.bgCard).border(1.dp, colors.borderDefault, sheetShape)
        ) {
            ComposeSheetHeader(
                title = if (route.replyToMessageId != null) "回复邮件" else "新邮件", scheduledTomorrow = scheduledTomorrow,
                onCancel = { scope.launch { if (toInput.isNotBlank() || subject.isNotBlank() || body.isNotBlank()) runCatching { bundle.composeOutbox.saveDraft(buildDraft()) }; onClose() } },
                onToggleSchedule = { scheduledTomorrow = !scheduledTomorrow }, onSend = { submitDraft(false) }
            )
            HorizontalDivider(color = colors.borderDefault)
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState())) {
                ComposeSenderRow(accounts, selectedAccountId, route.lockedAccountId != null) {
                    val idx = accounts.indexOfFirst { it.id == selectedAccountId }
                    if (accounts.isNotEmpty()) selectedAccountId = accounts[(idx + 1) % accounts.size].id
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(horizontal = 16.dp))
                BorderlessFieldRow(
                    label = "收件人", value = toInput, placeholder = "输入邮箱地址，多个以逗号分隔",
                    keyboardType = KeyboardType.Email, onValueChange = { toInput = it },
                    trailing = if (!showCcField && ccInput.isBlank()) {
                        { Text("抄送/密送", style = OmniTheme.typography.captionSummary, color = colors.textSecondary, modifier = Modifier.clickable { showCcField = true }) }
                    } else null
                )
                AnimatedVisibility(visible = showCcField || ccInput.isNotBlank()) {
                    Column {
                        HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(horizontal = 16.dp))
                        BorderlessFieldRow("抄送", ccInput, "可选抄送邮箱地址", KeyboardType.Email, { ccInput = it })
                    }
                }
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(horizontal = 16.dp))
                BorderlessFieldRow("主题", subject, "输入清晰的邮件主题...", KeyboardType.Text, { subject = it }, boldText = true)
                HorizontalDivider(color = colors.borderDefault, modifier = Modifier.padding(horizontal = 16.dp))

                Box(Modifier.fillMaxWidth().defaultMinSize(minHeight = 190.dp).padding(horizontal = 16.dp, vertical = 14.dp)) {
                    if (body.isEmpty()) Text("直接输入邮件正文（端侧支持漏添附件防呆检测与多语气润色）...", style = OmniTheme.typography.bodyReading, color = colors.textMuted)
                    BasicTextField(
                        value = body, onValueChange = { body = it },
                        textStyle = OmniTheme.typography.bodyReading.copy(color = colors.textInk),
                        cursorBrush = SolidColor(colors.brandAccent),
                        modifier = Modifier.fillMaxWidth().defaultMinSize(minHeight = 170.dp)
                    )
                }
                if (signatureText.isNotBlank()) {
                    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                        Box(Modifier.width(3.dp).height(34.dp).clip(RoundedCornerShape(99.dp)).background(colors.borderStrong))
                        Spacer(Modifier.width(10.dp))
                        Column {
                            Text(signatureText, style = OmniTheme.typography.subjectEmphasis, color = colors.textBody)
                            Text("OmniMail Open-Source · Local-First Workspace", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                        }
                    }
                }
            }
            AnimatedVisibility(visible = showAiToneStrip) {
                Row(Modifier.fillMaxWidth().background(colors.bgAiSurface).padding(horizontal = 16.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text("AI 语气：", style = OmniTheme.typography.microTabular, color = colors.brandAi)
                    listOf(DraftTonePreset.CONCISE to "精简结论", DraftTonePreset.POLITE to "礼貌得体", DraftTonePreset.FORMAL to "正式商务", DraftTonePreset.BILINGUAL to "中英双语").forEach { (preset, label) ->
                        Text(label, style = OmniTheme.typography.microTabular, color = colors.brandAi, modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgCard).border(1.dp, colors.borderAi, RoundedCornerShape(999.dp)).clickable {
                            scope.launch { runCatching { bundle.aiAssistant.refineDraftBody(body.ifBlank { subject }, preset) }.onSuccess { body = it; showAiToneStrip = false } }
                        }.padding(horizontal = 10.dp, vertical = 4.5.dp))
                    }
                }
            }
            HorizontalDivider(color = colors.borderDefault)
            ComposeStagedAttachmentsTray(attachmentRefs, { filePicker.launch(arrayOf("*/*")) }) { id -> attachmentRefs = attachmentRefs.filterNot { it.id == id } }
            ComposeBottomFloatingToolbar(attachmentRefs.size, { filePicker.launch(arrayOf("*/*")) }, { body += it }) { showAiToneStrip = !showAiToneStrip }
        }
    }

    if (showAttachmentGuardDialog) {
        MissingAttachmentGuardDialog({ showAttachmentGuardDialog = false; filePicker.launch(arrayOf("*/*")) },
            { showAttachmentGuardDialog = false; submitDraft(bypassAttachmentGuard = true) }) { showAttachmentGuardDialog = false }
    }
}

@Composable
private fun BorderlessFieldRow(
    label: String, value: String, placeholder: String, keyboardType: KeyboardType,
    onValueChange: (String) -> Unit, boldText: Boolean = false, trailing: (@Composable () -> Unit)? = null
) {
    val colors = OmniTheme.colors
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(label, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, modifier = Modifier.width(52.dp))
        Box(Modifier.weight(1f)) {
            if (value.isEmpty()) Text(placeholder, style = OmniTheme.typography.captionSummary, color = colors.textMuted)
            BasicTextField(
                value = value, onValueChange = onValueChange, singleLine = true,
                keyboardOptions = KeyboardOptions(keyboardType = keyboardType),
                textStyle = (if (boldText) OmniTheme.typography.senderUnread else OmniTheme.typography.bodyReading).copy(color = colors.textInk),
                cursorBrush = SolidColor(colors.brandAccent),
                modifier = Modifier.fillMaxWidth()
            )
        }
        trailing?.invoke()
    }
}

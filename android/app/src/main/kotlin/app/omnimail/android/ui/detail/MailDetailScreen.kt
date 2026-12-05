package app.omnimail.android.ui.detail

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.icon.Archive
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.DeleteOutline
import app.omnimail.core.designsystem.icon.StarBorder
import app.omnimail.core.designsystem.icon.Translate
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale
import app.omnimail.core.designsystem.theme.parseHexColor
import kotlinx.coroutines.launch

/**
 * 画板 04.01 ~ 04.04：邮件详情、会话阅读器、双语翻译切换、RSVP、附件安全预览与内联回复。
 */
@Composable
fun MailDetailScreen(
    messageId: String?,
    bundle: OmniMailRepositoryBundle,
    seedMessage: MailMessage? = null,
    isEmbeddedPane: Boolean = false,
    onBack: () -> Unit,
    onOpenFullCompose: (to: String, subject: String, body: String, replyMsgId: String, lockedAccId: String) -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val clipboard = LocalClipboardManager.current
    val rootMod = Modifier.fillMaxSize().background(colors.bgCanvas).then(if (isEmbeddedPane) Modifier else Modifier.statusBarsPadding())
    if (messageId == null) {
        Box(rootMod, contentAlignment = Alignment.Center) {
            EmptyInboxZeroCard(title = "选择左侧邮件开始阅读", subtitle = "折叠屏双栏实时阅读器已就绪。", primaryActionLabel = null)
        }
        return
    }
    val message by bundle.mail.observeMessageDetail(messageId).collectAsState(initial = seedMessage)
    val msg = message ?: run {
        Column(rootMod) { if (!isEmbeddedPane) SecondaryTopBar("会话详情", "正在解密本地信件…", onBack) }
        return
    }
    val accounts by bundle.workspaceAccounts.observeAccounts(msg.spaceId).collectAsState(initial = emptyList())
    val accountEmail = accounts.firstOrNull { it.id == msg.accountId }?.email ?: msg.recipients.firstOrNull().orEmpty()
    var bilingualMode by remember(msg.id) { mutableStateOf(false) }
    var allowRemoteImages by remember(msg.id) { mutableStateOf(false) }
    var plainSourceMode by remember(msg.id) { mutableStateOf(false) }
    var quickReplySeed by remember(msg.id) { mutableStateOf("") }
    var previewAttachment by remember { mutableStateOf<MailAttachment?>(null) }
    var showAiCompanion by remember { mutableStateOf(false) }

    val summaryBullets by produceState(msg.aiSummaryBullets, msg.id) {
        runCatching { bundle.aiAssistant.summarizeMessage(msg, true) }.onSuccess { value = it }
    }
    val translatedLines by produceState(msg.translatedParagraphs, msg.id, bilingualMode) {
        if (bilingualMode) runCatching { bundle.aiAssistant.translateMessage(msg) }.onSuccess { value = it }
    }

    Column(rootMod) {
        if (!isEmbeddedPane) {
            SecondaryTopBar("会话详情", msg.labels.joinToString(" · ").ifBlank { "本地解密阅读" }, onBack) {
                TopIconBtn(Icons.Rounded.Translate, "翻译", bilingualMode) { bilingualMode = !bilingualMode }
                TopIconBtn(Icons.Rounded.AutoAwesome, "AI伴读", showAiCompanion) { showAiCompanion = true }
                TopIconBtn(Icons.Rounded.Archive, "归档") { scope.launch { bundle.mail.archiveMessages(listOf(msg.id)); onNotify("邮件已归档"); onBack() } }
                TopIconBtn(Icons.Rounded.DeleteOutline, "删除") { scope.launch { bundle.mail.moveToTrash(listOf(msg.id)); onNotify("已移至废纸篓"); onBack() } }
            }
        }
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(top = if (isEmbeddedPane) 8.dp else 0.dp, bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            ElevatedSheetSurface(horizontalMargin = if (isEmbeddedPane) 6.dp else OmniTheme.spacing.sheetHorizontalMargin) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(msg.subject, style = OmniTheme.typography.pageTitle, color = colors.textInk, modifier = Modifier.weight(1f))
                        if (isEmbeddedPane) {
                            TopIconBtn(Icons.Rounded.Translate, "翻译", bilingualMode) { bilingualMode = !bilingualMode }
                            Spacer(Modifier.width(6.dp)); TopIconBtn(Icons.Rounded.AutoAwesome, "AI伴读") { showAiCompanion = true }
                        }
                        Spacer(Modifier.width(6.dp))
                        Icon(if (msg.isStarred) Icons.Rounded.Star else Icons.Outlined.StarBorder, "星标",
                            tint = if (msg.isStarred) colors.statusWarning else colors.textMuted,
                            modifier = Modifier.size(22.dp).clickable { scope.launch { bundle.mail.toggleStar(msg.id) } })
                    }
                    val avColor = parseHexColor(msg.senderAvatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Box(Modifier.size(38.dp).clip(RoundedCornerShape(12.dp)).background(avColor.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                            Text(msg.senderAvatarText, style = OmniTheme.typography.senderUnread, color = avColor)
                        }
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text(msg.senderName, style = OmniTheme.typography.senderUnread, color = colors.textInk)
                            Text("${msg.senderEmail} → ${msg.recipients.joinToString()}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                        }
                        Text(msg.timeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
                    }
                    MailSecurityBanner(msg.securityLevel, msg.blockedTrackersCount, allowRemoteImages) { allowRemoteImages = true; onNotify("本封邮件已单次放行远程图片") }
                    if (summaryBullets.isNotEmpty()) MailAiSummaryCard(summaryBullets, msg.aiQuickReplies, { quickReplySeed = it }) { showAiCompanion = true }
                    msg.otpSignal?.let { otp -> MailOtpExtractCard(otp) { clipboard.setText(AnnotatedString(it)); onNotify("验证码 $it 已复制") } }
                    msg.inviteCard?.let { inv -> MailInviteRsvpCard(inv) { st -> scope.launch { runCatching { bundle.calendarRules.respondToInvite(inv.eventId, st) }.onSuccess { onNotify("已更新回执：${st.name}") }.onFailure { onNotify(it.message ?: "回执更新失败") } } } }
                    HorizontalDivider(color = colors.borderDefault)
                    if (msg.bodyHtml.isNotBlank()) {
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                            Text(if (plainSourceMode) "纯文本阅读模式" else "零脚本 HTML 安全沙盒", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                            Text(if (plainSourceMode) "切换富排版 >" else "切换纯文本 >", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable { plainSourceMode = !plainSourceMode })
                        }
                    }
                    if (msg.bodyHtml.isNotBlank() && !plainSourceMode) {
                        MailHtmlSandboxWebView(
                            msg.id, msg.bodyHtml, msg.bodyPlain, allowRemoteImages, msg.securityLevel,
                            fetchProxiedImage = { url -> bundle.mail.fetchSanitizedRemoteImage(msg.id, url) }
                        ) { onNotify("高危钓鱼邮件已拦截外部跳转") }
                    } else {
                        Text(msg.bodyPlain, style = OmniTheme.typography.bodyReading, color = colors.textInk)
                    }
                    AnimatedVisibility(visible = bilingualMode && translatedLines.isNotEmpty(), enter = expandVertically() + fadeIn(), exit = shrinkVertically() + fadeOut()) {
                        Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface).padding(12.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            Text("双语对照译文（端侧免密脱敏）", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                            translatedLines.forEach { Text(it, style = OmniTheme.typography.bodyReading, color = colors.textBody) }
                        }
                    }
                    if (msg.attachments.isNotEmpty()) MailAttachmentsCard(msg.attachments) { previewAttachment = it }
                }
            }
        }
        InlineQuickReplyBar(
            fromEmail = accountEmail, initialText = quickReplySeed, isEmbeddedPane = isEmbeddedPane,
            onSendQuickReply = { body ->
                scope.launch { runCatching { bundle.composeOutbox.enqueueSend(ComposeDraft("d-${System.currentTimeMillis()}", msg.spaceId, msg.accountId, true, listOf(msg.senderEmail), subject = "Re: ${msg.subject}", body = body, replyToMessageId = msg.id)) }.onSuccess { onNotify("已加入待发送队列（10s 内可撤回）") }.onFailure { onNotify(it.message ?: "快捷回复未通过校验") } }
            },
            onExpandFullCompose = { seed -> onOpenFullCompose(msg.senderEmail, "Re: ${msg.subject}", seed, msg.id, msg.accountId) }
        )
    }
    val latestAttachment = previewAttachment?.let { target -> msg.attachments.firstOrNull { it.id == target.id } ?: target }
    latestAttachment?.let { AttachmentSafePreviewSheet(it, bundle, onNotify) { previewAttachment = null } }
    if (showAiCompanion) {
        ReaderInlineAiCompanionSheet(
            message = msg, audit = bundle.aiAssistant.auditMailPrivacy(msg, true), bullets = summaryBullets,
            onExtractSchedule = { scope.launch { runCatching { bundle.calendarRules.extractScheduleFromMail(msg) }.onSuccess { onNotify("已从邮件提取日程写入本地日历") }.onFailure { onNotify(it.message ?: "日程提取未通过校验") } } },
            onDraftReplyWithSuggestion = { quickReplySeed = it }, onDismiss = { showAiCompanion = false }
        )
    }
}

@Composable
private fun TopIconBtn(icon: ImageVector, desc: String, active: Boolean = false, onClick: () -> Unit) {
    val c = OmniTheme.colors
    Box(Modifier.size(36.dp).clip(CircleShape).background(if (active) c.bgSelected else c.bgCard).border(1.dp, if (active) c.borderSelected else c.borderDefault, CircleShape).omniClickableScale(0.90f, onClick = onClick), contentAlignment = Alignment.Center) {
        Icon(icon, desc, tint = if (active) c.brandAccent else c.textInk, modifier = Modifier.size(17.dp))
    }
}

package app.omnimail.android.ui.detail

import androidx.compose.animation.*
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale
import app.omnimail.core.designsystem.theme.parseHexColor
import kotlinx.coroutines.launch

/**
 * 画板 04.01 ~ 04.04 & 01.04：高保真会话阅读器（胶囊返回顶栏、画布层大标题与来源/DKIM 胶囊、悬浮阅读白板、双列附件与悬浮双胶囊回复坞）。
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
        Column(rootMod) { if (!isEmbeddedPane) SecondaryTopBar("", null, onBack, backLabel = "收件箱") }
        return
    }
    val accounts by bundle.workspaceAccounts.observeAccounts(msg.spaceId).collectAsState(initial = emptyList())
    val matchedAccount = accounts.firstOrNull { it.id == msg.accountId }
    val accountEmail = matchedAccount?.email ?: msg.recipients.firstOrNull().orEmpty()
    val sourceLabel = buildString {
        msg.labels.firstOrNull()?.take(4)?.let { append(it).append(" · ") }
        append(matchedAccount?.let { providerShortBrandName(it.provider, it.displayName) } ?: "收件箱")
    }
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

    Box(rootMod) {
        Column(Modifier.fillMaxSize()) {
            if (!isEmbeddedPane) {
                SecondaryTopBar(title = "", onBack = onBack, backLabel = "收件箱") {
                    TopIconBtn(Icons.Rounded.Archive, "归档") { scope.launch { bundle.mail.archiveMessages(listOf(msg.id)); onNotify("邮件已归档"); onBack() } }
                    TopIconBtn(if (msg.isStarred) Icons.Rounded.Star else Icons.Outlined.StarBorder, "星标", active = msg.isStarred, warnActive = true) { scope.launch { bundle.mail.toggleStar(msg.id) } }
                    TopIconBtn(Icons.Rounded.DeleteOutline, "删除") { scope.launch { bundle.mail.moveToTrash(listOf(msg.id)); onNotify("已移至废纸篓"); onBack() } }
                    TopIconBtn(Icons.Rounded.Translate, "翻译", active = bilingualMode) { bilingualMode = !bilingualMode }
                }
            }
            Column(
                modifier = Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(bottom = 86.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                if (!isEmbeddedPane) {
                    Column(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 2.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Text(msg.subject, style = OmniTheme.typography.pageTitle, color = colors.textInk)
                        MailHeaderBadgesRow(sourceLabel, msg.securityLevel, msg.blockedTrackersCount, allowRemoteImages) {
                            allowRemoteImages = true; onNotify("已通过所属账户安全代理放行远程图片")
                        }
                    }
                }
                ElevatedSheetSurface(horizontalMargin = if (isEmbeddedPane) 6.dp else OmniTheme.spacing.sheetHorizontalMargin) {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(13.dp)) {
                        if (isEmbeddedPane) {
                            Row(verticalAlignment = Alignment.Top) {
                                Text(msg.subject, style = OmniTheme.typography.pageTitle, color = colors.textInk, modifier = Modifier.weight(1f))
                                TopIconBtn(Icons.Rounded.Translate, "翻译", bilingualMode) { bilingualMode = !bilingualMode }
                                TopIconBtn(if (msg.isStarred) Icons.Rounded.Star else Icons.Outlined.StarBorder, "星标", msg.isStarred, true) { scope.launch { bundle.mail.toggleStar(msg.id) } }
                            }
                            MailHeaderBadgesRow(sourceLabel, msg.securityLevel, msg.blockedTrackersCount, allowRemoteImages) {
                                allowRemoteImages = true; onNotify("已通过所属账户安全代理放行远程图片")
                            }
                        }
                        if (summaryBullets.isNotEmpty()) MailAiSummaryCard(summaryBullets) { showAiCompanion = true }
                        val avColor = parseHexColor(msg.senderAvatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Box(Modifier.size(40.dp).clip(RoundedCornerShape(12.dp)).background(avColor), contentAlignment = Alignment.Center) {
                                Text(msg.senderAvatarText, style = OmniTheme.typography.senderUnread, color = Color.White)
                            }
                            Spacer(Modifier.width(11.dp))
                            Column(Modifier.weight(1f)) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Text(msg.senderName, style = OmniTheme.typography.senderUnread, color = colors.textInk)
                                    Spacer(Modifier.width(6.dp))
                                    Text(msg.senderEmail, style = OmniTheme.typography.captionSummary, color = colors.textMuted, maxLines = 1)
                                }
                                Text("发送至 ${msg.recipients.joinToString()}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 1)
                            }
                            Text(msg.timeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
                        }
                        msg.otpSignal?.let { otp -> MailOtpExtractCard(otp) { clipboard.setText(AnnotatedString(it)); onNotify("验证码 $it 已复制") } }
                        msg.inviteCard?.let { inv -> MailInviteRsvpCard(inv) { st -> scope.launch { runCatching { bundle.calendarRules.respondToInvite(inv.eventId, st) }.onSuccess { onNotify("已更新回执：${st.name}") } } } }
                        HorizontalDivider(color = colors.borderDefault)
                        if (msg.bodyHtml.isNotBlank()) {
                            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                                Text(if (plainSourceMode) "纯文本阅读模式" else "零脚本 HTML 安全沙盒", style = OmniTheme.typography.microTabular, color = colors.textMuted)
                                Text(if (plainSourceMode) "切换富排版 >" else "切换纯文本 >", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable { plainSourceMode = !plainSourceMode })
                            }
                        }
                        if (msg.bodyHtml.isNotBlank() && !plainSourceMode) {
                            MailHtmlSandboxWebView(msg.id, msg.bodyHtml, msg.bodyPlain, allowRemoteImages, msg.securityLevel,
                                fetchProxiedImage = { url -> bundle.mail.fetchSanitizedRemoteImage(msg.id, url) }) { onNotify("高危钓鱼邮件已拦截外部跳转") }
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
                        MailQuickReplyChipsRow(msg.aiQuickReplies) { quickReplySeed = it }
                    }
                }
            }
        }
        Box(Modifier.align(Alignment.BottomCenter)) {
            InlineQuickReplyBar(
                senderName = msg.senderName, fromEmail = accountEmail, initialText = quickReplySeed, isEmbeddedPane = isEmbeddedPane,
                onOpenAiDraft = { showAiCompanion = true },
                onSendQuickReply = { body ->
                    scope.launch { runCatching { bundle.composeOutbox.enqueueSend(ComposeDraft("d-${System.currentTimeMillis()}", msg.spaceId, msg.accountId, true, listOf(msg.senderEmail), subject = "Re: ${msg.subject}", body = body, replyToMessageId = msg.id)) }.onSuccess { onNotify("已加入待发送队列（10s 内可撤回）") }.onFailure { onNotify(it.message ?: "快捷回复未通过校验") } }
                },
                onExpandFullCompose = { seed -> onOpenFullCompose(msg.senderEmail, "Re: ${msg.subject}", seed, msg.id, msg.accountId) }
            )
        }
    }
    previewAttachment?.let { target -> (msg.attachments.firstOrNull { it.id == target.id } ?: target).let { AttachmentSafePreviewSheet(it, bundle, onNotify) { previewAttachment = null } } }
    if (showAiCompanion) {
        ReaderInlineAiCompanionSheet(msg, bundle.aiAssistant.auditMailPrivacy(msg, true), summaryBullets,
            { scope.launch { runCatching { bundle.calendarRules.extractScheduleFromMail(msg) }.onSuccess { onNotify("已从邮件提取日程写入本地日历") } } },
            { quickReplySeed = it }) { showAiCompanion = false }
    }
}

@Composable
private fun TopIconBtn(icon: ImageVector, desc: String, active: Boolean = false, warnActive: Boolean = false, onClick: () -> Unit) {
    val c = OmniTheme.colors
    val tint = when {
        active && warnActive -> c.statusWarning
        active -> c.brandAccent
        else -> c.textInk
    }
    Box(Modifier.size(42.dp, 46.dp).omniClickableScale(0.90f, onClick = onClick), contentAlignment = Alignment.Center) {
        Box(Modifier.size(36.dp).clip(CircleShape).background(if (active && !warnActive) c.bgSelected else c.bgCard).border(1.dp, if (active && !warnActive) c.borderSelected else c.borderDefault, CircleShape), contentAlignment = Alignment.Center) {
            Icon(icon, desc, tint = tint, modifier = Modifier.size(17.dp))
        }
    }
}

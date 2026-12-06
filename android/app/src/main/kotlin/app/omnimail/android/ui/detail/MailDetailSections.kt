package app.omnimail.android.ui.detail

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.*
import app.omnimail.core.designsystem.component.attachmentBadgeStyle
import app.omnimail.core.designsystem.icon.*
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 04.01 ~ 04.04：画布层来源与 DKIM 胶囊条、编号式 AI 摘要卡、双列彩色格式标附件卡、快捷建议芯片、OTP 与 RSVP 卡。
 */
@Composable
internal fun MailHeaderBadgesRow(
    sourceLabel: String,
    level: SecurityBannerLevel,
    blockedTrackers: Int,
    remoteImagesAllowed: Boolean,
    onAllowRemoteImages: () -> Unit
) {
    val colors = OmniTheme.colors
    val pill = RoundedCornerShape(999.dp)
    val (secBg, secFg, secIcon, secText) = when (level) {
        SecurityBannerLevel.VERIFIED -> BadgeQuad(colors.statusSuccessBg, colors.statusSuccess, Icons.Rounded.VerifiedUser, "DKIM 签名可信 · 域名已校验")
        SecurityBannerLevel.TRACKER_BLOCKED -> BadgeQuad(
            colors.statusSuccessBg,
            colors.statusSuccess,
            Icons.Rounded.Shield,
            if (remoteImagesAllowed) "DKIM 签名可信 · 已受控代理加载外链图" else "DKIM 签名可信 · 已拦截 $blockedTrackers 个追踪像素"
        )
        SecurityBannerLevel.PHISHING_RISK -> BadgeQuad(colors.statusDangerBg, colors.statusDanger, Icons.Rounded.GppMaybe, "高危仿冒预警 · 已禁用外链跳转")
    }

    Row(
        modifier = Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()),
        horizontalArrangement = Arrangement.spacedBy(7.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (sourceLabel.isNotBlank()) {
            Text(sourceLabel, style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clip(pill).background(colors.bgSelected).border(1.dp, colors.borderSelected.copy(alpha = 0.5f), pill).padding(horizontal = 9.dp, vertical = 3.5.dp))
        }
        Row(Modifier.clip(pill).background(secBg).border(1.dp, secFg.copy(alpha = 0.25f), pill).padding(horizontal = 9.dp, vertical = 3.5.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(secIcon, contentDescription = null, tint = secFg, modifier = Modifier.size(13.dp)); Spacer(Modifier.width(4.dp))
            Text(secText, style = OmniTheme.typography.microTabular, color = secFg)
        }
        if (level == SecurityBannerLevel.TRACKER_BLOCKED && !remoteImagesAllowed && blockedTrackers > 0) {
            Text("放行外链图", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clip(pill).background(colors.bgCard).border(1.dp, colors.borderSelected, pill).clickable(onClick = onAllowRemoteImages).padding(horizontal = 9.dp, vertical = 3.5.dp))
        }
    }
}

private data class BadgeQuad<A, B, C, D>(val a: A, val b: B, val c: C, val d: D)

@Composable
internal fun MailAiSummaryCard(
    bullets: List<String>,
    onOpenAiCompanion: () -> Unit
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(16.dp)
    Column(
        modifier = Modifier.fillMaxWidth().clip(shape).background(colors.bgAiSurface)
            .border(1.dp, colors.borderAi, shape).clickable(onClick = onOpenAiCompanion).padding(13.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(15.dp)); Spacer(Modifier.width(6.dp))
            Text("端侧 AI 摘要 · ${bullets.size} 项要点", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
            Spacer(Modifier.width(6.dp))
            Text("本地脱敏", style = OmniTheme.typography.microTabular, color = colors.brandAi, maxLines = 1, modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgAiSubtle).padding(horizontal = 7.dp, vertical = 1.5.dp))
        }
        bullets.forEachIndexed { idx, line ->
            Text("${idx + 1}. $line", style = OmniTheme.typography.captionSummary, color = colors.textBody, maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
    }
}

@Composable
internal fun MailQuickReplyChipsRow(
    quickReplies: List<String>,
    onPick: (String) -> Unit
) {
    if (quickReplies.isEmpty()) return
    val colors = OmniTheme.colors
    Row(
        modifier = Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()),
        horizontalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        quickReplies.take(3).forEachIndexed { index, reply ->
            val primary = index == 0
            val pill = RoundedCornerShape(999.dp)
            Row(
                modifier = Modifier.clip(pill).background(if (primary) colors.bgAiSurface else colors.bgSurface)
                    .border(1.dp, if (primary) colors.borderAi else colors.borderDefault, pill).omniClickableScale(0.95f) { onPick(reply) }.padding(horizontal = 12.dp, vertical = 7.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                if (primary) { Icon(Icons.Rounded.AutoAwesome, null, tint = colors.brandAi, modifier = Modifier.size(13.dp)); Spacer(Modifier.width(4.dp)) }
                Text(reply, style = OmniTheme.typography.microTabular, color = if (primary) colors.brandAi else colors.textBody)
            }
        }
    }
}

@Composable
internal fun MailOtpExtractCard(otp: MailOtpSignal, onCopy: (String) -> Unit) {
    val colors = OmniTheme.colors
    Row(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSelected)
            .border(1.dp, colors.borderSelected, RoundedCornerShape(14.dp)).padding(12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text("${otp.issuer} 动态安全验证码", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
            Text(otp.code, style = OmniTheme.typography.pageTitle, color = colors.brandAccent)
        }
        Row(
            modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.brandPrimary).clickable { onCopy(otp.code) }.padding(horizontal = 12.dp, vertical = 8.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.Rounded.ContentCopy, contentDescription = null, tint = colors.brandPrimaryInk, modifier = Modifier.size(14.dp))
            Spacer(Modifier.width(4.dp))
            Text("一键复制", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
        }
    }
}

@Composable
internal fun MailInviteRsvpCard(invite: CalendarInviteCard, onRespond: (RsvpStatus) -> Unit) {
    val colors = OmniTheme.colors
    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
            .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Rounded.CalendarMonth, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(17.dp))
            Spacer(Modifier.width(6.dp))
            Text("会议邀请 · ${invite.title}", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
        }
        Text("${invite.timeRangeLabel} · ${invite.locationLabel}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf(RsvpStatus.ACCEPTED to "接受", RsvpStatus.TENTATIVE to "待定", RsvpStatus.DECLINED to "谢绝").forEach { (st, label) ->
                val active = invite.rsvpStatus == st
                Box(
                    modifier = Modifier.weight(1f).clip(RoundedCornerShape(8.dp))
                        .background(if (active) colors.brandPrimary else colors.bgCard)
                        .border(1.dp, if (active) colors.brandPrimary else colors.borderDefault, RoundedCornerShape(8.dp))
                        .clickable { onRespond(st) }.padding(vertical = 6.dp),
                    contentAlignment = Alignment.Center
                ) { Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textBody) }
            }
        }
    }
}

@Composable
internal fun MailAttachmentsCard(attachments: List<MailAttachment>, onPreview: (MailAttachment) -> Unit) {
    val colors = OmniTheme.colors
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text("附件（${attachments.size} 个文件 · 已本地安全隔离）", style = OmniTheme.typography.microTabular, color = colors.textSecondary)
        attachments.chunked(2).forEach { pair ->
            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                pair.forEach { att ->
                    val (extLabel, extFg, extBg) = attachmentBadgeStyle(att.fileName, colors.isDark)
                    Row(
                        modifier = Modifier.weight(1f).clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
                            .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp))
                            .omniClickableScale(0.97f) { onPreview(att) }.padding(10.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Box(Modifier.clip(RoundedCornerShape(6.dp)).background(extBg).padding(horizontal = 6.dp, vertical = 3.dp)) {
                            Text(extLabel, fontSize = 10.sp, fontWeight = FontWeight.Bold, color = extFg)
                        }
                        Spacer(Modifier.width(8.dp))
                        Column(modifier = Modifier.weight(1f)) {
                            Text(att.fileName, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text("${att.sizeLabel} · ${if (att.isCachedLocally) "预览" else "下载"}", style = OmniTheme.typography.microTabular, color = colors.textMuted, maxLines = 1)
                        }
                    }
                }
                if (pair.size == 1 && attachments.size > 1) Spacer(Modifier.weight(1f))
            }
        }
    }
}

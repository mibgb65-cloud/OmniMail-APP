package app.omnimail.android.ui.detail

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.CalendarMonth
import app.omnimail.core.designsystem.icon.ContentCopy
import app.omnimail.core.designsystem.icon.Description
import app.omnimail.core.designsystem.icon.GppMaybe
import app.omnimail.core.designsystem.icon.Shield
import app.omnimail.core.designsystem.icon.VerifiedUser
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.CalendarInviteCard
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailOtpSignal
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SecurityBannerLevel
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 04.01 ~ 04.04：安全校验与追踪图拦截条、AI 要点与快捷回复芯片、验证码卡片、.ics 会议邀请 RSVP 与附件卡。
 */
@Composable
internal fun MailSecurityBanner(
    level: SecurityBannerLevel,
    blockedTrackers: Int,
    remoteImagesAllowed: Boolean = false,
    onAllowRemoteImages: (() -> Unit)? = null
) {
    val colors = OmniTheme.colors
    val (bg, fg, icon, label) = when (level) {
        SecurityBannerLevel.VERIFIED -> Quad(colors.statusSuccessBg, colors.statusSuccess, Icons.Rounded.VerifiedUser, "SPF / DKIM / DMARC 域名签名校验通过")
        SecurityBannerLevel.TRACKER_BLOCKED -> Quad(
            colors.bgSelected,
            colors.brandAccent,
            Icons.Rounded.Shield,
            if (remoteImagesAllowed) "SPF/DKIM 已通过 · 本封邮件已单次放行外链图片" else "SPF/DKIM 已通过 · 已静默拦截 $blockedTrackers 个远程追踪像素"
        )
        SecurityBannerLevel.PHISHING_RISK -> Quad(colors.statusDangerBg, colors.statusDanger, Icons.Rounded.GppMaybe, "高危仿冒域名预警：发件人签名不匹配，已禁用外链")
    }
    Row(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(bg).padding(horizontal = 12.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(icon, contentDescription = null, tint = fg, modifier = Modifier.size(16.dp))
        Spacer(Modifier.width(8.dp))
        Text(label, style = OmniTheme.typography.microTabular, color = fg, modifier = Modifier.weight(1f))
        if (level == SecurityBannerLevel.TRACKER_BLOCKED && !remoteImagesAllowed && blockedTrackers > 0 && onAllowRemoteImages != null) {
            Spacer(Modifier.width(6.dp))
            Text(
                text = "放行外链图",
                style = OmniTheme.typography.microTabular,
                color = colors.brandAccent,
                modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(colors.bgCard)
                    .border(1.dp, colors.borderSelected, RoundedCornerShape(999.dp))
                    .clickable(onClick = onAllowRemoteImages).padding(horizontal = 8.dp, vertical = 3.dp)
            )
        }
    }
}

private data class Quad<A, B, C, D>(val a: A, val b: B, val c: C, val d: D)

@Composable
internal fun MailAiSummaryCard(
    bullets: List<String>,
    quickReplies: List<String>,
    onQuickReplyPick: (String) -> Unit,
    onOpenAiCompanion: () -> Unit
) {
    val colors = OmniTheme.colors
    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgAiSurface)
            .border(1.dp, colors.borderAi, RoundedCornerShape(14.dp)).padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(6.dp))
            Text("端侧 AI 要点提炼", style = OmniTheme.typography.subjectEmphasis, color = colors.brandAi, modifier = Modifier.weight(1f))
            Text("AI 伴读 >", style = OmniTheme.typography.microTabular, color = colors.brandAi, modifier = Modifier.clickable(onClick = onOpenAiCompanion))
        }
        bullets.forEach { line -> Text("• $line", style = OmniTheme.typography.captionSummary, color = colors.textBody) }
        if (quickReplies.isNotEmpty()) {
            Spacer(Modifier.height(2.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                quickReplies.take(2).forEach { reply ->
                    Text(
                        text = reply, style = OmniTheme.typography.microTabular, color = colors.brandAi,
                        modifier = Modifier.weight(1f, fill = false).clip(RoundedCornerShape(999.dp)).background(colors.bgCard)
                            .border(1.dp, colors.borderAi, RoundedCornerShape(999.dp)).clickable { onQuickReplyPick(reply) }
                            .padding(horizontal = 10.dp, vertical = 5.dp)
                    )
                }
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
            Icon(Icons.Rounded.CalendarMonth, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(6.dp))
            Text("会议邀请 (.ics) · ${invite.title}", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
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
                ) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textBody)
                }
            }
        }
    }
}

@Composable
internal fun MailAttachmentsCard(attachments: List<MailAttachment>, onPreview: (MailAttachment) -> Unit) {
    val colors = OmniTheme.colors
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Text("邮件附件（${attachments.size}）", style = OmniTheme.typography.microTabular, color = colors.textMuted)
        attachments.forEach { att ->
            Row(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface)
                    .border(1.dp, colors.borderDefault, RoundedCornerShape(12.dp)).clickable { onPreview(att) }.padding(10.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Description, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(8.dp))
                Column(modifier = Modifier.weight(1f)) {
                    Text(att.fileName, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                    Text("${att.sizeLabel} · ${att.safePreviewSummary.ifBlank { "点击打开端侧只读安全预览" }}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
                Text(if (att.isCachedLocally) "安全预览" else "按需下载", style = OmniTheme.typography.microTabular, color = if (att.isCachedLocally) colors.statusSuccess else colors.brandAccent)
            }
        }
    }
}

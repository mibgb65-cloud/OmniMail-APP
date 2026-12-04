package app.omnimail.android.ui.calendar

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
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.CalendarMonth
import androidx.compose.material.icons.rounded.Place
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.CalendarSourceKind
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 13.01 ~ 13.04：日历与日程时间轴、会议 RSVP 回执、原信溯源与 AI 提取邮件入历。
 */
@Composable
fun CalendarAgendaScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onOpenSourceMail: (String) -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val events by bundle.calendarRules.observeAgendaEvents(spaceId).collectAsState(initial = emptyList())
    val inbox by bundle.mail.observeMessages(spaceId).collectAsState(initial = emptyList())

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "本地加密日历与日程",
            subtitle = "共 ${events.size} 项安排 · 支持 .ics 回执与 AI 入历",
            onBack = onBack,
            actions = {
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.bgAiSurface)
                        .border(1.dp, colors.borderAi, RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable {
                            val candidate = inbox.firstOrNull()
                            if (candidate != null) {
                                scope.launch {
                                    runCatching { bundle.calendarRules.extractScheduleFromMail(candidate) }
                                        .onSuccess { onNotify("已从最新收件智能提取日程") }
                                        .onFailure { onNotify(it.message ?: "提取日程未通过校验") }
                                }
                            }
                        }.padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(14.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("AI 提取入历", style = OmniTheme.typography.microTabular, color = colors.brandAi)
                }
            }
        )

        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            ElevatedSheetSurface {
                Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    events.forEach { evt ->
                        val badgeLabel = when (evt.sourceKind) {
                            CalendarSourceKind.ICS_INVITE -> ".ics 邮件邀请"
                            CalendarSourceKind.AI_EXTRACTED -> "AI 自动提取"
                            CalendarSourceKind.LOCAL_MANUAL -> "本地提醒"
                        }
                        Column(
                            modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
                                .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(12.dp),
                            verticalArrangement = Arrangement.spacedBy(6.dp)
                        ) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.CalendarMonth, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(18.dp))
                                Spacer(Modifier.width(6.dp))
                                Text("${evt.dateLabel} · ${evt.startTimeLabel}-${evt.endTimeLabel}", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                                Spacer(Modifier.weight(1f))
                                Text(badgeLabel, style = OmniTheme.typography.microTabular, color = colors.brandAi)
                            }
                            Text(evt.title, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.Place, contentDescription = null, tint = colors.textMuted, modifier = Modifier.size(14.dp))
                                Spacer(Modifier.width(4.dp))
                                Text("${evt.location} · 组织者 ${evt.organizer}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                            }
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                                listOf(RsvpStatus.ACCEPTED to "接受", RsvpStatus.TENTATIVE to "待定", RsvpStatus.DECLINED to "谢绝").forEach { (st, label) ->
                                    val active = evt.rsvpStatus == st
                                    Box(
                                        modifier = Modifier.clip(RoundedCornerShape(8.dp))
                                            .background(if (active) colors.brandPrimary else colors.bgCard)
                                            .border(1.dp, if (active) colors.brandPrimary else colors.borderDefault, RoundedCornerShape(8.dp))
                                            .clickable { scope.launch { bundle.calendarRules.respondToInvite(evt.id, st); onNotify("日程回执已更新：$label") } }
                                            .padding(horizontal = 12.dp, vertical = 5.dp)
                                    ) {
                                        Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.brandPrimaryInk else colors.textBody)
                                    }
                                }
                                Spacer(Modifier.weight(1f))
                                evt.sourceMessageId?.let { srcId ->
                                    Text("查看原邮件 >", style = OmniTheme.typography.microTabular, color = colors.brandAccent, modifier = Modifier.clickable { onOpenSourceMail(srcId) })
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

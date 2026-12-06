package app.omnimail.android.ui.automation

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
import app.omnimail.core.designsystem.icon.AutoMode
import app.omnimail.core.designsystem.icon.BeachAccess
import app.omnimail.core.designsystem.icon.SmartToy
import app.omnimail.core.designsystem.icon.Unsubscribe
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.OutOfOfficeConfig
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.OmniInlineInputRow
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 14.01 ~ 14.04：自动化规则引擎、休假自动回复（RFC3834）、订阅一键退订与智能体邮箱中心。
 */
@Composable
fun AutomationHubScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val rules by bundle.calendarRules.observeAutomationRules(spaceId).collectAsState(initial = emptyList())
    val ooo by bundle.calendarRules.observeOutOfOffice(spaceId).collectAsState(initial = OutOfOfficeConfig(spaceId))
    val subs by bundle.calendarRules.observeSubscriptions(spaceId).collectAsState(initial = emptyList())
    val agents by bundle.calendarRules.observeAgentMailStatuses(spaceId).collectAsState(initial = emptyList())
    var tabIndex by remember { mutableIntStateOf(0) }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar("自动化规则与智能体邮箱", "端侧执行 · 零服务端规则泄露", onBack)
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 6.dp)
                .clip(RoundedCornerShape(12.dp)).background(colors.bgSubtle).padding(3.dp),
            horizontalArrangement = Arrangement.spacedBy(3.dp)
        ) {
            listOf("规则引擎", "休假回复", "退订收纳", "智能体邮箱").forEachIndexed { idx, label ->
                val active = tabIndex == idx
                Box(
                    modifier = Modifier.weight(1f).clip(RoundedCornerShape(9.dp))
                        .background(if (active) colors.bgCard else colors.bgSubtle)
                        .clickable { tabIndex = idx }.padding(vertical = 7.dp),
                    contentAlignment = Alignment.Center
                ) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.textInk else colors.textSecondary)
                }
            }
        }

        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp)) {
            ElevatedSheetSurface {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    when (tabIndex) {
                        0 -> rules.forEachIndexed { idx, r ->
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.AutoMode, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(20.dp))
                                Spacer(Modifier.width(10.dp))
                                Column(Modifier.weight(1f)) {
                                    Text("P${r.priority} · ${r.name}", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                                    Text("条件：${r.conditionSummary}\n动作：${r.actionSummary}（近30天命中 ${r.matchedLast30Days} 次）", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                                }
                                Switch(checked = r.enabled, onCheckedChange = { en -> scope.launch { bundle.calendarRules.toggleAutomationRule(r.id, en); onNotify("规则状态已更新") } })
                            }
                            if (idx < rules.lastIndex) HorizontalDivider(color = colors.borderDefault)
                        }
                        1 -> OutOfOfficeSection(ooo) { updated ->
                            scope.launch { bundle.calendarRules.updateOutOfOffice(updated); onNotify("RFC3834 休假外出自动回复已保存") }
                        }
                        2 -> subs.forEach { s ->
                            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(colors.bgSurface).padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.Unsubscribe, contentDescription = null, tint = colors.statusWarning)
                                Spacer(Modifier.width(10.dp))
                                Column(Modifier.weight(1f)) {
                                    Text(s.senderName, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                                    Text("${s.senderEmail} · 月均 ${s.monthlyCount} 封", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                                }
                                Box(Modifier.clip(RoundedCornerShape(999.dp)).background(colors.statusDangerBg).clickable {
                                    scope.launch { bundle.calendarRules.unsubscribeSender(s.id); onNotify("已执行 List-Unsubscribe 一键退订") }
                                }.padding(horizontal = 10.dp, vertical = 6.dp)) {
                                    Text("一键退订", style = OmniTheme.typography.microTabular, color = colors.statusDanger)
                                }
                            }
                        }
                        else -> agents.forEach { ag ->
                            Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgAiSurface).border(1.dp, colors.borderAi, RoundedCornerShape(14.dp)).padding(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Icon(Icons.Rounded.SmartToy, contentDescription = null, tint = colors.brandAi)
                                    Spacer(Modifier.width(8.dp))
                                    Text(ag.providerName, style = OmniTheme.typography.sectionTitle, color = colors.textInk, modifier = Modifier.weight(1f))
                                    Text(if (ag.isConnected) "在线就绪" else "锁屏待唤醒", style = OmniTheme.typography.microTabular, color = if (ag.isConnected) colors.statusSuccess else colors.textMuted)
                                }
                                Text("${ag.address} · ${ag.modeLabel}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                                LinearProgressIndicator(progress = { (ag.dailyQuotaUsed.toFloat() / ag.dailyQuotaLimit.coerceAtLeast(1)).coerceIn(0f, 1f) }, modifier = Modifier.fillMaxWidth())
                                Text("今日配额：${ag.dailyQuotaUsed} / ${ag.dailyQuotaLimit}", style = OmniTheme.typography.microTabular, color = colors.brandAi)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun OutOfOfficeSection(config: OutOfOfficeConfig, onSave: (OutOfOfficeConfig) -> Unit) {
    val colors = OmniTheme.colors
    var enabled by remember(config) { mutableStateOf(config.enabled) }
    var subject by remember(config) { mutableStateOf(config.replySubject) }
    var body by remember(config) { mutableStateOf(config.replyBody) }
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(Icons.Rounded.BeachAccess, contentDescription = null, tint = colors.brandAccent)
        Spacer(Modifier.width(8.dp))
        Text("启用休假外出自动回复（RFC3834 防循环）", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, modifier = Modifier.weight(1f))
        Switch(checked = enabled, onCheckedChange = { enabled = it })
    }
    Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSubtle).border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp))) {
        OmniInlineInputRow("自动回复标题", subject, { subject = it }, placeholder = "例如：休假外出自动回复", showDivider = true)
        BasicTextField(
            value = body,
            onValueChange = { body = it },
            textStyle = TextStyle(color = colors.textInk, fontSize = 14.sp, lineHeight = 20.sp),
            cursorBrush = SolidColor(colors.brandAccent),
            modifier = Modifier.fillMaxWidth().padding(14.dp)
        )
    }
    Box(Modifier.fillMaxWidth().height(46.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
        .clickable { onSave(config.copy(enabled = enabled, replySubject = subject, replyBody = body)) }, contentAlignment = Alignment.Center) {
        Text("保存休假自动回复配置", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
    }
}

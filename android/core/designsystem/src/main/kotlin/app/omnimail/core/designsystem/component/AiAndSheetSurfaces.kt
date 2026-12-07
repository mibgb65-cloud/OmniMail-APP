package app.omnimail.core.designsystem.component

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.DoneAll
import app.omnimail.core.designsystem.icon.Forum
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * Level 1 · 22.dp 大圆角主内容悬浮白板，带 borderDefault 细描边。
 */
@Composable
fun ElevatedSheetSurface(
    modifier: Modifier = Modifier,
    horizontalMargin: Dp = OmniTheme.spacing.sheetHorizontalMargin,
    content: @Composable ColumnScope.() -> Unit
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(OmniTheme.radius.elevatedSheet)
    Column(
        modifier = modifier.fillMaxWidth().padding(horizontal = horizontalMargin).clip(shape).background(colors.bgCard).border(1.dp, colors.borderDefault, shape),
        content = content
    )
}

fun Modifier.omniSegmentedSheetItem(isFirst: Boolean, isLast: Boolean, bgColor: Color, borderColor: Color, cornerRadius: Dp): Modifier {
    val shape = when {
        isFirst && isLast -> RoundedCornerShape(cornerRadius)
        isFirst -> RoundedCornerShape(topStart = cornerRadius, topEnd = cornerRadius)
        isLast -> RoundedCornerShape(bottomStart = cornerRadius, bottomEnd = cornerRadius)
        else -> RoundedCornerShape(0.dp)
    }
    if (isFirst && isLast) return this.clip(shape).background(bgColor).border(1.dp, borderColor, shape)
    return this.clip(shape).background(bgColor).drawWithContent {
        drawContent()
        val s = 1.dp.toPx(); val h = s / 2f; val r = cornerRadius.toPx()
        when {
            isFirst -> drawRoundRect(borderColor, Offset(h, h), Size(size.width - s, size.height + r), CornerRadius(r, r), Stroke(s))
            isLast -> drawRoundRect(borderColor, Offset(h, -r), Size(size.width - s, size.height + r - h), CornerRadius(r, r), Stroke(s))
            else -> {
                drawLine(borderColor, Offset(h, 0f), Offset(h, size.height), s)
                drawLine(borderColor, Offset(size.width - h, 0f), Offset(size.width - h, size.height), s)
            }
        }
    }
}

/**
 * 画板 03.01：悬浮主白板顶部分段切换器（带阴影白色滑块 + 未读计数 + 轻量对话/已读动作）。
 */
@Composable
fun SegmentedFilterBar(
    selected: MailFilterSegment,
    onSelect: (MailFilterSegment) -> Unit,
    onOpenPeopleChat: () -> Unit,
    onMarkAllRead: () -> Unit,
    unreadCount: Int = 0,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val haptics = LocalHapticFeedback.current
    val items = listOf(
        MailFilterSegment.ALL to "全部",
        MailFilterSegment.UNREAD to if (unreadCount > 0) "未读 $unreadCount" else "未读",
        MailFilterSegment.ATTACHMENTS to "附件",
        MailFilterSegment.STARRED to "星标"
    )

    Row(
        modifier = modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState())
            .padding(horizontal = 12.dp, vertical = 9.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Row(
            modifier = Modifier
                .clip(RoundedCornerShape(11.dp))
                .background(colors.bgSubtle)
                .padding(3.dp),
            horizontalArrangement = Arrangement.spacedBy(2.dp)
        ) {
            items.forEach { (segment, label) ->
                val active = selected == segment
                val pillBg by animateColorAsState(
                    targetValue = if (active) colors.bgCard else Color.Transparent,
                    animationSpec = tween(190, easing = OmniMotion.EmphasizedEasing),
                    label = "segBg"
                )
                val pillText by animateColorAsState(
                    targetValue = if (active) colors.textInk else colors.textSecondary,
                    animationSpec = tween(190, easing = OmniMotion.EmphasizedEasing),
                    label = "segText"
                )
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(8.dp))
                        .background(pillBg)
                        .omniClickableScale(pressedScale = 0.94f) {
                            if (!active) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                            onSelect(segment)
                        }
                        .padding(horizontal = 10.dp, vertical = 5.dp),
                    contentAlignment = Alignment.Center
                ) {
                    Text(
                        text = label,
                        style = if (active) OmniTheme.typography.dockLabelActive.copy(fontSize = OmniTheme.typography.microTabular.fontSize) else OmniTheme.typography.microTabular,
                        color = pillText
                    )
                }
            }
        }
        Spacer(Modifier.width(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(colors.bgSelected)
                    .omniClickableScale(pressedScale = 0.94f, onClick = onOpenPeopleChat)
                    .padding(horizontal = 9.dp, vertical = 4.5.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Forum, contentDescription = "对话视图", tint = colors.brandAccent, modifier = Modifier.size(12.5.dp))
                Spacer(Modifier.width(4.dp))
                Text("对话", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            }
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(999.dp))
                    .background(colors.bgSurface)
                    .border(1.dp, colors.borderDefault, RoundedCornerShape(999.dp))
                    .omniClickableScale(pressedScale = 0.94f, onClick = onMarkAllRead)
                    .padding(horizontal = 8.dp, vertical = 4.5.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.DoneAll, contentDescription = "全部已读", tint = colors.textMuted, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(3.dp))
                Text("已读", style = OmniTheme.typography.microTabular, color = colors.textSecondary)
            }
        }
    }
}

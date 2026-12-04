package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.material.icons.rounded.DoneAll
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.designsystem.theme.OmniTheme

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
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = horizontalMargin)
            .clip(shape)
            .background(colors.bgCard)
            .border(1.dp, colors.borderDefault, shape),
        content = content
    )
}

/**
 * 全部 / 未读 / 星标 / 附件 分段切换器 + 快捷「对话视图」切换入口 +「全部已读」按钮。
 */
@Composable
fun SegmentedFilterBar(
    selected: MailFilterSegment,
    onSelect: (MailFilterSegment) -> Unit,
    onOpenPeopleChat: () -> Unit,
    onMarkAllRead: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val items = listOf(
        MailFilterSegment.ALL to "全部",
        MailFilterSegment.UNREAD to "未读",
        MailFilterSegment.STARRED to "星标",
        MailFilterSegment.ATTACHMENTS to "附件"
    )

    Row(
        modifier = modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState())
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Row(
            modifier = Modifier
                .clip(RoundedCornerShape(12.dp))
                .background(colors.bgSubtle)
                .padding(3.dp),
            horizontalArrangement = Arrangement.spacedBy(2.dp)
        ) {
            items.forEach { (segment, label) ->
                val active = selected == segment
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(OmniTheme.radius.sm))
                        .background(if (active) colors.bgCard else colors.bgSubtle)
                        .clickable { onSelect(segment) }
                        .padding(horizontal = 10.dp, vertical = 5.dp),
                    contentAlignment = Alignment.Center
                ) {
                    Text(label, style = OmniTheme.typography.microTabular, color = if (active) colors.textInk else colors.textSecondary)
                }
            }
        }
        Spacer(Modifier.width(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(OmniTheme.radius.sm))
                    .background(colors.bgSelected)
                    .border(1.dp, colors.borderSelected, RoundedCornerShape(OmniTheme.radius.sm))
                    .clickable(onClick = onOpenPeopleChat)
                    .padding(horizontal = 8.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Forum, contentDescription = "对话视图", tint = colors.brandAccent, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text("对话", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            }
            Row(
                modifier = Modifier
                    .clip(RoundedCornerShape(OmniTheme.radius.sm))
                    .background(colors.bgSurface)
                    .border(1.dp, colors.borderDefault, RoundedCornerShape(OmniTheme.radius.sm))
                    .clickable(onClick = onMarkAllRead)
                    .padding(horizontal = 8.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.DoneAll, contentDescription = "全部已读", tint = colors.textSecondary, modifier = Modifier.size(14.dp))
                Spacer(Modifier.width(3.dp))
                Text("已读", style = OmniTheme.typography.microTabular, color = colors.textSecondary)
            }
        }
    }
}

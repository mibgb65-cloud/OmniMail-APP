package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowLeft
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 00.02 / 04.01 / 08.03：二级页面统一顶栏，支持胶囊式 `< 收件箱 N`、iOS/跨端 `< 设置` 居中标题与传统左对齐标题。
 */
@Composable
fun SecondaryTopBar(
    title: String,
    subtitle: String? = null,
    onBack: () -> Unit,
    modifier: Modifier = Modifier,
    backLabel: String? = null,
    centerTitle: Boolean = false,
    pillBackStyle: Boolean = true,
    actions: @Composable RowScope.() -> Unit = {}
) {
    val colors = OmniTheme.colors
    val haptics = LocalHapticFeedback.current
    val triggerBack = {
        haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
        onBack()
    }

    if (centerTitle) {
        Box(
            modifier = modifier
                .fillMaxWidth()
                .defaultMinSize(minHeight = 48.dp)
                .padding(horizontal = 12.dp, vertical = 4.dp)
        ) {
            Box(
                modifier = Modifier
                    .align(Alignment.CenterStart)
                    .defaultMinSize(minWidth = 48.dp, minHeight = 44.dp)
                    .omniClickableScale(pressedScale = 0.92f, onClick = triggerBack),
                contentAlignment = Alignment.CenterStart
            ) {
                if (pillBackStyle && !backLabel.isNullOrBlank()) {
                    val pill = RoundedCornerShape(999.dp)
                    Row(
                        modifier = Modifier
                            .shadow(2.dp, pill, ambientColor = Color.Black.copy(alpha = 0.05f))
                            .clip(pill)
                            .background(colors.bgCard)
                            .border(1.dp, colors.borderDefault, pill)
                            .padding(start = 8.dp, end = 12.dp, top = 6.dp, bottom = 6.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowLeft, contentDescription = "返回", tint = colors.textInk, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(2.dp))
                        Text(backLabel, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, maxLines = 1)
                    }
                } else {
                    Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(horizontal = 2.dp, vertical = 6.dp)) {
                        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowLeft, contentDescription = "返回", tint = colors.brandAccent, modifier = Modifier.size(22.dp))
                        if (!backLabel.isNullOrBlank()) {
                            Text(backLabel, style = OmniTheme.typography.senderUnread, color = colors.brandAccent, maxLines = 1)
                        }
                    }
                }
            }
            if (title.isNotBlank()) {
                Text(
                    text = title,
                    style = OmniTheme.typography.sectionTitle,
                    color = colors.textInk,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.align(Alignment.Center).padding(horizontal = 88.dp)
                )
            }
            Row(
                modifier = Modifier.align(Alignment.CenterEnd),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                verticalAlignment = Alignment.CenterVertically,
                content = actions
            )
        }
        return
    }

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(start = 8.dp, end = 12.dp, top = 4.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (!backLabel.isNullOrBlank()) {
            val pill = RoundedCornerShape(999.dp)
            Box(
                modifier = Modifier
                    .defaultMinSize(minHeight = 48.dp)
                    .omniClickableScale(pressedScale = 0.92f, onClick = triggerBack),
                contentAlignment = Alignment.Center
            ) {
                Row(
                    modifier = Modifier
                        .shadow(2.dp, pill, ambientColor = Color.Black.copy(alpha = 0.05f))
                        .clip(pill)
                        .background(colors.bgCard)
                        .border(1.dp, colors.borderDefault, pill)
                        .padding(start = 8.dp, end = 13.dp, top = 7.dp, bottom = 7.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowLeft, contentDescription = "返回", tint = colors.textInk, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(2.dp))
                    Text(backLabel, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, maxLines = 1)
                }
            }
            Spacer(Modifier.width(8.dp))
        } else {
            Box(
                modifier = Modifier.size(48.dp).omniClickableScale(pressedScale = 0.90f, onClick = triggerBack),
                contentAlignment = Alignment.Center
            ) {
                Box(
                    modifier = Modifier.size(36.dp).clip(CircleShape).background(colors.bgCard).border(1.dp, colors.borderDefault, CircleShape),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowLeft, contentDescription = "返回", tint = colors.textInk, modifier = Modifier.size(20.dp))
                }
            }
            Spacer(Modifier.width(6.dp))
        }
        Column(modifier = Modifier.weight(1f)) {
            if (title.isNotBlank()) {
                Text(title, style = OmniTheme.typography.sectionTitle, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            if (!subtitle.isNullOrBlank()) {
                Text(subtitle, style = OmniTheme.typography.captionSummary, color = colors.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        Row(
            horizontalArrangement = Arrangement.spacedBy(6.dp),
            verticalAlignment = Alignment.CenterVertically,
            content = actions
        )
    }
}

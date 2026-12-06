package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 03.01：AI 今日速览横幅（bgAiSurface + borderAi 1dp 描边 + Sparkles 砖块 + 胶囊徽标 + 右侧「展开 >」）。
 */
@Composable
fun AiDigestBanner(
    title: String,
    summary: String,
    badgeLabel: String = "端侧脱敏",
    actionText: String = "展开",
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(16.dp)

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp)
            .clip(shape)
            .background(colors.bgAiSurface)
            .border(1.dp, colors.borderAi, shape)
            .omniClickableScale(pressedScale = 0.985f, onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(
            modifier = Modifier
                .size(34.dp)
                .clip(RoundedCornerShape(11.dp))
                .background(colors.bgAiSubtle),
            contentAlignment = Alignment.Center
        ) {
            Icon(Icons.Rounded.AutoAwesome, contentDescription = "Omni AI 摘要", tint = colors.brandAi, modifier = Modifier.size(17.dp))
        }
        Spacer(Modifier.width(10.dp))
        Column(modifier = Modifier.weight(1f)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = title,
                    style = OmniTheme.typography.subjectEmphasis,
                    color = colors.textInk,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
                Spacer(Modifier.width(6.dp))
                Text(
                    text = badgeLabel,
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandAi,
                    modifier = Modifier
                        .clip(RoundedCornerShape(999.dp))
                        .background(colors.bgAiSubtle)
                        .padding(horizontal = 7.dp, vertical = 1.5.dp)
                )
                Spacer(Modifier.weight(1f))
                Text(text = actionText, style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = "查看 AI 工作台", tint = colors.brandAccent, modifier = Modifier.size(15.dp))
            }
            Spacer(Modifier.height(2.dp))
            Text(
                text = summary,
                style = OmniTheme.typography.captionSummary,
                color = colors.textSecondary,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis
            )
        }
    }
}

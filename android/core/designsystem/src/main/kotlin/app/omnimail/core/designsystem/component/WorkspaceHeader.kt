package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import app.omnimail.core.designsystem.icon.VerifiedUser
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 一级页面工作区顶栏：Logo 砖块 + 标题 + 绿点实时同步状态副标题 + 右侧「本地加密」盾牌胶囊 + 空间头像按钮。
 */
@Composable
fun WorkspaceHeader(
    title: String,
    subtitle: String,
    unreadBadgeCount: Int = 0,
    workspaceAvatarText: String = "工",
    workspaceAccentHex: String = "#2563EB",
    hasSyncIssue: Boolean = false,
    compactMode: Boolean = false,
    onWorkspaceClick: () -> Unit,
    modifier: Modifier = Modifier,
    trailingExtra: (@Composable RowScope.() -> Unit)? = null
) {
    val colors = OmniTheme.colors
    val typography = OmniTheme.typography
    val accent = parseHexColor(workspaceAccentHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = if (compactMode) 12.dp else 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        if (!compactMode) {
            OmniLogoTile(size = 38.dp, modifier = Modifier.clickable(onClick = onWorkspaceClick))
            Spacer(Modifier.width(10.dp))
        }
        Column(
            modifier = Modifier
                .weight(1f)
                .clip(RoundedCornerShape(10.dp))
                .clickable(onClick = onWorkspaceClick)
                .padding(vertical = 2.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    text = title,
                    style = typography.pageTitle,
                    color = colors.textInk,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.weight(1f, fill = false)
                )
                Icon(
                    imageVector = Icons.Rounded.KeyboardArrowDown,
                    contentDescription = "切换工作空间",
                    tint = colors.textSecondary,
                    modifier = Modifier.size(18.dp)
                )
                if (unreadBadgeCount > 0) {
                    Spacer(Modifier.width(4.dp))
                    Box(
                        modifier = Modifier
                            .clip(RoundedCornerShape(OmniTheme.radius.pill))
                            .background(colors.bgSelected)
                            .border(1.dp, colors.borderSelected, RoundedCornerShape(999.dp))
                            .padding(horizontal = 7.dp, vertical = 2.dp)
                    ) {
                        Text(
                            text = "$unreadBadgeCount 未读",
                            style = typography.microTabular,
                            color = colors.brandAccent,
                            maxLines = 1,
                            softWrap = false
                        )
                    }
                }
            }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                Box(
                    modifier = Modifier
                        .size(7.dp)
                        .clip(CircleShape)
                        .background(if (hasSyncIssue) colors.statusWarning else colors.statusSuccess)
                )
                Text(
                    text = subtitle,
                    style = typography.captionSummary,
                    color = colors.textSecondary,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }
        }
        Spacer(Modifier.width(8.dp))
        if (trailingExtra != null) {
            trailingExtra()
            Spacer(Modifier.width(6.dp))
        } else if (!compactMode) {
            val pillShape = RoundedCornerShape(999.dp)
            Row(
                verticalAlignment = Alignment.CenterVertically,
                modifier = Modifier
                    .clip(pillShape)
                    .background(colors.bgCard)
                    .border(1.dp, colors.borderDefault, pillShape)
                    .padding(horizontal = 9.dp, vertical = 5.dp)
            ) {
                Icon(Icons.Rounded.VerifiedUser, contentDescription = "本地加密", tint = colors.statusSuccess, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text("本地加密", style = typography.microTabular, color = colors.textBody)
            }
            Spacer(Modifier.width(8.dp))
        }
        Box(
            modifier = Modifier
                .size(36.dp)
                .clip(CircleShape)
                .background(accent.copy(alpha = 0.16f))
                .border(1.5.dp, accent, CircleShape)
                .clickable(onClick = onWorkspaceClick),
            contentAlignment = Alignment.Center
        ) {
            Text(workspaceAvatarText.take(1), style = typography.senderUnread, color = accent)
        }
    }
}

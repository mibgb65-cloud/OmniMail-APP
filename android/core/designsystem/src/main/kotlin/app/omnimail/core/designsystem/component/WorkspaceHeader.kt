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
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.icon.VerifiedUser
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 画板 00.02 & 03.01：一级页面工作区顶栏（Logo 砖块 + 标题与圆底下拉箭头 + 绿点同步副标题 + 本地加密胶囊 + 深板岩圆形头像）。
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
    showSwitcherChevron: Boolean = true,
    showAvatar: Boolean = true,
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
            OmniLogoTile(size = 40.dp, modifier = Modifier.omniClickableScale(0.92f, onClick = onWorkspaceClick))
            Spacer(Modifier.width(11.dp))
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
                if (showSwitcherChevron) {
                    Spacer(Modifier.width(6.dp))
                    Box(
                        modifier = Modifier
                            .size(22.dp)
                            .clip(CircleShape)
                            .background(colors.bgSubtle),
                        contentAlignment = Alignment.Center
                    ) {
                        Icon(
                            imageVector = Icons.Rounded.KeyboardArrowDown,
                            contentDescription = "切换工作空间",
                            tint = colors.textSecondary,
                            modifier = Modifier.size(15.dp)
                        )
                    }
                }
                if (unreadBadgeCount > 0 && compactMode) {
                    Spacer(Modifier.width(6.dp))
                    Box(
                        modifier = Modifier
                            .clip(RoundedCornerShape(999.dp))
                            .background(colors.bgSelected)
                            .padding(horizontal = 7.dp, vertical = 1.5.dp)
                    ) {
                        Text("$unreadBadgeCount", style = typography.microTabular, color = colors.brandAccent)
                    }
                }
            }
            if (subtitle.isNotBlank()) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(5.dp),
                    modifier = Modifier.padding(top = 1.dp)
                ) {
                    Box(
                        modifier = Modifier
                            .size(6.5.dp)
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
        }
        Spacer(Modifier.width(8.dp))
        if (trailingExtra != null) {
            trailingExtra()
        } else if (!compactMode) {
            val pillShape = RoundedCornerShape(999.dp)
            Row(
                verticalAlignment = Alignment.CenterVertically,
                modifier = Modifier
                    .shadow(2.dp, pillShape, ambientColor = Color.Black.copy(alpha = 0.05f))
                    .clip(pillShape)
                    .background(colors.bgCard)
                    .border(1.dp, colors.borderDefault, pillShape)
                    .padding(horizontal = 10.dp, vertical = 6.dp)
            ) {
                Icon(Icons.Rounded.VerifiedUser, contentDescription = "本地加密", tint = colors.statusSuccess, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text("本地加密", style = typography.microTabular, color = colors.textInk)
            }
        }
        if (showAvatar) {
            Spacer(Modifier.width(8.dp))
            val avatarBg = if (colors.isDark) accent else Color(0xFF1E293B)
            Box(
                modifier = Modifier
                    .size(36.dp)
                    .shadow(3.dp, CircleShape, ambientColor = Color.Black.copy(alpha = 0.12f))
                    .clip(CircleShape)
                    .background(avatarBg)
                    .border(1.5.dp, if (colors.isDark) colors.borderStrong else Color.White, CircleShape)
                    .omniClickableScale(0.92f, onClick = onWorkspaceClick),
                contentAlignment = Alignment.Center
            ) {
                Text(workspaceAvatarText.take(1), style = typography.senderUnread, color = Color.White)
            }
        }
    }
}

package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.Folder
import app.omnimail.core.designsystem.icon.Inbox
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme

enum class OmniRootTab(
    val label: String,
    val selectedIcon: ImageVector,
    val unselectedIcon: ImageVector
) {
    INBOX("收件箱", Icons.Rounded.Inbox, Icons.Outlined.Inbox),
    FOLDERS("文件夹", Icons.Rounded.Folder, Icons.Outlined.Folder),
    OMNI_AI("Omni AI", Icons.Rounded.AutoAwesome, Icons.Outlined.AutoAwesome),
    SETTINGS("设置", Icons.Rounded.Settings, Icons.Outlined.Settings)
}

/**
 * Level 2 · 底部悬浮毛玻璃感胶囊导航坞 + 右侧高 54.dp 写邮件主胶囊按钮。
 */
@Composable
fun FloatingBottomDock(
    selectedTab: OmniRootTab,
    unreadInboxCount: Int,
    onSelectTab: (OmniRootTab) -> Unit,
    onComposeClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val haptics = LocalHapticFeedback.current
    val pillShape = RoundedCornerShape(OmniTheme.radius.pill)
    Box(
        modifier = modifier
            .fillMaxWidth()
            .background(
                Brush.verticalGradient(
                    listOf(Color.Transparent, colors.bgCanvas.copy(alpha = 0.88f), colors.bgCanvas)
                )
            )
            .navigationBarsPadding()
            .padding(horizontal = 12.dp, vertical = 8.dp)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Row(
                modifier = Modifier
                    .weight(1f)
                    .height(OmniTheme.touch.composePillHeight)
                    .shadow(8.dp, pillShape, ambientColor = Color.Black.copy(alpha = 0.08f))
                    .clip(pillShape)
                    .background(colors.bgCard.copy(alpha = 0.96f))
                    .border(1.dp, colors.borderDefault, pillShape)
                    .padding(horizontal = 5.dp, vertical = 4.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                OmniRootTab.entries.forEach { tab ->
                    val active = tab == selectedTab
                    Box(
                        modifier = Modifier
                            .weight(1f)
                            .fillMaxHeight()
                            .clip(pillShape)
                            .background(if (active) colors.bgSubtle else Color.Transparent)
                            .clickable {
                                if (!active) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                onSelectTab(tab)
                            },
                        contentAlignment = Alignment.Center
                    ) {
                        Column(horizontalAlignment = Alignment.CenterHorizontally) {
                            Box {
                                Icon(
                                    imageVector = if (active) tab.selectedIcon else tab.unselectedIcon,
                                    contentDescription = tab.label,
                                    tint = if (active) colors.textInk else colors.textSecondary,
                                    modifier = Modifier.size(19.dp)
                                )
                                if (tab == OmniRootTab.INBOX && unreadInboxCount > 0) {
                                    Box(Modifier.align(Alignment.TopEnd).size(6.dp).clip(CircleShape).background(colors.brandAccent))
                                }
                            }
                            Spacer(Modifier.height(2.dp))
                            Text(
                                text = tab.label,
                                style = if (active) OmniTheme.typography.dockLabelActive else OmniTheme.typography.dockLabelInactive,
                                color = if (active) colors.textInk else colors.textSecondary
                            )
                        }
                    }
                }
            }
            Row(
                modifier = Modifier
                    .height(OmniTheme.touch.composePillHeight)
                    .shadow(10.dp, pillShape, ambientColor = Color.Black.copy(alpha = 0.16f))
                    .clip(pillShape)
                    .background(colors.brandPrimary)
                    .clickable {
                        haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                        onComposeClick()
                    }
                    .padding(horizontal = 16.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.Edit, contentDescription = "写邮件", tint = colors.brandPrimaryInk, modifier = Modifier.size(17.dp))
                Spacer(Modifier.width(6.dp))
                Text("写邮件", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
        }
    }
}

/**
 * 折叠屏 / 平板（>= 600.dp）双栏自适应侧边导航轨。
 */
@Composable
fun DualPaneNavigationRail(
    selectedTab: OmniRootTab,
    unreadInboxCount: Int,
    onSelectTab: (OmniRootTab) -> Unit,
    onComposeClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    Column(
        modifier = modifier.width(78.dp).fillMaxHeight().background(colors.bgCard).padding(vertical = 14.dp, horizontal = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        OmniLogoTile(size = 38.dp)
        Box(
            modifier = Modifier.size(46.dp).clip(RoundedCornerShape(14.dp)).background(colors.brandPrimary).clickable(onClick = onComposeClick),
            contentAlignment = Alignment.Center
        ) {
            Icon(Icons.Rounded.Edit, contentDescription = "写邮件", tint = colors.brandPrimaryInk, modifier = Modifier.size(19.dp))
        }
        Spacer(Modifier.height(4.dp))
        OmniRootTab.entries.forEach { tab ->
            val active = tab == selectedTab
            Column(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp))
                    .background(if (active) colors.bgSelected else Color.Transparent)
                    .clickable { onSelectTab(tab) }.padding(vertical = 8.dp),
                horizontalAlignment = Alignment.CenterHorizontally
            ) {
                Icon(if (active) tab.selectedIcon else tab.unselectedIcon, tab.label, tint = if (active) colors.brandAccent else colors.textSecondary, modifier = Modifier.size(20.dp))
                Text(if (tab == OmniRootTab.INBOX && unreadInboxCount > 0) "${tab.label}·$unreadInboxCount" else tab.label, style = OmniTheme.typography.dockLabelActive, color = if (active) colors.brandAccent else colors.textSecondary)
            }
        }
    }
}

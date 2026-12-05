package app.omnimail.core.designsystem.component

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 折叠屏 / 平板（>= 600.dp）双栏自适应侧边导航轨（带柔和背景过渡与按压弹性反馈）。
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
    val haptics = LocalHapticFeedback.current
    Column(
        modifier = modifier
            .width(80.dp)
            .fillMaxHeight()
            .background(colors.bgCard)
            .navigationBarsPadding()
            .padding(vertical = 14.dp, horizontal = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        OmniLogoTile(size = 38.dp)
        Box(
            modifier = Modifier
                .size(48.dp)
                .clip(RoundedCornerShape(14.dp))
                .background(colors.brandPrimary)
                .omniClickableScale(pressedScale = 0.93f) {
                    haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                    onComposeClick()
                },
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = Icons.Rounded.Edit,
                contentDescription = "写邮件",
                tint = colors.brandPrimaryInk,
                modifier = Modifier.size(19.dp)
            )
        }
        Spacer(Modifier.height(4.dp))
        OmniRootTab.entries.forEach { tab ->
            val active = tab == selectedTab
            val itemBg by animateColorAsState(
                targetValue = if (active) colors.bgSelected else Color.Transparent,
                animationSpec = tween(200, easing = OmniMotion.EmphasizedEasing),
                label = "railItemBg"
            )
            val contentTint by animateColorAsState(
                targetValue = if (active) colors.brandAccent else colors.textSecondary,
                animationSpec = tween(200, easing = OmniMotion.EmphasizedEasing),
                label = "railItemTint"
            )
            val iconScale by animateFloatAsState(
                targetValue = if (active) 1.07f else 1f,
                animationSpec = OmniMotion.InteractiveSpring,
                label = "railIconScale"
            )
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .defaultMinSize(minHeight = 48.dp)
                    .clip(RoundedCornerShape(12.dp))
                    .background(itemBg)
                    .omniClickableScale(pressedScale = 0.94f) {
                        if (!active) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                        onSelectTab(tab)
                    }
                    .padding(vertical = 8.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.Center
            ) {
                Icon(
                    imageVector = if (active) tab.selectedIcon else tab.unselectedIcon,
                    contentDescription = tab.label,
                    tint = contentTint,
                    modifier = Modifier
                        .size(20.dp)
                        .graphicsLayer { scaleX = iconScale; scaleY = iconScale }
                )
                Text(
                    text = if (tab == OmniRootTab.INBOX && unreadInboxCount > 0) "${tab.label}·$unreadInboxCount" else tab.label,
                    style = OmniTheme.typography.dockLabelActive,
                    color = contentTint
                )
            }
        }
    }
}

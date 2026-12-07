package app.omnimail.core.designsystem.component

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Settings
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.Folder
import app.omnimail.core.designsystem.icon.Inbox
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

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
 * Level 2 · 底部悬浮毛玻璃感胶囊导航坞（带弹簧滑动激活胶囊指示器）+ 右侧高 54.dp 写邮件主胶囊按钮。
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
    val tabs = OmniRootTab.entries

    val trackColor = if (colors.isDark) colors.bgCard.copy(alpha = 0.94f) else colors.bgCard.copy(alpha = 0.93f)
    val activePillBg = if (colors.isDark) colors.bgSubtle else colors.bgSubtle.copy(alpha = 0.92f)
    val activeBorder = if (colors.isDark) colors.borderStrong else colors.borderDefault.copy(alpha = 0.65f)

    Box(
        modifier = modifier
            .fillMaxWidth()
            .background(Brush.verticalGradient(listOf(Color.Transparent, colors.bgCanvas.copy(alpha = 0.88f), colors.bgCanvas)))
            .navigationBarsPadding()
            .padding(start = 12.dp, end = 12.dp, top = 12.dp, bottom = 8.dp)
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            BoxWithConstraints(
                modifier = Modifier.weight(1f).height(OmniTheme.touch.composePillHeight)
                    .shadow(12.dp, pillShape, ambientColor = Color.Black.copy(alpha = 0.14f))
                    .clip(pillShape).background(trackColor)
                    .border(1.dp, if (colors.isDark) colors.borderDefault else Color.White, pillShape)
                    .padding(horizontal = 4.dp, vertical = 4.dp)
            ) {
                val slotWidth = maxWidth / tabs.size
                val indicatorOffset by animateDpAsState(
                    targetValue = slotWidth * selectedTab.ordinal,
                    animationSpec = spring(dampingRatio = 0.78f, stiffness = Spring.StiffnessMediumLow),
                    label = "dockPillOffset"
                )
                Box(
                    modifier = Modifier.offset(x = indicatorOffset).width(slotWidth).fillMaxHeight()
                        .clip(pillShape).background(activePillBg)
                        .border(1.dp, activeBorder, pillShape)
                )
                Row(
                    modifier = Modifier.fillMaxSize(),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    tabs.forEach { tab ->
                        val active = tab == selectedTab
                        val targetTint = when {
                            active && tab == OmniRootTab.OMNI_AI -> colors.brandAccent
                            active -> colors.textInk
                            else -> colors.textSecondary
                        }
                        val tint by animateColorAsState(
                            targetValue = targetTint,
                            animationSpec = tween(190, easing = OmniMotion.EmphasizedEasing),
                            label = "dockTabTint"
                        )
                        val iconScale by animateFloatAsState(
                            targetValue = if (active) 1.08f else 1.0f,
                            animationSpec = OmniMotion.InteractiveSpring,
                            label = "dockIconScale"
                        )
                        Box(
                            modifier = Modifier
                                .weight(1f)
                                .fillMaxHeight()
                                .clip(pillShape)
                                .clickable(
                                    interactionSource = remember { MutableInteractionSource() },
                                    indication = null
                                ) {
                                    if (!active) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                    onSelectTab(tab)
                                },
                            contentAlignment = Alignment.Center
                        ) {
                            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                                Box(Modifier.graphicsLayer { scaleX = iconScale; scaleY = iconScale }) {
                                    Icon(
                                        imageVector = if (active) tab.selectedIcon else tab.unselectedIcon,
                                        contentDescription = tab.label,
                                        tint = tint,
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
                                    color = tint
                                )
                            }
                        }
                    }
                }
            }
            Row(
                modifier = Modifier.height(OmniTheme.touch.composePillHeight)
                    .shadow(10.dp, pillShape, ambientColor = Color.Black.copy(alpha = 0.16f))
                    .clip(pillShape).background(colors.brandPrimary)
                    .omniClickableScale(pressedScale = 0.94f) {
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

@Composable
fun DockClearanceSpacer(showDockClearance: Boolean = true) {
    val bottomHeight = if (showDockClearance) OmniTheme.spacing.dockBottomClearance else 16.dp
    Spacer(Modifier.navigationBarsPadding().height(bottomHeight))
}

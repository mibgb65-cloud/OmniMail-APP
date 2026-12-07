package app.omnimail.core.designsystem.theme

import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

/**
 * OmniMail 间距、圆角与触控尺寸令牌（补足 44 项 W3C DTCG 令牌中的 18 项几何与空间令牌）。
 */
@Immutable
data class OmniSpacingTokens(
    val xs: Dp = 4.dp,
    val sm: Dp = 8.dp,
    val md: Dp = 12.dp,
    val lg: Dp = 16.dp,
    val xl: Dp = 20.dp,
    val xxl: Dp = 24.dp,
    val sheetHorizontalMargin: Dp = 8.dp,
    val dockBottomClearance: Dp = 104.dp
)

@Immutable
data class OmniRadiusTokens(
    val sm: Dp = 10.dp,
    val md: Dp = 14.dp,
    val lg: Dp = 18.dp,
    val elevatedSheet: Dp = 22.dp,
    val sheet: Dp = 24.dp,
    val pill: Dp = 999.dp
)

@Immutable
data class OmniTouchTokens(
    val minTouchTarget: Dp = 48.dp,
    val settingsRowHeight: Dp = 52.dp,
    val composePillHeight: Dp = 54.dp,
    val searchBarHeight: Dp = 48.dp,
    val avatarSize: Dp = 38.dp,
    val dualPaneBreakpoint: Dp = 600.dp,
    val dualPaneMasterWidth: Dp = 356.dp
)

val DefaultOmniSpacing = OmniSpacingTokens()
val DefaultOmniRadius = OmniRadiusTokens()
val DefaultOmniTouch = OmniTouchTokens()

val LocalOmniSpacing = staticCompositionLocalOf { DefaultOmniSpacing }
val LocalOmniRadius = staticCompositionLocalOf { DefaultOmniRadius }
val LocalOmniTouch = staticCompositionLocalOf { DefaultOmniTouch }

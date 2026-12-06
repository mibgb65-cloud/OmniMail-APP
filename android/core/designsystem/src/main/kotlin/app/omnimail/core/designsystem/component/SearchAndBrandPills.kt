package app.omnimail.core.designsystem.component

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 多邮箱品牌胶囊横向滚动筛选条（全部 / Gmail / Outlook / QQ 等，支持等宽未读数字）。
 */
@Composable
fun AccountBrandPillsRow(
    accounts: List<MailAccount>,
    selectedAccountId: String?,
    onSelectAccount: (String?) -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val totalUnread = accounts.sumOf { it.unreadCount }

    Row(
        modifier = modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState())
            .padding(horizontal = 16.dp, vertical = 8.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        BrandPillChip(
            label = "全部邮箱",
            unreadCount = totalUnread,
            dotColor = colors.brandAccent,
            selected = selectedAccountId == null,
            degraded = false,
            onClick = { onSelectAccount(null) }
        )
        accounts.forEach { account ->
            val degraded = account.syncState == SyncHealthState.DEGRADED ||
                account.syncState == SyncHealthState.AUTH_EXPIRED
            BrandPillChip(
                label = account.displayName,
                unreadCount = account.unreadCount,
                dotColor = parseHexColor(account.brandColorHex, colors.brandAccent, ensureReadableOnDark = colors.isDark),
                selected = selectedAccountId == account.id,
                degraded = degraded,
                onClick = { onSelectAccount(account.id) }
            )
        }
    }
}

@Composable
private fun BrandPillChip(
    label: String,
    unreadCount: Int,
    dotColor: Color,
    selected: Boolean,
    degraded: Boolean,
    onClick: () -> Unit
) {
    val colors = OmniTheme.colors
    val haptics = LocalHapticFeedback.current
    val shape = RoundedCornerShape(OmniTheme.radius.pill)
    val bg by animateColorAsState(
        targetValue = if (selected) colors.brandPrimary else colors.bgCard,
        animationSpec = tween(190, easing = OmniMotion.EmphasizedEasing),
        label = "brandPillBg"
    )
    val fg by animateColorAsState(
        targetValue = if (selected) colors.brandPrimaryInk else colors.textInk,
        animationSpec = tween(190, easing = OmniMotion.EmphasizedEasing),
        label = "brandPillFg"
    )
    val border by animateColorAsState(
        targetValue = when {
            selected -> colors.brandPrimary
            degraded -> colors.statusWarning
            else -> colors.borderDefault
        },
        animationSpec = tween(190, easing = OmniMotion.EmphasizedEasing),
        label = "brandPillBorder"
    )

    Row(
        modifier = Modifier
            .clip(shape)
            .background(bg)
            .border(1.dp, border, shape)
            .omniClickableScale(pressedScale = 0.94f) {
                if (!selected) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                onClick()
            }
            .padding(horizontal = 12.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Box(
            modifier = Modifier
                .size(8.dp)
                .clip(CircleShape)
                .background(if (degraded) colors.statusWarning else dotColor)
        )
        Text(text = label, style = OmniTheme.typography.microTabular, color = fg)
        if (unreadCount > 0 || degraded) {
            Text(
                text = if (degraded && unreadCount == 0) "待修复" else unreadCount.toString(),
                style = OmniTheme.typography.microTabular,
                color = when {
                    selected -> colors.brandPrimaryInk.copy(alpha = 0.85f)
                    degraded && unreadCount == 0 -> colors.statusWarning
                    else -> colors.textSecondary
                }
            )
        }
    }
}

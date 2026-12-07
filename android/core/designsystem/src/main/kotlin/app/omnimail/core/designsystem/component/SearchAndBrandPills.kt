package app.omnimail.core.designsystem.component

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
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
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.designsystem.theme.OmniMotion
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 00.02 & 03.01：多邮箱多色品牌矢量胶囊横向滚动筛选条（全部 N / Gmail / Outlook / QQ / 网易等）。
 */
@Composable
fun AccountBrandPillsRow(
    accounts: List<MailAccount>,
    selectedAccountId: String?,
    onSelectAccount: (String?) -> Unit,
    totalCountOverride: Int? = null,
    modifier: Modifier = Modifier
) {
    val totalCount = totalCountOverride ?: accounts.sumOf { it.unreadCount }

    Row(
        modifier = modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState())
            .padding(horizontal = 16.dp, vertical = 7.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        BrandPillChip(
            label = "全部",
            count = totalCount,
            provider = null,
            selected = selectedAccountId == null,
            degraded = false,
            onClick = { onSelectAccount(null) }
        )
        accounts.forEach { account ->
            val degraded = account.syncState == SyncHealthState.DEGRADED ||
                account.syncState == SyncHealthState.AUTH_EXPIRED
            BrandPillChip(
                label = providerShortBrandName(account.provider, account.displayName),
                count = account.unreadCount,
                provider = account.provider,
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
    count: Int,
    provider: MailProviderType?,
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
            .defaultMinSize(minHeight = 34.dp)
            .shadow(if (selected) 3.dp else 1.dp, shape, ambientColor = Color.Black.copy(alpha = 0.06f))
            .clip(shape)
            .background(bg)
            .border(1.dp, border, shape)
            .omniClickableScale(pressedScale = 0.94f) {
                if (!selected) haptics.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                onClick()
            }
            .padding(horizontal = 13.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        if (degraded) {
            Box(Modifier.size(7.dp).clip(CircleShape).background(colors.statusWarning))
        } else if (provider != null) {
            ProviderBrandGlyph(provider = provider, size = 13.5.dp)
        }
        Text(text = label, style = OmniTheme.typography.subjectEmphasis, color = fg)
        if (count > 0 || degraded || provider == null) {
            Text(
                text = if (degraded && count == 0) "待修复" else count.toString(),
                style = OmniTheme.typography.microTabular,
                color = when {
                    selected -> colors.brandPrimaryInk.copy(alpha = 0.82f)
                    degraded && count == 0 -> colors.statusWarning
                    else -> colors.textMuted
                }
            )
        }
    }
}

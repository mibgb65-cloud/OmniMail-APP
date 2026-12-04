package app.omnimail.core.designsystem.component

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.designsystem.theme.OmniProviderColors
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * OmniMail 标志性彩色五瓣信封棱镜品牌图标砖块（对齐设计稿顶栏与欢迎页圆角卡片）。
 */
@Composable
fun OmniLogoTile(
    modifier: Modifier = Modifier,
    size: Dp = 38.dp
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape((size.value * 0.28f).dp)
    Box(
        modifier = modifier
            .size(size)
            .clip(shape)
            .background(colors.bgCard)
            .border(1.dp, colors.borderDefault, shape),
        contentAlignment = Alignment.Center
    ) {
        Canvas(modifier = Modifier.size(size * 0.62f)) {
            val w = this.size.width
            val h = this.size.height
            val cx = w * 0.52f
            val cy = h * 0.54f

            drawPath(
                path = Path().apply {
                    moveTo(0f, h * 0.16f)
                    lineTo(w * 0.96f, h * 0.08f)
                    lineTo(cx, cy)
                    close()
                },
                color = Color(0xFF2563EB)
            )
            drawPath(
                path = Path().apply {
                    moveTo(0f, h * 0.16f)
                    lineTo(cx, cy)
                    lineTo(w * 0.12f, h * 0.88f)
                    close()
                },
                color = Color(0xFF10B981)
            )
            drawPath(
                path = Path().apply {
                    moveTo(w * 0.96f, h * 0.08f)
                    lineTo(w, h * 0.84f)
                    lineTo(cx, cy)
                    close()
                },
                color = Color(0xFF6366F1)
            )
            drawPath(
                path = Path().apply {
                    moveTo(w * 0.12f, h * 0.88f)
                    lineTo(cx, cy)
                    lineTo(w * 0.56f, h * 0.96f)
                    close()
                },
                color = Color(0xFFF59E0B)
            )
            drawPath(
                path = Path().apply {
                    moveTo(cx, cy)
                    lineTo(w, h * 0.84f)
                    lineTo(w * 0.56f, h * 0.96f)
                    close()
                },
                color = Color(0xFFEC4899)
            )
            drawCircle(
                color = Color.White.copy(alpha = 0.9f),
                radius = w * 0.07f,
                center = Offset(cx, cy)
            )
        }
    }
}

/**
 * 10+ 邮箱服务商彩色品牌徽标（圆角色块 + 识别缩写）。
 */
@Composable
fun ProviderBrandBadge(
    provider: MailProviderType,
    modifier: Modifier = Modifier,
    size: Dp = 24.dp
) {
    val (bg, shortCode) = providerBadgeMeta(provider)
    val shape = RoundedCornerShape((size.value * 0.34f).dp)
    Box(
        modifier = modifier
            .size(size)
            .clip(shape)
            .background(bg),
        contentAlignment = Alignment.Center
    ) {
        Text(
            text = shortCode,
            color = Color.White,
            fontSize = (size.value * 0.42f).sp,
            fontWeight = FontWeight.Bold
        )
    }
}

fun providerBadgeMeta(provider: MailProviderType): Pair<Color, String> = when (provider) {
    MailProviderType.GMAIL -> OmniProviderColors.Gmail to "G"
    MailProviderType.OUTLOOK -> OmniProviderColors.Outlook to "O"
    MailProviderType.QQ -> OmniProviderColors.Qq to "Q"
    MailProviderType.NETEASE_163 -> OmniProviderColors.Netease163 to "網"
    MailProviderType.ICLOUD -> OmniProviderColors.ICloud to "iC"
    MailProviderType.FASTMAIL_JMAP -> OmniProviderColors.Fastmail to "FM"
    MailProviderType.YAHOO -> OmniProviderColors.Yahoo to "Y!"
    MailProviderType.YANDEX -> OmniProviderColors.Yandex to "Ya"
    MailProviderType.NAVER -> OmniProviderColors.Naver to "N"
    MailProviderType.LINUX_DO -> Color(0xFF0F766E) to "LD"
    MailProviderType.CUSTOM_IMAP -> OmniProviderColors.CustomImap to "IM"
    MailProviderType.WORKBUDDY_AGENT -> Color(0xFF4F46E5) to "WB"
    MailProviderType.MUSE_MAIL -> Color(0xFF9333EA) to "MU"
}

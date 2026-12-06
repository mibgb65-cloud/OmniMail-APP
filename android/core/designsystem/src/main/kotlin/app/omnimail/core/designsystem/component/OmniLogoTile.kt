package app.omnimail.core.designsystem.component

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.designsystem.theme.OmniProviderColors
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * OmniMail 官方品牌图标砖块（100% 复刻桌面端 `logo.svg` / `logo-dark.svg` 四色渐变折纸飞机矢量几何）。
 */
@Composable
fun OmniLogoTile(
    modifier: Modifier = Modifier,
    size: Dp = 38.dp
) {
    val isDark = OmniTheme.colors.isDark
    val shape = RoundedCornerShape((size.value * 0.22f).dp)
    val tileBrush = Brush.linearGradient(
        colors = if (isDark) listOf(Color(0xFF1B2436), Color(0xFF0F1522))
        else listOf(Color(0xFFFFFFFF), Color(0xFFF6F8FC))
    )
    val tileBorder = if (isDark) Color(0xFF2D3B55) else Color(0xFFE2E8F0)

    Box(
        modifier = modifier
            .size(size)
            .clip(shape)
            .background(tileBrush)
            .border(1.dp, tileBorder, shape),
        contentAlignment = Alignment.Center
    ) {
        Canvas(modifier = Modifier.fillMaxSize()) {
            scale(scaleX = this.size.width / 128f, scaleY = this.size.height / 128f, pivot = Offset.Zero) {
                val redWing = Path().apply {
                    moveTo(24f, 54.5f)
                    cubicTo(19.8f, 52.8f, 19.9f, 46.8f, 24.2f, 45.2f)
                    lineTo(97.6f, 19.6f)
                    cubicTo(102.6f, 17.8f, 107.4f, 22.6f, 105.6f, 27.6f)
                    lineTo(94.5f, 58.2f)
                    lineTo(56.5f, 67.5f)
                    close()
                }
                drawPath(
                    path = redWing,
                    brush = Brush.linearGradient(
                        colors = if (isDark) listOf(Color(0xFFFF6B5E), Color(0xFFEA4335))
                        else listOf(Color(0xFFEA4335), Color(0xFFC5221F)),
                        start = Offset(20f, 19f),
                        end = Offset(106f, 67.5f)
                    )
                )

                val greenWing = Path().apply {
                    moveTo(105.6f, 27.6f)
                    lineTo(80.2f, 100.8f)
                    cubicTo(78.5f, 105.7f, 71.7f, 106.2f, 69.3f, 101.6f)
                    lineTo(56.5f, 76.8f)
                    lineTo(94.5f, 58.2f)
                    close()
                }
                drawPath(
                    path = greenWing,
                    brush = Brush.linearGradient(
                        colors = if (isDark) listOf(Color(0xFF4ADE80), Color(0xFF22C55E))
                        else listOf(Color(0xFF34A853), Color(0xFF137333)),
                        start = Offset(56.5f, 27.6f),
                        end = Offset(105.6f, 105f)
                    )
                )

                val yellowFold = Path().apply {
                    moveTo(103.5f, 23.2f)
                    lineTo(56.5f, 67.5f)
                    lineTo(56.5f, 76.8f)
                    lineTo(76.8f, 66.8f)
                    lineTo(94.5f, 58.2f)
                    close()
                }
                drawPath(
                    path = yellowFold,
                    brush = Brush.linearGradient(
                        colors = if (isDark) listOf(Color(0xFFFDE68A), Color(0xFFFBBF24))
                        else listOf(Color(0xFFFDD663), Color(0xFFF9AB00)),
                        start = Offset(56.5f, 23.2f),
                        end = Offset(103.5f, 76.8f)
                    )
                )

                drawPath(
                    path = Path().apply {
                        moveTo(103.5f, 23.2f)
                        lineTo(72.5f, 52.4f)
                        lineTo(94.5f, 58.2f)
                        close()
                    },
                    color = if (isDark) Color(0xFFF59E0B).copy(alpha = 0.35f)
                    else Color(0xFFE37400).copy(alpha = 0.38f)
                )

                val blueTail = Path().apply {
                    moveTo(24f, 54.5f)
                    lineTo(56.5f, 67.5f)
                    lineTo(56.5f, 96.4f)
                    cubicTo(56.5f, 100.9f, 51f, 103f, 47.9f, 99.7f)
                    lineTo(36.2f, 87.2f)
                    cubicTo(33.4f, 84.2f, 33.9f, 79.4f, 37.3f, 77.1f)
                    lineTo(46.5f, 70.8f)
                    close()
                }
                drawPath(
                    path = blueTail,
                    brush = Brush.linearGradient(
                        colors = if (isDark) listOf(Color(0xFF3B82F6), Color(0xFF60A5FA))
                        else listOf(Color(0xFF1967D2), Color(0xFF4285F4)),
                        start = Offset(24f, 101f),
                        end = Offset(56.5f, 54.5f)
                    )
                )

                drawPath(
                    path = Path().apply {
                        moveTo(56.5f, 67.5f)
                        lineTo(70.2f, 70.1f)
                        lineTo(56.5f, 92.2f)
                        close()
                    },
                    color = if (isDark) Color(0xFF2563EB) else Color(0xFF174EA6)
                )

                drawLine(
                    color = Color.White.copy(alpha = if (isDark) 0.65f else 0.55f),
                    start = Offset(56.5f, 67.5f),
                    end = Offset(101.5f, 24.8f),
                    strokeWidth = 2f,
                    cap = StrokeCap.Round
                )
            }
        }
    }
}

/**
 * 10+ 邮箱服务商彩色品牌徽标（圆角色块 + 识别缩写）。
 */
@Composable
fun ProviderBrandBadge(provider: MailProviderType, modifier: Modifier = Modifier, size: Dp = 24.dp) {
    val (bg, shortCode) = providerBadgeMeta(provider)
    val shape = RoundedCornerShape((size.value * 0.34f).dp)
    Box(modifier.size(size).clip(shape).background(bg), contentAlignment = Alignment.Center) {
        Text(text = shortCode, color = Color.White, fontSize = (size.value * 0.42f).sp, fontWeight = FontWeight.Bold)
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

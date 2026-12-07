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
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 00.02 / 03.01 / 08.01 / 08.03：跨页面复用的多色矢量邮箱品牌徽标（Gmail 四色 M、Outlook 蓝标、QQ 信封、网易等）。
 */
@Composable
fun ProviderBrandGlyph(
    provider: MailProviderType,
    size: Dp = 14.dp,
    modifier: Modifier = Modifier
) {
    when (provider) {
        MailProviderType.GMAIL -> Canvas(modifier.size(size)) {
            val w = this.size.width; val h = this.size.height
            val sw = w * 0.17f
            drawLine(Color(0xFF4285F4), Offset(w * 0.14f, h * 0.82f), Offset(w * 0.14f, h * 0.24f), sw, StrokeCap.Round)
            drawLine(Color(0xFF34A853), Offset(w * 0.86f, h * 0.82f), Offset(w * 0.86f, h * 0.24f), sw, StrokeCap.Round)
            val vPath = Path().apply {
                moveTo(w * 0.14f, h * 0.24f)
                lineTo(w * 0.50f, h * 0.56f)
                lineTo(w * 0.86f, h * 0.24f)
            }
            drawPath(vPath, Color(0xFFEA4335), style = Stroke(width = sw, cap = StrokeCap.Round, join = StrokeJoin.Round))
            drawCircle(Color(0xFFFBBC05), radius = sw * 0.52f, center = Offset(w * 0.86f, h * 0.24f))
        }
        MailProviderType.OUTLOOK -> Canvas(modifier.size(size)) {
            val w = this.size.width; val h = this.size.height
            drawRoundRect(Color(0xFF28A8EA), Offset(w * 0.30f, h * 0.14f), Size(w * 0.62f, h * 0.72f), CornerRadius(w * 0.16f))
            drawRoundRect(Color(0xFF0078D4), Offset(w * 0.08f, h * 0.22f), Size(w * 0.52f, h * 0.56f), CornerRadius(w * 0.14f))
            drawCircle(Color.White, radius = w * 0.13f, center = Offset(w * 0.34f, h * 0.50f), style = Stroke(width = w * 0.09f))
        }
        MailProviderType.QQ -> Canvas(modifier.size(size)) {
            val w = this.size.width; val h = this.size.height
            drawRoundRect(Color(0xFFF59E0B), Offset(w * 0.08f, h * 0.18f), Size(w * 0.84f, h * 0.64f), CornerRadius(w * 0.16f))
            val flap = Path().apply {
                moveTo(w * 0.16f, h * 0.28f)
                lineTo(w * 0.50f, h * 0.54f)
                lineTo(w * 0.84f, h * 0.28f)
            }
            drawPath(flap, Color.White, style = Stroke(width = w * 0.10f, cap = StrokeCap.Round, join = StrokeJoin.Round))
        }
        else -> {
            val (accent, label) = providerVisualSpec(provider)
            Box(
                modifier = modifier
                    .size(size)
                    .clip(RoundedCornerShape(size * 0.28f))
                    .background(accent),
                contentAlignment = Alignment.Center
            ) {
                Text(
                    text = label,
                    color = Color.White,
                    fontSize = (size.value * 0.60f).sp,
                    fontWeight = FontWeight.Bold,
                    lineHeight = (size.value * 0.65f).sp
                )
            }
        }
    }
}

/**
 * 画板 08.01 / 08.03：带柔和浅色底板与细边框的圆角方形品牌砖块（如 34.dp 设置账户卡与 24.dp 叠放小徽标）。
 */
@Composable
fun ProviderBrandTile(
    provider: MailProviderType,
    size: Dp = 34.dp,
    cornerRadius: Dp = 10.dp,
    modifier: Modifier = Modifier
) {
    val isDark = OmniTheme.colors.isDark
    val (accent, _) = providerVisualSpec(provider)
    val bg = if (isDark) accent.copy(alpha = 0.18f) else accent.copy(alpha = 0.10f)
    val stroke = if (isDark) accent.copy(alpha = 0.36f) else accent.copy(alpha = 0.26f)
    val shape = RoundedCornerShape(cornerRadius)
    Box(
        modifier = modifier
            .size(size)
            .clip(shape)
            .background(bg)
            .border(1.dp, stroke, shape),
        contentAlignment = Alignment.Center
    ) {
        ProviderBrandGlyph(provider = provider, size = size * 0.48f)
    }
}

fun providerShortBrandName(provider: MailProviderType, fallbackName: String = ""): String = when (provider) {
    MailProviderType.GMAIL -> "Gmail"
    MailProviderType.OUTLOOK -> "Outlook"
    MailProviderType.QQ -> "QQ"
    MailProviderType.NETEASE_163 -> "网易"
    MailProviderType.ICLOUD -> "iCloud"
    MailProviderType.YAHOO -> "Yahoo"
    MailProviderType.YANDEX -> "Yandex"
    MailProviderType.NAVER -> "Naver"
    MailProviderType.FASTMAIL_JMAP -> "Fastmail"
    MailProviderType.LINUX_DO -> "Linux.do"
    MailProviderType.CUSTOM_IMAP -> fallbackName.ifBlank { "自建邮局" }
    MailProviderType.WORKBUDDY_AGENT -> "WorkBuddy"
    MailProviderType.MUSE_MAIL -> "Muse"
}

private fun providerVisualSpec(provider: MailProviderType): Pair<Color, String> = when (provider) {
    MailProviderType.GMAIL -> Color(0xFFEA4335) to "M"
    MailProviderType.OUTLOOK -> Color(0xFF0078D4) to "O"
    MailProviderType.QQ -> Color(0xFFD97706) to "Q"
    MailProviderType.NETEASE_163 -> Color(0xFFDC2626) to "網"
    MailProviderType.ICLOUD -> Color(0xFF0284C7) to "☁"
    MailProviderType.YAHOO -> Color(0xFF7C3AED) to "Y"
    MailProviderType.YANDEX -> Color(0xFFEF4444) to "Я"
    MailProviderType.NAVER -> Color(0xFF16A34A) to "N"
    MailProviderType.FASTMAIL_JMAP -> Color(0xFF4F46E5) to "F"
    MailProviderType.LINUX_DO -> Color(0xFF0F172A) to "L"
    MailProviderType.CUSTOM_IMAP -> Color(0xFF0284C7) to "@"
    MailProviderType.WORKBUDDY_AGENT -> Color(0xFF10B981) to "W"
    MailProviderType.MUSE_MAIL -> Color(0xFF6366F1) to "M"
}

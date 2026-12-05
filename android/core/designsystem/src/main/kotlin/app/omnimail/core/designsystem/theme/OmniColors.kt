package app.omnimail.core.designsystem.theme

import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.graphics.luminance

/**
 * OmniMail 44 项 W3C DTCG 浅/深双模语义颜色令牌（每模式 26 项颜色令牌，对齐 DESIGN_SPEC.md）。
 */
@Immutable
data class OmniColorTokens(
    val isDark: Boolean,
    val bgCanvas: Color,
    val bgCard: Color,
    val bgSurface: Color,
    val bgSubtle: Color,
    val bgSelected: Color,
    val bgNavActive: Color,
    val bgAiSurface: Color,
    val bgAiSubtle: Color,
    val borderDefault: Color,
    val borderStrong: Color,
    val borderSelected: Color,
    val borderAi: Color,
    val textInk: Color,
    val textBody: Color,
    val textSecondary: Color,
    val textMuted: Color,
    val brandPrimary: Color,
    val brandPrimaryInk: Color,
    val brandAccent: Color,
    val brandAi: Color,
    val statusSuccess: Color,
    val statusSuccessBg: Color,
    val statusWarning: Color,
    val statusWarningBg: Color,
    val statusDanger: Color,
    val statusDangerBg: Color
)

val LightOmniColorTokens = OmniColorTokens(
    isDark = false,
    bgCanvas = Color(0xFFEFF2F6),
    bgCard = Color(0xFFFFFFFF),
    bgSurface = Color(0xFFF7F9FC),
    bgSubtle = Color(0xFFEAEFF5),
    bgSelected = Color(0xFFEDF3FF),
    bgNavActive = Color(0xFFFFFFFF),
    bgAiSurface = Color(0xFFF5F6FF),
    bgAiSubtle = Color(0xFFEAEDFF),
    borderDefault = Color(0xFFE2E7F0),
    borderStrong = Color(0xFFCBD5E1),
    borderSelected = Color(0xFF93C5FD),
    borderAi = Color(0xFFD6DAFC),
    textInk = Color(0xFF0F172A),
    textBody = Color(0xFF334155),
    textSecondary = Color(0xFF526075),
    textMuted = Color(0xFF5E6B7E),
    brandPrimary = Color(0xFF141E2E),
    brandPrimaryInk = Color(0xFFFFFFFF),
    brandAccent = Color(0xFF2563EB),
    brandAi = Color(0xFF4F46E5),
    statusSuccess = Color(0xFF15803D),
    statusSuccessBg = Color(0xFFECFDF3),
    statusWarning = Color(0xFFB45309),
    statusWarningBg = Color(0xFFFEF3C7),
    statusDanger = Color(0xFFBE123C),
    statusDangerBg = Color(0xFFFFF1F2)
)

val DarkOmniColorTokens = OmniColorTokens(
    isDark = true,
    bgCanvas = Color(0xFF0B0E14),
    bgCard = Color(0xFF131822),
    bgSurface = Color(0xFF181F2C),
    bgSubtle = Color(0xFF1F2737),
    bgSelected = Color(0xFF1B2842),
    bgNavActive = Color(0xFF1B2332),
    bgAiSurface = Color(0xFF1A1B32),
    bgAiSubtle = Color(0xFF26284A),
    borderDefault = Color(0xFF232B3A),
    borderStrong = Color(0xFF333E52),
    borderSelected = Color(0xFF3B82F6),
    borderAi = Color(0xFF343766),
    textInk = Color(0xFFF1F5F9),
    textBody = Color(0xFFCBD5E1),
    textSecondary = Color(0xFF94A3B8),
    textMuted = Color(0xFF8292A8),
    brandPrimary = Color(0xFFF1F5F9),
    brandPrimaryInk = Color(0xFF0F172A),
    brandAccent = Color(0xFF60A5FA),
    brandAi = Color(0xFF818CF8),
    statusSuccess = Color(0xFF4ADE80),
    statusSuccessBg = Color(0xFF0F291E),
    statusWarning = Color(0xFFFBBF24),
    statusWarningBg = Color(0xFF2B2110),
    statusDanger = Color(0xFFFB7185),
    statusDangerBg = Color(0xFF2D1620)
)

object OmniProviderColors {
    val Gmail = Color(0xFFEA4335)
    val Outlook = Color(0xFF0078D4)
    val Qq = Color(0xFFF59E0B)
    val Netease163 = Color(0xFFDC2626)
    val ICloud = Color(0xFF0EA5E9)
    val Fastmail = Color(0xFF4F46E5)
    val Yahoo = Color(0xFF7C3AED)
    val Yandex = Color(0xFFEF4444)
    val Naver = Color(0xFF16A34A)
    val CustomImap = Color(0xFF141E2E)
}

fun parseHexColor(
    hex: String,
    fallback: Color = LightOmniColorTokens.brandAccent,
    ensureReadableOnDark: Boolean = false
): Color {
    val clean = hex.trim().removePrefix("#")
    val parsed = when (clean.length) {
        6 -> clean.toLongOrNull(16)?.let { 0xFF000000L or it }
        8 -> clean.toLongOrNull(16)
        else -> null
    }
    val raw = parsed?.let { Color(it) } ?: fallback
    if (!ensureReadableOnDark) return raw
    val maxCh = maxOf(raw.red, raw.green, raw.blue)
    val minCh = minOf(raw.red, raw.green, raw.blue)
    val chroma = maxCh - minCh
    if (chroma < 0.08f && raw.luminance() < 0.25f) return Color(0xFF94A3B8)
    val lum = raw.luminance()
    return if (lum < 0.26f) {
        val boost = ((0.30f - lum) * 1.45f).coerceIn(0.22f, 0.44f)
        lerp(raw, Color.White, boost)
    } else raw
}

val LocalOmniColors = staticCompositionLocalOf { LightOmniColorTokens }

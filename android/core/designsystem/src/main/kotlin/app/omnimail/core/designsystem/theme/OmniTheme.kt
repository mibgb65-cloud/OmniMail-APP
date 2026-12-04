package app.omnimail.core.designsystem.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import app.omnimail.core.contract.model.ThemeMode

/**
 * OmniMail 统一双模主题入口，支持跟随系统、强制浅色与强制深色实时切换。
 */
object OmniTheme {
    val colors: OmniColorTokens
        @Composable
        @ReadOnlyComposable
        get() = LocalOmniColors.current

    val spacing: OmniSpacingTokens
        @Composable
        @ReadOnlyComposable
        get() = LocalOmniSpacing.current

    val radius: OmniRadiusTokens
        @Composable
        @ReadOnlyComposable
        get() = LocalOmniRadius.current

    val touch: OmniTouchTokens
        @Composable
        @ReadOnlyComposable
        get() = LocalOmniTouch.current

    val typography: OmniTypographyTokens
        @Composable
        @ReadOnlyComposable
        get() = LocalOmniTypography.current
}

@Composable
fun OmniMailTheme(
    themeMode: ThemeMode = ThemeMode.SYSTEM,
    content: @Composable () -> Unit
) {
    val systemDark = isSystemInDarkTheme()
    val useDark = when (themeMode) {
        ThemeMode.SYSTEM -> systemDark
        ThemeMode.LIGHT -> false
        ThemeMode.DARK -> true
    }
    val omniColors = if (useDark) DarkOmniColorTokens else LightOmniColorTokens
    val materialScheme = omniColors.toMaterialColorScheme()

    CompositionLocalProvider(
        LocalOmniColors provides omniColors,
        LocalOmniSpacing provides DefaultOmniSpacing,
        LocalOmniRadius provides DefaultOmniRadius,
        LocalOmniTouch provides DefaultOmniTouch,
        LocalOmniTypography provides DefaultOmniTypography
    ) {
        MaterialTheme(
            colorScheme = materialScheme,
            content = content
        )
    }
}

private fun OmniColorTokens.toMaterialColorScheme(): ColorScheme {
    return if (isDark) {
        darkColorScheme(
            primary = brandAccent,
            onPrimary = bgCard,
            secondary = brandAi,
            background = bgCanvas,
            onBackground = textInk,
            surface = bgCard,
            onSurface = textInk,
            surfaceVariant = bgSurface,
            onSurfaceVariant = textSecondary,
            outline = borderDefault,
            error = statusDanger,
            onError = bgCard
        )
    } else {
        lightColorScheme(
            primary = brandAccent,
            onPrimary = bgCard,
            secondary = brandAi,
            background = bgCanvas,
            onBackground = textInk,
            surface = bgCard,
            onSurface = textInk,
            surfaceVariant = bgSurface,
            onSurfaceVariant = textSecondary,
            outline = borderDefault,
            error = statusDanger,
            onError = bgCard
        )
    }
}

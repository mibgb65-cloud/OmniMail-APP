package app.omnimail.core.designsystem.theme

import android.app.Activity
import android.content.Context
import android.content.ContextWrapper
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.platform.LocalView
import androidx.core.view.WindowCompat
import app.omnimail.core.contract.model.ThemeMode

/**
 * OmniMail 统一双模主题入口，支持跟随系统、强制浅色与强制深色实时切换，并联动系统状态栏与导航栏图标反色。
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
    val view = LocalView.current
    if (!view.isInEditMode) {
        LaunchedEffect(useDark) {
            view.context.findActivity()?.window?.let { window ->
                val controller = WindowCompat.getInsetsController(window, view)
                controller.isAppearanceLightStatusBars = !useDark
                controller.isAppearanceLightNavigationBars = !useDark
            }
        }
    }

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

private tailrec fun Context.findActivity(): Activity? = when (this) {
    is Activity -> this
    is ContextWrapper -> baseContext.findActivity()
    else -> null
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
            surfaceContainer = bgSurface,
            surfaceContainerHigh = bgSubtle,
            surfaceContainerHighest = bgSubtle,
            outline = borderStrong,
            outlineVariant = borderDefault,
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
            surfaceContainer = bgSurface,
            surfaceContainerHigh = bgSubtle,
            surfaceContainerHighest = bgSubtle,
            outline = borderStrong,
            outlineVariant = borderDefault,
            error = statusDanger,
            onError = bgCard
        )
    }
}

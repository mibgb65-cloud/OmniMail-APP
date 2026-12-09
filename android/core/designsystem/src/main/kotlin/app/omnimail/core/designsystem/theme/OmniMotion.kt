package app.omnimail.core.designsystem.theme

import androidx.compose.animation.ContentTransform
import androidx.compose.animation.SizeTransform
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.LocalIndication
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.graphicsLayer

/**
 * OmniMail 全局空间转场与微交互动效令牌（遵循 Material 3 Expressive 曲线，仅驱动 GPU 合成层属性）。
 */
object OmniMotion {
    val EmphasizedEasing = CubicBezierEasing(0.2f, 0.0f, 0.0f, 1.0f)
    val EmphasizedDecelerate = CubicBezierEasing(0.05f, 0.7f, 0.1f, 1.0f)
    val EmphasizedAccelerate = CubicBezierEasing(0.3f, 0.0f, 0.8f, 0.15f)

    val InteractiveSpring = spring<Float>(
        dampingRatio = 0.80f,
        stiffness = Spring.StiffnessMediumLow
    )

    /** 一级底栏 / 侧栏 Tab 切换：按页签顺序执行轻量水平共享轴平滑过渡。 */
    fun tabSwitchTransform(forward: Boolean): ContentTransform {
        val dir = if (forward) 1 else -1
        val enter = slideInHorizontally(tween(250, easing = EmphasizedDecelerate)) { dir * (it / 9) } +
            fadeIn(tween(200, easing = EmphasizedDecelerate))
        val exit = slideOutHorizontally(tween(180, easing = EmphasizedAccelerate)) { -dir * (it / 12) } +
            fadeOut(tween(140))
        return ContentTransform(enter, exit, sizeTransform = SizeTransform(clip = true))
    }

    /** 二级层级页面推栈：新页面从右侧滑入覆盖，底层页面产生 -10% 景深视差与柔和压暗。 */
    fun hierarchicalPushTransform(zIndex: Float): ContentTransform {
        val enter = slideInHorizontally(tween(300, easing = EmphasizedDecelerate)) { (it * 0.28f).toInt() } +
            fadeIn(tween(210, easing = EmphasizedDecelerate)) +
            scaleIn(tween(300, easing = EmphasizedDecelerate), initialScale = 0.985f)
        val exit = slideOutHorizontally(tween(280, easing = EmphasizedEasing)) { -(it * 0.10f).toInt() } +
            fadeOut(tween(240), targetAlpha = 0.76f) +
            scaleOut(tween(280, easing = EmphasizedEasing), targetScale = 0.965f)
        return ContentTransform(enter, exit, targetContentZIndex = zIndex, sizeTransform = SizeTransform(clip = true))
    }

    /** 二级层级页面退栈：顶层页面向右滑出（保持高层级 zIndex），底层页面从视差位复位。 */
    fun hierarchicalPopTransform(zIndex: Float): ContentTransform {
        val enter = slideInHorizontally(tween(280, easing = EmphasizedDecelerate)) { -(it * 0.10f).toInt() } +
            fadeIn(tween(210), initialAlpha = 0.76f) +
            scaleIn(tween(280, easing = EmphasizedDecelerate), initialScale = 0.965f)
        val exit = slideOutHorizontally(tween(250, easing = EmphasizedAccelerate)) { (it * 0.30f).toInt() } +
            fadeOut(tween(190)) +
            scaleOut(tween(250, easing = EmphasizedAccelerate), targetScale = 0.985f)
        return ContentTransform(enter, exit, targetContentZIndex = zIndex, sizeTransform = SizeTransform(clip = true))
    }

    /** 模态创作 / 接入向导页弹出：底部上浮展开 + 底层轻推后退。 */
    fun modalSheetPushTransform(zIndex: Float): ContentTransform {
        val enter = slideInVertically(tween(310, easing = EmphasizedDecelerate)) { (it * 0.18f).toInt() } +
            fadeIn(tween(210, easing = EmphasizedDecelerate)) +
            scaleIn(tween(310, easing = EmphasizedDecelerate), initialScale = 0.96f)
        val exit = scaleOut(tween(290, easing = EmphasizedEasing), targetScale = 0.95f) +
            fadeOut(tween(250), targetAlpha = 0.74f)
        return ContentTransform(enter, exit, targetContentZIndex = zIndex, sizeTransform = SizeTransform(clip = true))
    }

    /** 模态创作 / 接入向导页收起：向下顺滑沉降消散 + 底层复位。 */
    fun modalSheetPopTransform(zIndex: Float): ContentTransform {
        val enter = scaleIn(tween(270, easing = EmphasizedDecelerate), initialScale = 0.95f) +
            fadeIn(tween(210), initialAlpha = 0.74f)
        val exit = slideOutVertically(tween(240, easing = EmphasizedAccelerate)) { (it * 0.20f).toInt() } +
            fadeOut(tween(170)) +
            scaleOut(tween(240, easing = EmphasizedAccelerate), targetScale = 0.96f)
        return ContentTransform(enter, exit, targetContentZIndex = zIndex, sizeTransform = SizeTransform(clip = true))
    }

    /** 全局搜索焦点展开与收起（Z 轴微缩放过渡）。 */
    fun focalSearchTransform(entering: Boolean, zIndex: Float): ContentTransform {
        return if (entering) {
            val enter = fadeIn(tween(220, easing = EmphasizedDecelerate)) +
                scaleIn(tween(240, easing = EmphasizedDecelerate), initialScale = 0.965f) +
                slideInVertically(tween(240, easing = EmphasizedDecelerate)) { -(it / 24) }
            val exit = fadeOut(tween(180), targetAlpha = 0.80f) +
                scaleOut(tween(240, easing = EmphasizedEasing), targetScale = 0.98f)
            ContentTransform(enter, exit, targetContentZIndex = zIndex, sizeTransform = SizeTransform(clip = true))
        } else {
            val enter = fadeIn(tween(190), initialAlpha = 0.80f) +
                scaleIn(tween(220, easing = EmphasizedDecelerate), initialScale = 0.98f)
            val exit = fadeOut(tween(160)) +
                scaleOut(tween(200, easing = EmphasizedAccelerate), targetScale = 0.965f)
            ContentTransform(enter, exit, targetContentZIndex = zIndex, sizeTransform = SizeTransform(clip = true))
        }
    }

    /** 多步向导（0..3）与双栏阅读器邮件切换动效。 */
    fun stepWizardTransform(forward: Boolean): ContentTransform = tabSwitchTransform(forward)

    fun readerMessageSwitchTransform(): ContentTransform {
        val enter = fadeIn(tween(220, easing = EmphasizedDecelerate)) +
            slideInVertically(tween(240, easing = EmphasizedDecelerate)) { it / 28 }
        val exit = fadeOut(tween(140))
        return ContentTransform(enter, exit, sizeTransform = SizeTransform(clip = true))
    }

    /** 私密空间生物识别安全锁遮罩切入切出。 */
    fun vaultLockTransform(locking: Boolean): ContentTransform {
        val enter = fadeIn(tween(240, easing = EmphasizedDecelerate)) +
            scaleIn(tween(260, easing = EmphasizedDecelerate), initialScale = if (locking) 1.03f else 0.97f)
        val exit = fadeOut(tween(180)) +
            scaleOut(tween(200, easing = EmphasizedAccelerate), targetScale = if (locking) 0.97f else 1.02f)
        return ContentTransform(enter, exit, sizeTransform = SizeTransform(clip = true))
    }
}

/**
 * 零重排 GPU 合成层按压弹性缩放点击修饰符。
 */
@Composable
fun Modifier.omniClickableScale(
    pressedScale: Float = 0.95f,
    enabled: Boolean = true,
    onClick: () -> Unit
): Modifier {
    val interactionSource = remember { MutableInteractionSource() }
    val isPressed by interactionSource.collectIsPressedAsState()
    val scale by animateFloatAsState(
        targetValue = if (isPressed && enabled) pressedScale else 1f,
        animationSpec = OmniMotion.InteractiveSpring,
        label = "omniPressScale"
    )
    return this
        .graphicsLayer {
            scaleX = scale
            scaleY = scale
        }
        .clickable(
            interactionSource = interactionSource,
            indication = LocalIndication.current,
            enabled = enabled,
            onClick = onClick
        )
}

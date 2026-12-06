package app.omnimail.android.ui

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.ContentTransform
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.UndoBannerState
import app.omnimail.core.designsystem.component.UndoSnackbarBar
import app.omnimail.core.designsystem.theme.OmniMotion

internal data class OmniRouteFrame(
    val depth: Int,
    val route: OmniScreenRoute
) {
    val stateKey: String
        get() = "$depth:$route"
}

/**
 * 承载页面栈共享轴/模态转场与历史页面滚动位置保持（SaveableStateHolder）。
 */
@Composable
internal fun OmniRouteTransitionHost(
    routeStack: List<OmniScreenRoute>,
    modifier: Modifier = Modifier,
    content: @Composable BoxScope.(OmniRouteFrame) -> Unit
) {
    val stateHolder = rememberSaveableStateHolder()
    val activeKeys by rememberUpdatedState(
        routeStack.mapIndexed { idx, r -> "${idx + 1}:$r" }.toSet()
    )
    val currentRoute = routeStack.lastOrNull() ?: OmniScreenRoute.RootTabs
    val currentFrame = OmniRouteFrame(depth = routeStack.size.coerceAtLeast(1), route = currentRoute)
    var sameDepthBump by remember { mutableFloatStateOf(0f) }

    AnimatedContent(
        targetState = currentFrame,
        modifier = modifier.fillMaxSize(),
        transitionSpec = {
            if (targetState.depth != initialState.depth) {
                sameDepthBump = 0f
            } else if (targetState != initialState) {
                sameDepthBump += 0.05f
            }
            val zIndex = targetState.depth.toFloat() + sameDepthBump
            resolveRouteTransition(initialState, targetState, zIndex)
        },
        contentKey = { it.stateKey },
        label = "omniRouteTransition"
    ) { frame ->
        stateHolder.SaveableStateProvider(frame.stateKey) {
            Box(Modifier.fillMaxSize()) {
                content(frame)
            }
        }
        DisposableEffect(frame.stateKey) {
            onDispose {
                if (frame.stateKey !in activeKeys) {
                    stateHolder.removeState(frame.stateKey)
                }
            }
        }
    }
}

internal fun resolveRouteTransition(
    initial: OmniRouteFrame,
    target: OmniRouteFrame,
    zIndex: Float
): ContentTransform {
    val isPop = target.depth < initial.depth
    return if (isPop) {
        when (initial.route) {
            is OmniScreenRoute.Compose, OmniScreenRoute.Onboarding ->
                OmniMotion.modalSheetPopTransform(zIndex)
            is OmniScreenRoute.GlobalSearch ->
                OmniMotion.focalSearchTransform(entering = false, zIndex = zIndex)
            else ->
                OmniMotion.hierarchicalPopTransform(zIndex)
        }
    } else {
        when (target.route) {
            is OmniScreenRoute.Compose, OmniScreenRoute.Onboarding ->
                OmniMotion.modalSheetPushTransform(zIndex)
            is OmniScreenRoute.GlobalSearch ->
                OmniMotion.focalSearchTransform(entering = true, zIndex = zIndex)
            else ->
                OmniMotion.hierarchicalPushTransform(zIndex)
        }
    }
}

/**
 * 带底部平滑上浮与收起过渡的撤销/提示胶囊条。
 */
@Composable
internal fun AnimatedUndoBannerSlot(
    banner: UndoBannerState?,
    isSubRoute: Boolean,
    onUndoIds: (List<String>) -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier
) {
    var cachedBanner by remember { mutableStateOf(banner) }
    if (banner != null) {
        cachedBanner = banner
    }
    AnimatedVisibility(
        visible = banner != null,
        modifier = modifier,
        enter = slideInVertically(tween(240, easing = OmniMotion.EmphasizedDecelerate)) { it / 2 } +
            fadeIn(tween(180)),
        exit = slideOutVertically(tween(180, easing = OmniMotion.EmphasizedAccelerate)) { it / 2 } +
            fadeOut(tween(140)),
        label = "undoBannerTransition"
    ) {
        cachedBanner?.let { current ->
            val canUndo = !isSubRoute && current.undoMessageIds.isNotEmpty()
            UndoSnackbarBar(
                message = current.text,
                actionLabel = when {
                    canUndo -> "撤销"
                    isSubRoute -> "知道了"
                    else -> "关闭"
                },
                onUndo = { if (canUndo) onUndoIds(current.undoMessageIds) },
                onDismiss = onDismiss
            )
        }
    }
}

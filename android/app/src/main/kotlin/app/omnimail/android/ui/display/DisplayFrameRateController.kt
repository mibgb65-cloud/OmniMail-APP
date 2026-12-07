package app.omnimail.android.ui.display

import android.app.Activity
import android.hardware.display.DisplayManager
import android.os.Build
import android.view.Display
import android.view.View
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalView
import app.omnimail.android.ui.vault.BiometricAuthHelper.findFragmentActivity
import app.omnimail.core.contract.model.RefreshRatePolicy
import kotlin.math.abs
import kotlin.math.roundToInt
import kotlinx.coroutines.delay

internal data class DisplayModeSpec(
    val modeId: Int,
    val width: Int,
    val height: Int,
    val refreshRate: Float
)

internal data class DisplayHardwareCapabilities(
    val currentHz: Float = 60f,
    val maxSupportedHz: Float = 60f,
    val minSupportedHz: Float = 60f
) {
    val supportsHighRefresh: Boolean get() = maxSupportedHz >= 88f
    val supportsLtpoVariable: Boolean get() = supportsHighRefresh && (maxSupportedHz - minSupportedHz >= 24f || Build.VERSION.SDK_INT >= 34)
    val summaryLabel: String
        get() = if (supportsHighRefresh) {
            "屏幕峰值 ${maxSupportedHz.roundToInt()}Hz · 当前档位 ${currentHz.roundToInt()}Hz"
        } else {
            "标准 ${maxSupportedHz.roundToInt()}Hz 显示面板"
        }
}

/**
 * 纯函数协商同物理分辨率下的目标 Display.Mode，便于在 JVM 单元测试中精确验证 60/90/120/144Hz 与 LTPO 策略。
 */
internal fun selectTargetDisplayMode(
    active: DisplayModeSpec,
    supported: List<DisplayModeSpec>,
    policy: RefreshRatePolicy
): DisplayModeSpec {
    val sameResolution = supported.filter { it.width == active.width && it.height == active.height }
        .ifEmpty { listOf(active) }
    return when (policy) {
        RefreshRatePolicy.ADAPTIVE_LTPO, RefreshRatePolicy.HIGH_MAX ->
            sameResolution.maxByOrNull { it.refreshRate } ?: active
        RefreshRatePolicy.STANDARD_60 ->
            sameResolution.filter { it.refreshRate <= 62f }.maxByOrNull { it.refreshRate }
                ?: sameResolution.minByOrNull { abs(it.refreshRate - 60f) }
                ?: active
    }
}

/**
 * 90Hz / 120Hz / 144Hz 高刷解锁与 Android LTPO（1Hz~120Hz）自适应帧率调度器：
 * 1. 解锁国产 ROM（HyperOS / ColorOS / OriginOS 等）同分辨率峰值 `preferredDisplayModeId`；
 * 2. 在 `ADAPTIVE_LTPO` 模式下：触摸滑动、路由转场、下拉刷新等活跃窗口期请求峰值帧率（HIGH），
 *    静止阅读超过 1.6s 后自动降回低功耗空闲提示（NORMAL / UNSPECIFIED），让 LTPO 硬件自动降频省电。
 */
@Composable
internal fun Modifier.omniAdaptiveFrameRate(
    policy: RefreshRatePolicy,
    navigationPulseKey: Any?,
    onCapabilitiesUpdated: (DisplayHardwareCapabilities) -> Unit = {}
): Modifier {
    val view = LocalView.current
    val activity = view.context.findFragmentActivity()
    var interactionTick by remember { mutableStateOf(0L) }
    var isInteractiveBurst by remember { mutableStateOf(true) }
    var maxHz by remember { mutableFloatStateOf(60f) }

    LaunchedEffect(navigationPulseKey) {
        interactionTick = System.nanoTime()
    }

    LaunchedEffect(policy, interactionTick) {
        if (policy != RefreshRatePolicy.ADAPTIVE_LTPO) {
            isInteractiveBurst = policy == RefreshRatePolicy.HIGH_MAX
            return@LaunchedEffect
        }
        isInteractiveBurst = true
        delay(1_600)
        isInteractiveBurst = false
    }

    DisposableEffect(activity, policy) {
        val displayManager = activity?.getSystemService(DisplayManager::class.java)
        fun syncWindowDisplayMode() {
            if (activity == null) return
            val caps = applyWindowDisplayPolicy(activity, policy, isInteractiveBurst)
            maxHz = caps.maxSupportedHz
            onCapabilitiesUpdated(caps)
        }
        syncWindowDisplayMode()
        val listener = object : DisplayManager.DisplayListener {
            override fun onDisplayAdded(displayId: Int) = Unit
            override fun onDisplayRemoved(displayId: Int) = Unit
            override fun onDisplayChanged(displayId: Int) = syncWindowDisplayMode()
        }
        displayManager?.registerDisplayListener(listener, null)
        onDispose { displayManager?.unregisterDisplayListener(listener) }
    }

    LaunchedEffect(activity, view, policy, isInteractiveBurst, maxHz) {
        if (activity != null && Build.VERSION.SDK_INT < 35 && policy == RefreshRatePolicy.ADAPTIVE_LTPO) {
            applyWindowDisplayPolicy(activity, policy, isInteractiveBurst)
        }
        applyLtpoViewHint(view, policy, isInteractiveBurst)
    }

    return this.pointerInput(policy) {
        if (policy != RefreshRatePolicy.ADAPTIVE_LTPO) return@pointerInput
        awaitPointerEventScope {
            while (true) {
                val event = awaitPointerEvent(PointerEventPass.Initial)
                if (event.changes.any { it.pressed || it.previousPressed }) {
                    val now = System.nanoTime()
                    if (now - interactionTick > 180_000_000L) {
                        interactionTick = now
                    }
                }
            }
        }
    }
}

private fun applyWindowDisplayPolicy(
    activity: Activity,
    policy: RefreshRatePolicy,
    interactiveBurst: Boolean
): DisplayHardwareCapabilities {
    val display: Display = if (Build.VERSION.SDK_INT >= 30) {
        activity.display
    } else {
        @Suppress("DEPRECATION")
        activity.windowManager.defaultDisplay
    } ?: return DisplayHardwareCapabilities()

    val active = display.mode.let { DisplayModeSpec(it.modeId, it.physicalWidth, it.physicalHeight, it.refreshRate) }
    val supported = display.supportedModes.map {
        DisplayModeSpec(it.modeId, it.physicalWidth, it.physicalHeight, it.refreshRate)
    }
    val chosen = selectTargetDisplayMode(active, supported, policy)
    val sameRes = supported.filter { it.width == active.width && it.height == active.height }.ifEmpty { listOf(active) }
    val maxHz = sameRes.maxOf { it.refreshRate }
    val minHz = sameRes.minOf { it.refreshRate }

    val attrs = activity.window.attributes
    val targetRate = when (policy) {
        RefreshRatePolicy.HIGH_MAX -> chosen.refreshRate
        RefreshRatePolicy.STANDARD_60 -> 60f.coerceAtMost(chosen.refreshRate)
        // LTPO 自适应：交互活跃期显式提升 preferredRefreshRate 至峰值，静止阅读期归 0f 交由 LTPO 硬件动态降频省电
        RefreshRatePolicy.ADAPTIVE_LTPO -> if (interactiveBurst && Build.VERSION.SDK_INT < 35) chosen.refreshRate else 0f
    }
    if (attrs.preferredDisplayModeId != chosen.modeId || abs(attrs.preferredRefreshRate - targetRate) > 0.5f) {
        attrs.preferredDisplayModeId = chosen.modeId
        attrs.preferredRefreshRate = targetRate
        activity.window.attributes = attrs
    }
    return DisplayHardwareCapabilities(currentHz = chosen.refreshRate, maxSupportedHz = maxHz, minSupportedHz = minHz)
}

private fun applyLtpoViewHint(view: View, policy: RefreshRatePolicy, interactiveBurst: Boolean) {
    if (Build.VERSION.SDK_INT >= 35) {
        val categoryOrRate = when (policy) {
            RefreshRatePolicy.HIGH_MAX -> View.REQUESTED_FRAME_RATE_CATEGORY_HIGH
            RefreshRatePolicy.STANDARD_60 -> View.REQUESTED_FRAME_RATE_CATEGORY_NORMAL
            RefreshRatePolicy.ADAPTIVE_LTPO ->
                if (interactiveBurst) View.REQUESTED_FRAME_RATE_CATEGORY_HIGH
                else View.REQUESTED_FRAME_RATE_CATEGORY_LOW
        }
        runCatching { view.setRequestedFrameRate(categoryOrRate) }
    }
}

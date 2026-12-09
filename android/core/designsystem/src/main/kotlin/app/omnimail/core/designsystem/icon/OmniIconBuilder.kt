package app.omnimail.core.designsystem.icon

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.PathFillType
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.addPathNodes
import androidx.compose.ui.unit.dp
import java.util.concurrent.ConcurrentHashMap

private val iconCache = ConcurrentHashMap<String, ImageVector>()

internal fun omniVector(
    name: String,
    vararg svgPaths: String,
    autoMirror: Boolean = false
): ImageVector = iconCache.getOrPut(name) {
    ImageVector.Builder(
        name = name,
        defaultWidth = 24.dp,
        defaultHeight = 24.dp,
        viewportWidth = 24f,
        viewportHeight = 24f,
        autoMirror = autoMirror
    ).apply {
        svgPaths.forEach { d ->
            addPath(
                pathData = addPathNodes(d),
                pathFillType = PathFillType.NonZero,
                fill = SolidColor(Color.Black)
            )
        }
    }.build()
}

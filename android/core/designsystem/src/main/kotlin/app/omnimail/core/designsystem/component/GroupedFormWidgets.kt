package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.designsystem.icon.Visibility
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 02.03 / 08.03 / 08.05 / 08.11 跨页面复用的无边框分组卡片、分段胶囊轨道与右对齐内联输入行。
 */
@Composable
fun OmniSectionCaption(
    title: String,
    trailingLabel: String? = null,
    onTrailingClick: (() -> Unit)? = null,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    Row(
        modifier = modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 5.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(title, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.textSecondary, modifier = Modifier.weight(1f))
        if (!trailingLabel.isNullOrBlank()) {
            val clickMod = if (onTrailingClick != null) Modifier.clickable(onClick = onTrailingClick) else Modifier
            Text(trailingLabel, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent, modifier = clickMod)
        }
    }
}

@Composable
fun OmniGroupedCard(
    modifier: Modifier = Modifier,
    cornerRadiusDp: Int = 18,
    content: @Composable ColumnScope.() -> Unit
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(cornerRadiusDp.dp)
    Column(
        modifier = modifier
            .padding(horizontal = 16.dp)
            .fillMaxWidth()
            .shadow(if (colors.isDark) 0.dp else 1.5.dp, shape, clip = false)
            .clip(shape)
            .background(colors.bgCard)
            .border(1.dp, colors.borderDefault, shape),
        content = content
    )
}

@Composable
fun <T> OmniSegmentedTrack(
    options: List<Pair<T, String>>,
    selected: T,
    accentSelectedText: Boolean = false,
    modifier: Modifier = Modifier,
    onSelect: (T) -> Unit
) {
    val colors = OmniTheme.colors
    val trackShape = RoundedCornerShape(11.dp)
    val thumbShape = RoundedCornerShape(8.5.dp)
    Row(
        modifier = modifier
            .fillMaxWidth()
            .clip(trackShape)
            .background(colors.bgSubtle)
            .padding(3.dp),
        horizontalArrangement = Arrangement.spacedBy(3.dp)
    ) {
        options.forEach { (item, label) ->
            val active = item == selected
            val activeBg = colors.bgCard
            val textColor = when {
                active && accentSelectedText -> colors.brandAccent
                active -> colors.textInk
                else -> colors.textSecondary
            }
            Box(
                modifier = Modifier
                    .weight(1f)
                    .defaultMinSize(minHeight = 34.dp)
                    .then(if (active && !colors.isDark) Modifier.shadow(1.dp, thumbShape, clip = false) else Modifier)
                    .clip(thumbShape)
                    .background(if (active) activeBg else colors.bgSubtle)
                    .then(if (active) Modifier.border(0.5.dp, colors.borderDefault, thumbShape) else Modifier)
                    .clickable { onSelect(item) }
                    .padding(horizontal = 4.dp, vertical = 6.dp),
                contentAlignment = Alignment.Center
            ) {
                Text(
                    text = label,
                    fontSize = 12.sp,
                    fontWeight = if (active) FontWeight.Bold else FontWeight.Medium,
                    color = textColor,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }
        }
    }
}

@Composable
fun OmniInlineInputRow(
    label: String,
    value: String,
    onValueChange: (String) -> Unit,
    placeholder: String = "",
    isPassword: Boolean = false,
    showDivider: Boolean = true
) {
    val colors = OmniTheme.colors
    var revealPassword by remember { mutableStateOf(false) }
    Column {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .defaultMinSize(minHeight = 48.dp)
                .padding(horizontal = 14.dp, vertical = 10.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Text(label, fontSize = 13.5.sp, fontWeight = FontWeight.Medium, color = colors.textSecondary)
            Spacer(Modifier.width(12.dp))
            BasicTextField(
                value = value,
                onValueChange = onValueChange,
                singleLine = true,
                visualTransformation = if (isPassword && !revealPassword) PasswordVisualTransformation() else VisualTransformation.None,
                textStyle = TextStyle(color = colors.textInk, fontSize = 14.sp, fontWeight = FontWeight.SemiBold, textAlign = TextAlign.End),
                cursorBrush = SolidColor(colors.brandAccent),
                modifier = Modifier.weight(1f),
                decorationBox = { inner ->
                    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.CenterEnd) {
                        if (value.isEmpty() && placeholder.isNotEmpty()) {
                            Text(placeholder, fontSize = 13.sp, color = colors.textMuted, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                        inner()
                    }
                }
            )
            if (isPassword) {
                Spacer(Modifier.width(8.dp))
                Icon(
                    imageVector = Icons.Rounded.Visibility,
                    contentDescription = "切换密码可见",
                    tint = if (revealPassword) colors.brandAccent else colors.textMuted,
                    modifier = Modifier.size(18.dp).clickable { revealPassword = !revealPassword }
                )
            }
        }
        if (showDivider) {
            HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 14.dp))
        }
    }
}

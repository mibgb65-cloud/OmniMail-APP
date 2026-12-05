package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Search
import app.omnimail.core.designsystem.icon.Tune
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * r=14.dp 全文搜索栏 + 右侧高级组合筛选触发器按钮。
 */
@Composable
fun OmniSearchBar(
    query: String,
    onQueryChange: (String) -> Unit,
    placeholder: String = "搜索发件人、正文、附件或 #标签...",
    onFilterClick: (() -> Unit)? = null,
    onSearchBarClick: (() -> Unit)? = null,
    readOnlyTrigger: Boolean = false,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(OmniTheme.radius.md)

    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp)
            .height(OmniTheme.touch.searchBarHeight)
            .clip(shape)
            .background(colors.bgCard)
            .border(1.dp, colors.borderDefault, shape)
            .then(
                if (readOnlyTrigger && onSearchBarClick != null) {
                    Modifier.clickable(onClick = onSearchBarClick)
                } else {
                    Modifier
                }
            )
            .padding(start = 12.dp, end = 6.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(
            imageVector = Icons.Rounded.Search,
            contentDescription = "搜索",
            tint = colors.textMuted,
            modifier = Modifier.size(18.dp)
        )
        Spacer(Modifier.width(8.dp))
        Box(modifier = Modifier.weight(1f), contentAlignment = Alignment.CenterStart) {
            if (readOnlyTrigger) {
                Text(
                    text = query.ifBlank { placeholder },
                    style = OmniTheme.typography.captionSummary,
                    color = if (query.isBlank()) colors.textMuted else colors.textInk
                )
            } else {
                if (query.isEmpty()) {
                    Text(placeholder, style = OmniTheme.typography.captionSummary, color = colors.textMuted)
                }
                BasicTextField(
                    value = query,
                    onValueChange = onQueryChange,
                    singleLine = true,
                    textStyle = OmniTheme.typography.subjectEmphasis.copy(color = colors.textInk),
                    cursorBrush = SolidColor(colors.brandAccent),
                    modifier = Modifier.fillMaxWidth()
                )
            }
        }
        if (query.isNotEmpty() && !readOnlyTrigger) {
            Box(
                modifier = Modifier
                    .size(width = 40.dp, height = 46.dp)
                    .clip(CircleShape)
                    .clickable { onQueryChange("") },
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Rounded.Close,
                    contentDescription = "清除关键词",
                    tint = colors.textMuted,
                    modifier = Modifier.size(18.dp)
                )
            }
        }
        if (onFilterClick != null) {
            Box(
                modifier = Modifier
                    .size(width = 44.dp, height = 46.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .clickable(onClick = onFilterClick),
                contentAlignment = Alignment.Center
            ) {
                Box(
                    modifier = Modifier
                        .size(32.dp)
                        .clip(RoundedCornerShape(8.dp))
                        .background(colors.bgSurface),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(Icons.Rounded.Tune, contentDescription = "高级组合筛选", tint = colors.textSecondary, modifier = Modifier.size(16.dp))
                }
            }
        }
    }
}

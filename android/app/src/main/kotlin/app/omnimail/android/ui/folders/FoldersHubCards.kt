package app.omnimail.android.ui.folders

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.designsystem.icon.Layers
import app.omnimail.core.designsystem.theme.OmniTheme

@Composable
internal fun FoldersHubTopBar(
    workspaceName: String,
    onWorkspaceClick: () -> Unit,
    onNewTagClick: () -> Unit
) {
    val colors = OmniTheme.colors
    val pillShape = RoundedCornerShape(OmniTheme.radius.pill)
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Text(
            text = "文件夹",
            style = OmniTheme.typography.pageTitle.copy(fontSize = 23.sp, fontWeight = FontWeight.Bold),
            color = colors.textInk
        )
        Spacer(Modifier.width(8.dp))
        Row(
            modifier = Modifier
                .clip(pillShape)
                .background(colors.bgSelected)
                .border(1.dp, colors.brandAccent.copy(alpha = 0.28f), pillShape)
                .clickable(onClick = onWorkspaceClick)
                .padding(horizontal = 10.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Icon(Icons.Rounded.Layers, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(13.dp))
            Text(workspaceName, fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = colors.brandAccent, maxLines = 1)
        }
        Spacer(Modifier.weight(1f))
        Row(
            modifier = Modifier
                .shadow(elevation = if (colors.isDark) 0.dp else 2.dp, shape = pillShape, clip = false)
                .clip(pillShape)
                .background(colors.bgCard)
                .border(1.dp, colors.borderDefault, pillShape)
                .clickable(onClick = onNewTagClick)
                .padding(horizontal = 11.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(3.dp)
        ) {
            Icon(Icons.Rounded.Add, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(15.dp))
            Text("新建标签", fontSize = 12.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textInk)
        }
    }
}

@Composable
internal fun ProductivityMetricTile(
    icon: ImageVector,
    iconTint: Color,
    metricText: String,
    metricColor: Color,
    title: String,
    emphasizedBorder: Boolean = false,
    modifier: Modifier = Modifier,
    onClick: () -> Unit
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(16.dp)
    val stroke = if (emphasizedBorder) colors.brandAccent.copy(alpha = 0.28f) else colors.borderDefault
    Column(
        modifier = modifier
            .shadow(elevation = if (colors.isDark) 0.dp else 1.5.dp, shape = shape, clip = false)
            .clip(shape)
            .background(colors.bgCard)
            .border(1.dp, stroke, shape)
            .clickable(onClick = onClick)
            .padding(horizontal = 8.dp, vertical = 12.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(5.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            Icon(icon, contentDescription = null, tint = iconTint, modifier = Modifier.size(15.dp))
            Text(metricText, fontSize = 13.5.sp, fontWeight = FontWeight.Bold, color = metricColor, maxLines = 1)
        }
        Text(title, fontSize = 12.5.sp, fontWeight = FontWeight.SemiBold, color = colors.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
internal fun ColoredFolderBentoCard(
    icon: ImageVector,
    iconTint: Color,
    tileBg: Color,
    title: String,
    count: Int,
    countColor: Color,
    modifier: Modifier = Modifier,
    onClick: () -> Unit
) {
    val colors = OmniTheme.colors
    val shape = RoundedCornerShape(18.dp)
    Row(
        modifier = modifier
            .height(58.dp)
            .shadow(elevation = if (colors.isDark) 0.dp else 1.5.dp, shape = shape, clip = false)
            .clip(shape)
            .background(colors.bgCard)
            .border(1.dp, colors.borderDefault, shape)
            .clickable(onClick = onClick)
            .padding(horizontal = 12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Box(Modifier.size(34.dp).clip(RoundedCornerShape(10.dp)).background(tileBg), contentAlignment = Alignment.Center) {
            Icon(icon, contentDescription = title, tint = iconTint, modifier = Modifier.size(18.dp))
        }
        Spacer(Modifier.width(10.dp))
        Text(title, fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = colors.textInk, modifier = Modifier.weight(1f), maxLines = 1)
        Text("$count", fontSize = 15.sp, fontWeight = FontWeight.Bold, color = countColor)
    }
}

@Composable
internal fun GroupedMailboxRow(
    icon: ImageVector,
    title: String,
    count: Int,
    highlightCount: Boolean = false,
    showDivider: Boolean = true,
    onClick: () -> Unit
) {
    val colors = OmniTheme.colors
    Column {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .height(50.dp)
                .clickable(onClick = onClick)
                .padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(icon, contentDescription = title, tint = colors.textSecondary, modifier = Modifier.size(19.dp))
            Spacer(Modifier.width(12.dp))
            Text(title, fontSize = 14.5.sp, fontWeight = FontWeight.Medium, color = colors.textInk, modifier = Modifier.weight(1f))
            Text(
                text = "%,d".format(count),
                fontSize = 13.5.sp,
                fontWeight = if (highlightCount) FontWeight.Bold else FontWeight.Medium,
                color = if (highlightCount) colors.brandAccent else colors.textSecondary
            )
            Spacer(Modifier.width(4.dp))
            Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = colors.textMuted, modifier = Modifier.size(18.dp))
        }
        if (showDivider) {
            HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(start = 47.dp, end = 16.dp))
        }
    }
}

@Composable
internal fun LabelAndAgentRow(dotColor: Color, title: String, trailingText: String, trailingHighlight: Boolean = false, showDivider: Boolean = true, onClick: () -> Unit) {
    val colors = OmniTheme.colors
    Column {
        Row(
            modifier = Modifier.fillMaxWidth().height(50.dp).clickable(onClick = onClick).padding(horizontal = 16.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Box(Modifier.size(9.dp).clip(CircleShape).background(dotColor))
            Spacer(Modifier.width(12.dp))
            Text(title, fontSize = 14.sp, fontWeight = FontWeight.Medium, color = colors.textInk, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(trailingText, fontSize = 12.5.sp, fontWeight = if (trailingHighlight) FontWeight.SemiBold else FontWeight.Normal, color = if (trailingHighlight) colors.statusSuccess else colors.textSecondary)
        }
        if (showDivider) {
            HorizontalDivider(color = colors.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(start = 37.dp, end = 16.dp))
        }
    }
}

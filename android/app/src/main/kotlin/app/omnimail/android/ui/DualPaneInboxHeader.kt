package app.omnimail.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale

/**
 * 画板 01.04：折叠屏 / 小平板（>=600dp）双栏统一收件箱顶栏（Logo + 空间标题 + 绿点同步胶囊 + 全局搜索框 + 写邮件主按钮）。
 */
@Composable
internal fun DualPaneInboxHeader(
    workspaceName: String,
    accountCount: Int,
    hasSyncIssue: Boolean,
    onWorkspaceClick: () -> Unit,
    onSearchClick: () -> Unit,
    onComposeClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors
    val pill = RoundedCornerShape(999.dp)
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 14.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(10.dp)
    ) {
        Text(
            text = "统一收件箱 · $workspaceName",
            style = OmniTheme.typography.pageTitle,
            color = colors.textInk,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.clip(RoundedCornerShape(8.dp)).clickable(onClick = onWorkspaceClick).padding(horizontal = 4.dp, vertical = 2.dp)
        )
        Row(
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier
                .clip(pill)
                .background(if (hasSyncIssue) colors.statusWarningBg else colors.statusSuccessBg)
                .border(1.dp, (if (hasSyncIssue) colors.statusWarning else colors.statusSuccess).copy(alpha = 0.3f), pill)
                .padding(horizontal = 9.dp, vertical = 4.dp)
        ) {
            Box(Modifier.size(6.5.dp).clip(CircleShape).background(if (hasSyncIssue) colors.statusWarning else colors.statusSuccess))
            Spacer(Modifier.width(5.dp))
            Text(
                text = if (hasSyncIssue) "同步待检查" else "$accountCount 邮箱同步",
                style = OmniTheme.typography.microTabular,
                color = if (hasSyncIssue) colors.statusWarning else colors.statusSuccess
            )
        }
        Spacer(Modifier.weight(1f))
        Row(
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier
                .widthIn(min = 180.dp, max = 260.dp)
                .height(40.dp)
                .clip(pill)
                .background(colors.bgCard)
                .border(1.dp, colors.borderDefault, pill)
                .clickable(onClick = onSearchClick)
                .padding(horizontal = 14.dp)
        ) {
            Icon(Icons.Rounded.Search, contentDescription = "搜索", tint = colors.textMuted, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(6.dp))
            Text("搜索全局邮件...", style = OmniTheme.typography.captionSummary, color = colors.textMuted)
        }
        Row(
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier
                .height(40.dp)
                .clip(pill)
                .background(colors.brandPrimary)
                .omniClickableScale(0.94f, onClick = onComposeClick)
                .padding(horizontal = 15.dp)
        ) {
            Icon(Icons.Rounded.Edit, contentDescription = "写邮件", tint = colors.brandPrimaryInk, modifier = Modifier.size(15.dp))
            Spacer(Modifier.width(5.dp))
            Text("写邮件", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
        }
    }
}

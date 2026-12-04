package app.omnimail.android.ui.people

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.clickable
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.PeopleChatThread
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 画板 11.04：联系人往来档案与 AI 智能群聊归并底部抽屉。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun ContactDossierSheet(
    thread: PeopleChatThread,
    onDismiss: () -> Unit,
    onCreateGroup: () -> Unit
) {
    val colors = OmniTheme.colors
    val av = parseHexColor(thread.avatarHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = colors.bgCard) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(20.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.size(48.dp).clip(CircleShape).background(av.copy(alpha = 0.16f)), contentAlignment = Alignment.Center) {
                    Text(thread.avatarText, style = OmniTheme.typography.pageTitle, color = av)
                }
                Spacer(Modifier.width(12.dp))
                Column {
                    Text("${thread.title} · 往来档案", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                    Text(thread.primaryEmail, style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
            }
            Text(
                text = "已聚合邮箱身份：${(listOf(thread.primaryEmail) + thread.mergedAliases).joinToString(" / ")}",
                style = OmniTheme.typography.captionSummary,
                color = colors.textBody
            )
            Column(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgAiSurface)
                    .border(1.dp, colors.borderAi, RoundedCornerShape(14.dp)).padding(14.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(6.dp))
                    Text("AI 智能群聊归并建议", style = OmniTheme.typography.subjectEmphasis, color = colors.brandAi)
                }
                Text("检测到与陈默、周予安近 3 日存在多封高频抄送往来，可一键聚合成项目讨论群。", style = OmniTheme.typography.captionSummary, color = colors.textBody)
                Box(
                    modifier = Modifier.fillMaxWidth().height(42.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .background(colors.brandAi).clickable(onClick = onCreateGroup),
                    contentAlignment = Alignment.Center
                ) {
                    Text("一键创建项目讨论群", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
                }
            }
        }
    }
}

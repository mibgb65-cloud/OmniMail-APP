package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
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
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.StarBorder
import app.omnimail.core.designsystem.icon.AttachFile
import app.omnimail.core.designsystem.icon.ContentCopy
import androidx.compose.material.icons.rounded.Star
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 邮件行底部快捷胶囊条：验证码一键复制胶囊、本地附件芯片、标签与星标切换。
 */
@Composable
internal fun MailRowChips(
    message: MailMessage,
    onCopyOtp: (String) -> Unit,
    onStarToggle: () -> Unit
) {
    val colors = OmniTheme.colors
    val hasMetaChips = message.otpSignal != null || message.attachments.isNotEmpty() || message.labels.isNotEmpty()
    Spacer(Modifier.height(if (hasMetaChips) 6.dp else 2.dp))
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Row(
            modifier = Modifier.weight(1f),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(6.dp)
        ) {
            if (!hasMetaChips) {
                Text(
                    text = message.snippet,
                    style = OmniTheme.typography.captionSummary,
                    color = colors.textSecondary,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis
                )
            }
            message.otpSignal?.let { otp ->
                Row(
                    modifier = Modifier
                        .clip(RoundedCornerShape(8.dp))
                        .background(colors.bgSelected)
                        .border(1.dp, colors.borderSelected, RoundedCornerShape(8.dp))
                        .clickable { onCopyOtp(otp.code) }
                        .padding(horizontal = 8.dp, vertical = 3.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(
                        imageVector = Icons.Rounded.ContentCopy,
                        contentDescription = "复制验证码",
                        tint = colors.brandAccent,
                        modifier = Modifier.size(12.dp)
                    )
                    Spacer(Modifier.width(4.dp))
                    Text(
                        text = "复制验证码 ${otp.code}",
                        style = OmniTheme.typography.microTabular,
                        color = colors.brandAccent
                    )
                }
            }
            if (message.attachments.isNotEmpty()) {
                Row(
                    modifier = Modifier
                        .weight(1f, fill = false)
                        .clip(RoundedCornerShape(8.dp))
                        .background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(8.dp))
                        .padding(horizontal = 7.dp, vertical = 3.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(
                        imageVector = Icons.Rounded.AttachFile,
                        contentDescription = "附件",
                        tint = colors.textSecondary,
                        modifier = Modifier.size(12.dp)
                    )
                    Text(
                        text = message.attachments.first().fileName,
                        style = OmniTheme.typography.microTabular,
                        color = colors.textSecondary,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }
            }
            message.labels.take(2).forEach { tag ->
                Text(
                    text = tag,
                    style = OmniTheme.typography.microTabular,
                    color = colors.textSecondary,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier
                        .clip(RoundedCornerShape(6.dp))
                        .background(colors.bgSubtle)
                        .padding(horizontal = 6.dp, vertical = 2.dp)
                )
            }
        }
        Box(
            modifier = Modifier
                .size(width = 36.dp, height = 32.dp)
                .clip(CircleShape)
                .clickable(onClick = onStarToggle),
            contentAlignment = Alignment.Center
        ) {
            Icon(
                imageVector = if (message.isStarred) Icons.Rounded.Star else Icons.Outlined.StarBorder,
                contentDescription = "切换星标",
                tint = if (message.isStarred) colors.statusWarning else colors.textMuted,
                modifier = Modifier.size(20.dp)
            )
        }
    }
}

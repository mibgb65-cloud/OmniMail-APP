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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.designsystem.icon.AutoAwesome
import app.omnimail.core.designsystem.icon.ContentCopy
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 00.02 & 03.01：按需渲染的邮件行底部胶囊条（无芯片时零高度不占空行；含彩色格式标附件芯片、验证码一键复制与 AI 提炼芯片）。
 */
@Composable
internal fun MailRowChips(
    message: MailMessage,
    onCopyOtp: (String) -> Unit
) {
    val showAiChip = message.isUnread && message.aiSummaryBullets.isNotEmpty()
    val hasAnyChip = message.otpSignal != null || message.attachments.isNotEmpty() || showAiChip || message.labels.isNotEmpty()
    if (!hasAnyChip) return

    val colors = OmniTheme.colors
    Spacer(Modifier.height(7.dp))
    Row(
        modifier = Modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        message.otpSignal?.let { otp ->
            val pillShape = RoundedCornerShape(8.dp)
            Row(
                modifier = Modifier
                    .clip(pillShape)
                    .background(colors.bgSelected)
                    .border(1.dp, colors.borderSelected, pillShape)
                    .clickable { onCopyOtp(otp.code) }
                    .padding(horizontal = 8.dp, vertical = 3.5.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.ContentCopy, contentDescription = "复制验证码", tint = colors.brandAccent, modifier = Modifier.size(12.dp))
                Spacer(Modifier.width(4.dp))
                Text("复制验证码 ${otp.code}", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
            }
        }
        if (message.attachments.isNotEmpty()) {
            val first = message.attachments.first()
            val (extLabel, extFg, extBg) = attachmentBadgeStyle(first.fileName, colors.isDark)
            val attShape = RoundedCornerShape(8.dp)
            Row(
                modifier = Modifier
                    .weight(1f, fill = false)
                    .clip(attShape)
                    .background(colors.bgSurface)
                    .border(1.dp, colors.borderDefault, attShape)
                    .padding(horizontal = 6.dp, vertical = 3.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(4.dp))
                        .background(extBg)
                        .padding(horizontal = 4.5.dp, vertical = 1.dp)
                ) {
                    Text(extLabel, fontSize = 9.5.sp, fontWeight = FontWeight.Bold, color = extFg)
                }
                Spacer(Modifier.width(5.dp))
                Text(
                    text = first.fileName,
                    style = OmniTheme.typography.microTabular,
                    color = colors.textBody,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }
        }
        if (showAiChip && message.otpSignal == null) {
            val aiShape = RoundedCornerShape(8.dp)
            Row(
                modifier = Modifier
                    .clip(aiShape)
                    .background(colors.bgAiSurface)
                    .border(1.dp, colors.borderAi, aiShape)
                    .padding(horizontal = 7.dp, vertical = 3.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.AutoAwesome, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(11.5.dp))
                Spacer(Modifier.width(3.5.dp))
                Text("AI 提炼 ${message.aiSummaryBullets.size} 项要点", style = OmniTheme.typography.microTabular, color = colors.brandAi, maxLines = 1)
            }
        } else if (message.attachments.isEmpty()) {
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
    }
}

fun attachmentBadgeStyle(fileName: String, isDark: Boolean): Triple<String, Color, Color> {
    val ext = fileName.substringAfterLast('.', "").uppercase().take(4).ifBlank { "FILE" }
    return when (ext) {
        "PDF" -> Triple("PDF", if (isDark) Color(0xFFFCA5A5) else Color(0xFFDC2626), if (isDark) Color(0xFF451A1A) else Color(0xFFFEE2E2))
        "XLS", "XLSX", "CSV" -> Triple("XLS", if (isDark) Color(0xFF86EFAC) else Color(0xFF15803D), if (isDark) Color(0xFF143524) else Color(0xFFDCFCE7))
        "PNG", "JPG", "JPEG", "WEBP" -> Triple("IMG", if (isDark) Color(0xFFC4B5FD) else Color(0xFF7C3AED), if (isDark) Color(0xFF2E1F47) else Color(0xFFEDE9FE))
        "ZIP", "RAR", "7Z" -> Triple("ZIP", if (isDark) Color(0xFFFCD34D) else Color(0xFFB45309), if (isDark) Color(0xFF3B2A12) else Color(0xFFFEF3C7))
        else -> Triple(ext, if (isDark) Color(0xFF93C5FD) else Color(0xFF2563EB), if (isDark) Color(0xFF1B2B48) else Color(0xFFDBEAFE))
    }
}

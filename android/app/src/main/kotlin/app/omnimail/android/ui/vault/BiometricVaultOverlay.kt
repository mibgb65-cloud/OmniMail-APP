package app.omnimail.android.ui.vault

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Fingerprint
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.SwapHoriz
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.omnimail.core.designsystem.component.OmniLogoTile
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 01.03：原生感生物识别安全锁遮罩（BiometricVaultOverlay），保护私密工作空间与已锁定会话。
 */
@Composable
fun BiometricVaultOverlay(
    workspaceName: String,
    onUnlockSuccess: () -> Unit,
    onSwitchPublicWorkspace: (() -> Unit)? = null,
    modifier: Modifier = Modifier
) {
    val colors = OmniTheme.colors

    Box(
        modifier = modifier
            .fillMaxSize()
            .background(colors.bgCanvas)
            .systemBarsPadding()
            .padding(horizontal = 24.dp),
        contentAlignment = Alignment.Center
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(OmniTheme.radius.sheet))
                .background(colors.bgCard)
                .border(1.dp, colors.borderDefault, RoundedCornerShape(OmniTheme.radius.sheet))
                .padding(horizontal = 24.dp, vertical = 32.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            OmniLogoTile(size = 54.dp)
            Spacer(Modifier.height(16.dp))
            Row(
                verticalAlignment = Alignment.CenterVertically,
                modifier = Modifier
                    .clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.bgAiSurface)
                    .border(1.dp, colors.borderAi, RoundedCornerShape(OmniTheme.radius.pill))
                    .padding(horizontal = 10.dp, vertical = 4.dp)
            ) {
                Icon(Icons.Rounded.Lock, contentDescription = null, tint = colors.brandAi, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text("Android Keystore 硬件隔离保护中", style = OmniTheme.typography.microTabular, color = colors.brandAi)
            }
            Spacer(Modifier.height(14.dp))
            Text(
                text = "$workspaceName 已锁定",
                style = OmniTheme.typography.pageTitle,
                color = colors.textInk,
                textAlign = TextAlign.Center
            )
            Spacer(Modifier.height(8.dp))
            Text(
                text = "当前空间的 SQLite 邮件索引与附件预览已在内存脱敏冻结。请验证指纹或面容解锁工作台。",
                style = OmniTheme.typography.bodyReading,
                color = colors.textSecondary,
                textAlign = TextAlign.Center
            )
            Spacer(Modifier.height(26.dp))
            Box(
                modifier = Modifier
                    .size(76.dp)
                    .clip(CircleShape)
                    .background(colors.bgSelected)
                    .border(1.5.dp, colors.brandAccent, CircleShape)
                    .clickable(onClick = onUnlockSuccess),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Rounded.Fingerprint,
                    contentDescription = "点击验证指纹解锁",
                    tint = colors.brandAccent,
                    modifier = Modifier.size(42.dp)
                )
            }
            Spacer(Modifier.height(18.dp))
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(50.dp)
                    .clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandPrimary)
                    .clickable(onClick = onUnlockSuccess),
                contentAlignment = Alignment.Center
            ) {
                Text("验证指纹 / 面容立即解锁", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
            if (onSwitchPublicWorkspace != null) {
                Spacer(Modifier.height(10.dp))
                Row(
                    modifier = Modifier
                        .clip(RoundedCornerShape(OmniTheme.radius.pill))
                        .clickable(onClick = onSwitchPublicWorkspace)
                        .padding(horizontal = 12.dp, vertical = 8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.Center
                ) {
                    Icon(Icons.Rounded.SwapHoriz, contentDescription = null, tint = colors.textSecondary, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("切回默认工作空间", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
            }
        }
    }
}

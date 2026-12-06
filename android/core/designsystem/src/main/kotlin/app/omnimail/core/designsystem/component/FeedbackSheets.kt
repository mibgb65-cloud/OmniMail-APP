package app.omnimail.core.designsystem.component

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.DeleteForever
import app.omnimail.core.designsystem.icon.SyncProblem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.designsystem.theme.OmniTheme

/**
 * 画板 09.04：局部账号同步受阻与授权码修复底部浮层。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SyncDegradedSheet(
    account: MailAccount,
    onRepairSubmit: (newSecret: String) -> Unit,
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    var secretInput by remember(account.id) { mutableStateOf("app-pass-repaired-2026") }
    val sheetShape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    val pillShape = RoundedCornerShape(OmniTheme.radius.pill)

    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = colors.bgCard, shape = sheetShape) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier.size(40.dp).clip(RoundedCornerShape(12.dp)).background(colors.statusWarningBg),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(Icons.Rounded.SyncProblem, contentDescription = null, tint = colors.statusWarning)
                }
                Spacer(Modifier.width(12.dp))
                Column {
                    Text("局部账号凭据待修复", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                    Text("${account.displayName} · ${account.email}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
            }
            Spacer(Modifier.height(12.dp))
            Text(
                text = "诊断说明：${account.statusNote}。更新至少 6 位有效授权码后将写入 Android Keystore 硬件凭据盒并自动补齐队列。",
                style = OmniTheme.typography.captionSummary,
                color = colors.textBody
            )
            Spacer(Modifier.height(12.dp))
            Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSubtle).border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp))) {
                OmniInlineInputRow(
                    label = "新授权码 / 密码",
                    value = secretInput,
                    onValueChange = { secretInput = it },
                    placeholder = "至少 6 位有效凭据",
                    isPassword = true,
                    showDivider = false
                )
            }
            Spacer(Modifier.height(16.dp))
            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Box(
                    modifier = Modifier.weight(1f).height(48.dp).clip(pillShape).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, pillShape).clickable(onClick = onDismiss),
                    contentAlignment = Alignment.Center
                ) {
                    Text("稍后处理", style = OmniTheme.typography.subjectEmphasis, color = colors.textBody)
                }
                Box(
                    modifier = Modifier.weight(1f).height(48.dp).clip(pillShape).background(colors.brandPrimary)
                        .clickable { onRepairSubmit(secretInput.trim()) },
                    contentAlignment = Alignment.Center
                ) {
                    Text("更新并恢复同步", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                }
            }
            Spacer(Modifier.height(12.dp))
        }
    }
}

/**
 * 画板 09.05：清理缓存 / 移除账号等高危操作二次确认底部浮层。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun DestructiveConfirmSheet(
    title: String,
    description: String,
    confirmLabel: String,
    onConfirm: () -> Unit,
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    val sheetShape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    val pillShape = RoundedCornerShape(OmniTheme.radius.pill)

    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = colors.bgCard, shape = sheetShape) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier.size(40.dp).clip(RoundedCornerShape(12.dp)).background(colors.statusDangerBg),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(Icons.Rounded.DeleteForever, contentDescription = null, tint = colors.statusDanger)
                }
                Spacer(Modifier.width(12.dp))
                Text(title, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
            }
            Spacer(Modifier.height(10.dp))
            Text(description, style = OmniTheme.typography.bodyReading, color = colors.textBody)
            Spacer(Modifier.height(18.dp))
            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Box(
                    modifier = Modifier.weight(1f).height(48.dp).clip(pillShape).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, pillShape).clickable(onClick = onDismiss),
                    contentAlignment = Alignment.Center
                ) {
                    Text("取消", style = OmniTheme.typography.subjectEmphasis, color = colors.textBody)
                }
                Box(
                    modifier = Modifier.weight(1f).height(48.dp).clip(pillShape).background(colors.statusDanger)
                        .clickable { onConfirm(); onDismiss() },
                    contentAlignment = Alignment.Center
                ) {
                    Text(confirmLabel, style = OmniTheme.typography.subjectEmphasis, color = Color.White)
                }
            }
            Spacer(Modifier.height(12.dp))
        }
    }
}

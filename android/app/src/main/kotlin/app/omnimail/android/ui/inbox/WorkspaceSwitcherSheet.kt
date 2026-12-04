package app.omnimail.android.ui.inbox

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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.WarningAmber
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.designsystem.component.ProviderBrandBadge
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.parseHexColor

/**
 * 画板 03.03：工作空间与多账号切换底部抽屉（支持切换物理隔离空间、添加新账号、修复异常账号）。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WorkspaceSwitcherSheet(
    workspaces: List<WorkspaceProfile>,
    activeWorkspaceId: String,
    accounts: List<MailAccount>,
    onSelectWorkspace: (String) -> Unit,
    onCreatePrivateWorkspace: () -> Unit,
    onAddAccount: () -> Unit,
    onRepairAccount: (MailAccount) -> Unit,
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = colors.bgCard,
        shape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .navigationBarsPadding()
                .padding(horizontal = 20.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                Text("本地隔离空间与邮箱账号", style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                Text(
                    text = "+ 新建私密空间",
                    style = OmniTheme.typography.microTabular,
                    color = colors.brandAi,
                    modifier = Modifier
                        .clip(RoundedCornerShape(8.dp))
                        .background(colors.bgAiSurface)
                        .clickable(onClick = onCreatePrivateWorkspace)
                        .padding(horizontal = 8.dp, vertical = 5.dp)
                )
            }
            workspaces.forEach { ws ->
                val selected = ws.id == activeWorkspaceId
                val accent = parseHexColor(ws.accentHex, colors.brandAccent, ensureReadableOnDark = colors.isDark)
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clip(RoundedCornerShape(14.dp))
                        .background(if (selected) colors.bgSelected else colors.bgSurface)
                        .border(1.dp, if (selected) colors.borderSelected else colors.borderDefault, RoundedCornerShape(14.dp))
                        .clickable { onSelectWorkspace(ws.id) }
                        .padding(12.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Box(
                        modifier = Modifier.size(36.dp).clip(CircleShape).background(accent.copy(alpha = 0.18f)),
                        contentAlignment = Alignment.Center
                    ) {
                        Text(ws.name.take(1), style = OmniTheme.typography.senderUnread, color = accent)
                    }
                    Spacer(Modifier.width(10.dp))
                    Column(modifier = Modifier.weight(1f)) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text(ws.name, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                            if (ws.isPrivateVault) {
                                Spacer(Modifier.width(4.dp))
                                Icon(Icons.Rounded.Lock, contentDescription = "安全锁保护", tint = colors.brandAi, modifier = Modifier.size(13.dp))
                            }
                        }
                        Text("${ws.subtitle} · 缓存 ${ws.localCacheMegabytes}MB", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                    }
                    if (selected) {
                        Icon(Icons.Rounded.CheckCircle, contentDescription = "当前空间", tint = colors.brandAccent, modifier = Modifier.size(20.dp))
                    } else if (ws.unreadCount > 0) {
                        Text("${ws.unreadCount}", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                    }
                }
            }

            HorizontalDivider(color = colors.borderDefault)
            Text("当前空间已接入邮箱（${accounts.size}）", style = OmniTheme.typography.microTabular, color = colors.textMuted)
            accounts.forEach { acc ->
                val degraded = acc.syncState == SyncHealthState.DEGRADED || acc.syncState == SyncHealthState.AUTH_EXPIRED
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .clip(RoundedCornerShape(12.dp))
                        .background(if (degraded) colors.statusWarningBg else colors.bgSurface)
                        .clickable { if (degraded) onRepairAccount(acc) }
                        .padding(horizontal = 12.dp, vertical = 9.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    ProviderBrandBadge(acc.provider, size = 26.dp)
                    Spacer(Modifier.width(10.dp))
                    Column(modifier = Modifier.weight(1f)) {
                        Text("${acc.displayName} · ${acc.email}", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                        Text(acc.statusNote, style = OmniTheme.typography.captionSummary, color = if (degraded) colors.statusWarning else colors.textSecondary)
                    }
                    if (degraded) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.WarningAmber, contentDescription = null, tint = colors.statusWarning, modifier = Modifier.size(15.dp))
                            Spacer(Modifier.width(3.dp))
                            Text("修复", style = OmniTheme.typography.microTabular, color = colors.statusWarning)
                        }
                    }
                }
            }
            Spacer(Modifier.height(2.dp))
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .height(48.dp)
                    .clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(colors.brandPrimary)
                    .clickable(onClick = onAddAccount),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.Center
            ) {
                Icon(Icons.Rounded.Add, contentDescription = null, tint = colors.brandPrimaryInk, modifier = Modifier.size(18.dp))
                Spacer(Modifier.width(6.dp))
                Text("＋ 添加邮箱账号", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
            }
            Spacer(Modifier.height(10.dp))
        }
    }
}

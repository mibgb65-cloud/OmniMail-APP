package app.omnimail.android.ui.settings

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.android.ui.onboarding.AccountProxyConfigSheet
import app.omnimail.android.ui.onboarding.WorkspaceDefaultProxyCard
import app.omnimail.android.ui.state.OmniSessionUiState
import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.icon.Layers
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 08.03 / 08.04：账户与隔离空间（双列空间卡片 + 品牌徽标账户卡 + 代理胶囊）与通用外观子页。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AccountsAndSpacesSubpage(
    state: OmniSessionUiState,
    bundle: OmniMailRepositoryBundle,
    onSwitchSpace: (String) -> Unit,
    onOpenOnboarding: () -> Unit,
    onRepairAccount: (MailAccount) -> Unit,
    onNotify: (String) -> Unit
) {
    val c = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val hasDemo = state.accounts.any { it.email.endsWith("@omnimail.dev", true) || it.id.startsWith("acc-") }
    var proxyTarget by remember { mutableStateOf<MailAccount?>(null) }
    var manageTarget by remember { mutableStateOf<MailAccount?>(null) }

    OmniSectionCaption(
        title = "本地物理隔离空间",
        trailingLabel = if (hasDemo) "清空演示数据" else null,
        onTrailingClick = if (hasDemo) ({ scope.launch { val n = bundle.settingsSecurity.clearDemoSeedData(); onNotify("已移除 $n 个内置演示账号及样板邮件") } }) else null
    )
    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        state.workspaces.forEach { ws ->
            val sel = ws.id == state.activeWorkspaceId
            val shape = RoundedCornerShape(18.dp)
            Column(
                modifier = Modifier.weight(1f).shadow(if (c.isDark) 0.dp else 1.5.dp, shape, clip = false)
                    .clip(shape).background(if (sel) c.bgSelected else c.bgCard)
                    .border(if (sel) 1.5.dp else 1.dp, if (sel) c.brandAccent else c.borderDefault, shape)
                    .clickable { onSwitchSpace(ws.id) }.padding(13.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Box(Modifier.size(34.dp).clip(RoundedCornerShape(10.dp)).background(if (sel) c.brandAccent else c.bgSubtle), contentAlignment = Alignment.Center) {
                        Icon(if (ws.isPrivateVault) Icons.Rounded.Lock else Icons.Rounded.Layers, null, tint = if (sel) Color.White else c.textSecondary, modifier = Modifier.size(17.dp))
                    }
                    Spacer(Modifier.weight(1f))
                    if (sel) {
                        Box(Modifier.size(20.dp).clip(CircleShape).background(c.brandAccent), contentAlignment = Alignment.Center) {
                            Icon(Icons.Rounded.Check, null, tint = Color.White, modifier = Modifier.size(13.dp))
                        }
                    } else if (ws.isPrivateVault) {
                        Text("独立锁", fontSize = 10.5.sp, fontWeight = FontWeight.SemiBold, color = c.textSecondary, modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(c.bgSubtle).padding(horizontal = 7.dp, vertical = 2.dp))
                    }
                }
                Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    Text(ws.name, fontSize = 15.sp, fontWeight = FontWeight.Bold, color = c.textInk, maxLines = 1)
                    Text(if (sel) "当前激活 · ${state.accounts.size} 个邮箱" else ws.subtitle, fontSize = 11.5.sp, color = if (sel) c.brandAccent else c.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
    Text("不同空间使用独立 SQLite 密钥与沙盒目录，索引与通知互不串通。", fontSize = 11.5.sp, color = c.textSecondary, modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp))

    OmniSectionCaption("当前空间已接入账户 (${state.accounts.size})", trailingLabel = "+ 接入新账户", onTrailingClick = onOpenOnboarding)
    OmniGroupedCard {
        if (state.accounts.isEmpty()) {
            Text("当前隔离空间暂未绑定邮箱，点击右上角「+ 添加」完成接入。", fontSize = 13.sp, color = c.textSecondary, modifier = Modifier.padding(16.dp))
        } else {
            state.accounts.forEachIndexed { idx, acc ->
                val (pillBg, pillFg) = when (acc.proxyRouteMode) {
                    AccountProxyRouteMode.DEDICATED -> (if (c.isDark) Color(0xFF0E2E22) else Color(0xFFECFDF5)) to c.statusSuccess
                    AccountProxyRouteMode.FORCE_DIRECT -> c.bgSelected to c.brandAccent
                    AccountProxyRouteMode.FOLLOW_WORKSPACE -> c.bgSubtle to c.textSecondary
                }
                Row(Modifier.fillMaxWidth().clickable { manageTarget = acc }.padding(horizontal = 14.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                    ProviderBrandTile(provider = acc.provider, size = 34.dp, cornerRadius = 10.dp)
                    Spacer(Modifier.width(11.dp))
                    Column(Modifier.weight(1f)) {
                        Text(acc.email, fontSize = 14.sp, fontWeight = FontWeight.Bold, color = c.textInk, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        Text(acc.statusNote, fontSize = 12.sp, color = c.textSecondary, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                    Spacer(Modifier.width(6.dp))
                    Text(
                        text = acc.proxyRouteMode.displayLabel(), fontSize = 10.5.sp, fontWeight = FontWeight.SemiBold, color = pillFg,
                        modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(pillBg).clickable { proxyTarget = acc }.padding(horizontal = 8.dp, vertical = 3.dp)
                    )
                    Spacer(Modifier.width(6.dp))
                    val hasIssue = acc.syncState == SyncHealthState.DEGRADED || acc.syncState == SyncHealthState.AUTH_EXPIRED
                    Box(Modifier.size(7.dp).clip(CircleShape).background(if (hasIssue) c.statusWarning else c.statusSuccess))
                    Spacer(Modifier.width(4.dp))
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = c.textMuted, modifier = Modifier.size(17.dp))
                }
                if (idx < state.accounts.lastIndex) HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(start = 59.dp, end = 14.dp))
            }
        }
    }

    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("空间默认网络路由与防泄漏", trailingLabel = "外链图片受控转发")
    WorkspaceDefaultProxyCard(state.settings.workspaceProxyMode, bundle, onNotify)

    proxyTarget?.let { target ->
        AccountProxyConfigSheet(target, bundle.workspaceAccounts, onDismiss = { proxyTarget = null }, onSaved = onNotify)
    }
    manageTarget?.let { acc ->
        ModalBottomSheet(onDismissRequest = { manageTarget = null }, containerColor = c.bgCard) {
            Column(Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text("${acc.displayName} · ${acc.email}", fontSize = 15.sp, fontWeight = FontWeight.Bold, color = c.textInk)
                listOf<Triple<String, Color, () -> Unit>>(
                    Triple("配置账户独立网络代理（${acc.proxyRouteMode.displayLabel()}）", c.brandAccent) { manageTarget = null; proxyTarget = acc },
                    Triple("重新授权或修复 IMAP / SMTP 连接凭据", c.textInk) { manageTarget = null; onRepairAccount(acc) },
                    Triple("从当前工作空间移除此邮箱账户", c.statusDanger) {
                        manageTarget = null
                        scope.launch { runCatching { bundle.workspaceAccounts.removeAccount(acc.id) }.onSuccess { onNotify("已移除账户 ${acc.email}") }.onFailure { onNotify(it.message ?: "移除失败") } }
                        Unit
                    }
                ).forEach { (label, tint, act) ->
                    Box(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(c.bgSubtle).clickable(onClick = act).padding(horizontal = 16.dp, vertical = 13.dp)) {
                        Text(label, fontSize = 14.sp, fontWeight = FontWeight.SemiBold, color = tint)
                    }
                }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}

@Composable
internal fun AppearanceSubpage(state: OmniSessionUiState, bundle: OmniMailRepositoryBundle) {
    val c = OmniTheme.colors
    val scope = rememberCoroutineScope()
    OmniSectionCaption("主题外观模式（实时切换 44 项令牌）")
    OmniGroupedCard {
        Box(Modifier.padding(14.dp)) {
            OmniSegmentedTrack(listOf(ThemeMode.SYSTEM to "跟随系统", ThemeMode.LIGHT to "浅色模式", ThemeMode.DARK to "深色模式"), state.settings.themeMode) { mode ->
                scope.launch { bundle.settingsSecurity.updateThemeMode(mode) }
            }
        }
    }
    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("高刷新率与 LTPO 帧率策略", trailingLabel = state.displayRateSummary)
    OmniGroupedCard {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            OmniSegmentedTrack(listOf(RefreshRatePolicy.ADAPTIVE_LTPO to "LTPO 自适应", RefreshRatePolicy.HIGH_MAX to "峰值高刷", RefreshRatePolicy.STANDARD_60 to "标准 60Hz"), state.settings.refreshRatePolicy) { p ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(refreshRatePolicy = p) } }
            }
            Text("滑动与转场跑满屏幕峰值帧率，阅读静止自动降频省电。", fontSize = 12.sp, color = c.textSecondary)
        }
    }
    Spacer(Modifier.height(14.dp))
    OmniSectionCaption("默认收件视图")
    OmniGroupedCard {
        Box(Modifier.padding(14.dp)) {
            OmniSegmentedTrack(listOf(DefaultInboxView.UNIFIED to "统一收件箱", DefaultInboxView.PEOPLE_CHAT to "对话收件箱"), state.settings.defaultInboxView) { v ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(defaultInboxView = v) } }
            }
        }
    }
}

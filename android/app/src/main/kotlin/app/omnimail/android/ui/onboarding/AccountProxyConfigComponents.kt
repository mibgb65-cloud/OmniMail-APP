package app.omnimail.android.ui.onboarding

import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Info
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.designsystem.component.*
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 02.03 / 08.03 / 08.11：账户级三态独立网络代理抽屉与空间默认网络路由卡片。
 */
@Composable
internal fun AccountProxySelectorCard(
    proxy: AccountProxySettings,
    onChange: (AccountProxySettings) -> Unit
) {
    val c = OmniTheme.colors
    val isSocks = proxy.proxyAddress.isBlank() || proxy.proxyAddress.startsWith("socks", ignoreCase = true)
    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
        OmniSegmentedTrack(
            options = AccountProxyRouteMode.entries.map { it to it.displayLabel() },
            selected = proxy.mode,
            accentSelectedText = true
        ) { mode -> onChange(proxy.copy(mode = mode)) }

        Row(
            modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(13.dp)).background(c.bgSelected)
                .border(1.dp, c.brandAccent.copy(alpha = 0.26f), RoundedCornerShape(13.dp)).padding(11.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(Icons.Rounded.Info, contentDescription = null, tint = c.brandAccent, modifier = Modifier.size(16.dp))
            Spacer(Modifier.width(8.dp))
            Text(
                text = "Fail-Closed 防泄漏：专用代理不可达时严格阻断 IMAP / SMTP / OAuth 与外链图直连，本地缓存保持离线可读。",
                fontSize = 11.5.sp, lineHeight = 16.5.sp, color = c.brandAccent
            )
        }

        if (proxy.mode == AccountProxyRouteMode.DEDICATED) {
            val shape = RoundedCornerShape(16.dp)
            Column(Modifier.fillMaxWidth().clip(shape).background(c.bgCard).border(1.dp, c.borderDefault, shape)) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text("隧道协议", fontSize = 13.5.sp, fontWeight = FontWeight.Medium, color = c.textSecondary)
                    Spacer(Modifier.weight(1f))
                    Row(Modifier.clip(RoundedCornerShape(9.dp)).background(c.bgSubtle).padding(2.dp), horizontalArrangement = Arrangement.spacedBy(2.dp)) {
                        listOf(false to "HTTP CONNECT", true to "SOCKS5 远端DNS").forEach { (socks, label) ->
                            val active = isSocks == socks
                            Box(
                                modifier = Modifier.clip(RoundedCornerShape(7.dp))
                                    .background(if (active) c.bgCard else c.bgSubtle)
                                    .clickable {
                                        val stripped = proxy.proxyAddress.substringAfter("://", missingDelimiterValue = proxy.proxyAddress.ifBlank { "127.0.0.1:10808" })
                                        val prefix = if (socks) "socks5://" else "http://"
                                        onChange(proxy.copy(proxyAddress = prefix + stripped))
                                    }.padding(horizontal = 9.dp, vertical = 5.dp)
                            ) {
                                Text(label, fontSize = 11.sp, fontWeight = if (active) FontWeight.Bold else FontWeight.Medium, color = if (active) c.textInk else c.textSecondary)
                            }
                        }
                    }
                }
                HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 14.dp))
                OmniInlineInputRow("代理地址", proxy.proxyAddress, { onChange(proxy.copy(proxyAddress = it)) }, placeholder = "socks5://127.0.0.1:10808")
                OmniInlineInputRow("认证账号（可选）", proxy.proxyUsername, { onChange(proxy.copy(proxyUsername = it)) }, placeholder = "留空则匿名连接")
                OmniInlineInputRow(
                    label = "认证密码",
                    value = proxy.proxyPassword,
                    onValueChange = { onChange(proxy.copy(proxyPassword = it)) },
                    placeholder = if (proxy.hasStoredPassword && proxy.proxyPassword.isEmpty()) "已存入 Keystore 信封密钥" else "可选加密存储",
                    isPassword = true,
                    showDivider = false
                )
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AccountProxyConfigSheet(
    account: MailAccount,
    repository: WorkspaceAccountRepository,
    onDismiss: () -> Unit,
    onSaved: (String) -> Unit
) {
    val c = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var draft by remember(account.id) { mutableStateOf(AccountProxySettings(mode = account.proxyRouteMode)) }
    LaunchedEffect(account.id) {
        runCatching { repository.getAccountProxySettings(account.id) }.onSuccess { draft = it }
    }
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = c.bgCanvas) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 6.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text("取消", fontSize = 14.sp, color = c.textSecondary, modifier = Modifier.clickable(onClick = onDismiss).padding(4.dp))
                Spacer(Modifier.weight(1f))
                Text("账户网络路由策略", fontSize = 16.sp, fontWeight = FontWeight.Bold, color = c.textInk)
                Spacer(Modifier.weight(1f))
                Box(
                    modifier = Modifier.clip(RoundedCornerShape(999.dp)).background(c.brandPrimary)
                        .clickable {
                            scope.launch {
                                runCatching { repository.updateAccountProxySettings(account.id, draft) }
                                    .onSuccess { onSaved("已更新 ${account.displayName} 的网络路由（${draft.mode.displayLabel()}）"); onDismiss() }
                                    .onFailure { onSaved(it.message ?: "代理地址格式无效，请使用 http:// 或 socks5://主机:端口") }
                            }
                        }.padding(horizontal = 13.dp, vertical = 6.dp)
                ) { Text("保存", fontSize = 12.5.sp, fontWeight = FontWeight.Bold, color = c.brandPrimaryInk) }
            }
            AccountProxySelectorCard(proxy = draft, onChange = { draft = it })
            Text("外链媒体隐私守卫", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.textSecondary, modifier = Modifier.padding(horizontal = 4.dp))
            val shape = RoundedCornerShape(16.dp)
            Column(Modifier.fillMaxWidth().clip(shape).background(c.bgCard).border(1.dp, c.borderDefault, shape)) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 12.dp), horizontalArrangement = Arrangement.SpaceBetween) {
                    Text("放行远程图片时强制走本账户代理", fontSize = 13.5.sp, color = c.textInk)
                    Text("始终开启", fontSize = 12.sp, fontWeight = FontWeight.SemiBold, color = c.statusSuccess)
                }
                HorizontalDivider(color = c.borderDefault.copy(alpha = 0.65f), modifier = Modifier.padding(horizontal = 14.dp))
                Row(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 12.dp), horizontalArrangement = Arrangement.SpaceBetween) {
                    Text("剥离 Cookie / Referer 并拦截 SVG 脚本图", fontSize = 13.5.sp, color = c.textInk)
                    Text("沙盒保护中", fontSize = 12.sp, color = c.textSecondary)
                }
            }
            Spacer(Modifier.height(8.dp))
        }
    }
}

@Composable
internal fun WorkspaceDefaultProxyCard(currentMode: ProxyMode, bundle: OmniMailRepositoryBundle, onNotify: (String) -> Unit) {
    val c = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var addr by remember { mutableStateOf("") }; var user by remember { mutableStateOf("") }; var pass by remember { mutableStateOf("") }
    var hasPass by remember { mutableStateOf(false) }
    LaunchedEffect(currentMode) {
        addr = bundle.settingsSecurity.readConfigValue("proxy.address")
        user = bundle.settingsSecurity.readConfigValue("proxy.user")
        hasPass = bundle.settingsSecurity.hasEncryptedSecret("proxy.pass")
    }
    OmniGroupedCard {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            OmniSegmentedTrack(listOf(ProxyMode.SYSTEM to "跟随系统", ProxyMode.CUSTOM to "空间代理", ProxyMode.DIRECT to "强制直连"), currentMode) { m ->
                scope.launch { bundle.settingsSecurity.updateSettings { it.copy(workspaceProxyMode = m) } }
            }
            if (currentMode == ProxyMode.CUSTOM) {
                OmniInlineInputRow("空间代理", addr, { addr = it }, placeholder = "socks5://127.0.0.1:1080")
                OmniInlineInputRow("账号（可选）", user, { user = it }, placeholder = "留空则匿名")
                OmniInlineInputRow("密码", pass, { pass = it }, placeholder = if (hasPass && pass.isEmpty()) "已存入 Keystore" else "可选", isPassword = true, showDivider = false)
                Box(Modifier.fillMaxWidth().height(40.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable {
                    scope.launch {
                        runCatching {
                            bundle.settingsSecurity.putEncryptedSecret("proxy.address", addr.trim())
                            bundle.settingsSecurity.putEncryptedSecret("proxy.user", user.trim())
                            if (pass.isNotEmpty()) bundle.settingsSecurity.putEncryptedSecret("proxy.pass", pass)
                            hasPass = bundle.settingsSecurity.hasEncryptedSecret("proxy.pass"); pass = ""
                        }.onSuccess { onNotify("空间默认代理已加密保存") }.onFailure { onNotify(it.message ?: "空间代理格式无效") }
                    }
                }, contentAlignment = Alignment.Center) { Text("保存空间默认代理", fontSize = 13.sp, fontWeight = FontWeight.SemiBold, color = c.brandPrimaryInk) }
            }
        }
    }
}

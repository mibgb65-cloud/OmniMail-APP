package app.omnimail.android.ui.onboarding

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 02.03 & 08.03 对齐桌面端 #64：账户级三态独立网络代理（跟随空间 / 专用代理 / 强制直连）与空间默认代理卡片。
 */
@Composable
internal fun AccountProxySelectorCard(
    proxy: AccountProxySettings,
    onChange: (AccountProxySettings) -> Unit
) {
    val c = OmniTheme.colors
    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(c.bgSurface)
            .border(1.dp, c.borderDefault, RoundedCornerShape(12.dp)).padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Text("网络路由与防泄漏策略（专用代理不可达时严格阻断直连）", style = OmniTheme.typography.microTabular, color = c.brandAccent)
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            AccountProxyRouteMode.entries.forEach { mode ->
                val active = proxy.mode == mode
                Box(
                    modifier = Modifier.weight(1f).height(40.dp).clip(RoundedCornerShape(10.dp))
                        .background(if (active) c.brandPrimary else c.bgCard)
                        .border(1.dp, if (active) c.brandPrimary else c.borderDefault, RoundedCornerShape(10.dp))
                        .clickable { onChange(proxy.copy(mode = mode)) },
                    contentAlignment = Alignment.Center
                ) {
                    Text(mode.displayLabel(), style = OmniTheme.typography.microTabular, color = if (active) c.brandPrimaryInk else c.textInk)
                }
            }
        }
        if (proxy.mode == AccountProxyRouteMode.DEDICATED) {
            OutlinedTextField(
                value = proxy.proxyAddress,
                onValueChange = { onChange(proxy.copy(proxyAddress = it)) },
                label = { Text("专用代理地址（http:// 或 socks5://）") },
                placeholder = { Text("socks5://127.0.0.1:1080 或 http://127.0.0.1:7890") },
                singleLine = true,
                modifier = Modifier.fillMaxWidth()
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = proxy.proxyUsername,
                    onValueChange = { onChange(proxy.copy(proxyUsername = it)) },
                    label = { Text("代理账号（可选）") },
                    singleLine = true,
                    modifier = Modifier.weight(1f)
                )
                OutlinedTextField(
                    value = proxy.proxyPassword,
                    onValueChange = { onChange(proxy.copy(proxyPassword = it)) },
                    label = { Text(if (proxy.hasStoredPassword && proxy.proxyPassword.isEmpty()) "密码已加密保存" else "代理密码（加密）") },
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    modifier = Modifier.weight(1f)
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
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = c.bgCard) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Text("账户网络与独立代理 · ${account.displayName}", style = OmniTheme.typography.sectionTitle, color = c.textInk)
            Text(
                "${account.email} · 放行远程外链图片时同步受此代理路由保护，避免直连暴露本机 IP",
                style = OmniTheme.typography.captionSummary,
                color = c.textSecondary
            )
            AccountProxySelectorCard(proxy = draft, onChange = { draft = it })
            Box(
                modifier = Modifier.fillMaxWidth().height(48.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                    .background(c.brandPrimary).clickable {
                        scope.launch {
                            runCatching { repository.updateAccountProxySettings(account.id, draft) }
                                .onSuccess { onSaved("已更新 ${account.displayName} 的网络路由（${draft.mode.displayLabel()}）"); onDismiss() }
                                .onFailure { onSaved(it.message ?: "代理地址格式无效，请使用 http:// 或 socks5://主机:端口") }
                        }
                    },
                contentAlignment = Alignment.Center
            ) {
                Text("加密保存账户代理策略", style = OmniTheme.typography.subjectEmphasis, color = c.brandPrimaryInk)
            }
            Spacer(Modifier.height(6.dp))
        }
    }
}

@Composable
internal fun WorkspaceDefaultProxyCard(
    currentMode: ProxyMode,
    bundle: OmniMailRepositoryBundle,
    onNotify: (String) -> Unit
) {
    val c = OmniTheme.colors
    val scope = rememberCoroutineScope()
    var addr by remember { mutableStateOf("") }
    var user by remember { mutableStateOf("") }
    var pass by remember { mutableStateOf("") }
    var hasPass by remember { mutableStateOf(false) }

    LaunchedEffect(currentMode) {
        addr = bundle.settingsSecurity.readConfigValue("proxy.address")
        user = bundle.settingsSecurity.readConfigValue("proxy.user")
        hasPass = bundle.settingsSecurity.hasEncryptedSecret("proxy.pass")
    }

    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(c.bgSurface)
            .border(1.dp, c.borderDefault, RoundedCornerShape(12.dp)).padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Text("空间默认网络路由（供「跟随空间」账户继承）", style = OmniTheme.typography.subjectEmphasis, color = c.textInk)
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            listOf(ProxyMode.SYSTEM to "跟随系统", ProxyMode.CUSTOM to "空间代理", ProxyMode.DIRECT to "强制直连").forEach { (m, label) ->
                val active = currentMode == m
                Box(
                    Modifier.weight(1f).height(40.dp).clip(RoundedCornerShape(10.dp))
                        .background(if (active) c.brandPrimary else c.bgCard)
                        .border(1.dp, if (active) c.brandPrimary else c.borderDefault, RoundedCornerShape(10.dp))
                        .clickable { scope.launch { bundle.settingsSecurity.updateSettings { it.copy(workspaceProxyMode = m) } } },
                    contentAlignment = Alignment.Center
                ) { Text(label, style = OmniTheme.typography.microTabular, color = if (active) c.brandPrimaryInk else c.textInk) }
            }
        }
        if (currentMode == ProxyMode.CUSTOM) {
            OutlinedTextField(addr, { addr = it }, label = { Text("空间代理地址（http:// 或 socks5://）") }, singleLine = true, modifier = Modifier.fillMaxWidth())
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(user, { user = it }, label = { Text("账号（可选）") }, singleLine = true, modifier = Modifier.weight(1f))
                OutlinedTextField(pass, { pass = it }, label = { Text(if (hasPass && pass.isEmpty()) "密码已保存" else "密码（可选）") }, singleLine = true, visualTransformation = PasswordVisualTransformation(), modifier = Modifier.weight(1f))
            }
            Box(
                Modifier.fillMaxWidth().height(42.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(c.brandPrimary).clickable {
                    scope.launch {
                        runCatching {
                            bundle.settingsSecurity.putEncryptedSecret("proxy.address", addr.trim())
                            bundle.settingsSecurity.putEncryptedSecret("proxy.user", user.trim())
                            if (pass.isNotEmpty()) bundle.settingsSecurity.putEncryptedSecret("proxy.pass", pass)
                            hasPass = bundle.settingsSecurity.hasEncryptedSecret("proxy.pass"); pass = ""
                        }.onSuccess { onNotify("空间默认代理已加密保存") }
                            .onFailure { onNotify(it.message ?: "空间代理格式校验未通过") }
                    }
                },
                contentAlignment = Alignment.Center
            ) { Text("保存空间默认代理", style = OmniTheme.typography.microTabular, color = c.brandPrimaryInk) }
        }
    }
}

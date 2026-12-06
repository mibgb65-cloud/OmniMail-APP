package app.omnimail.android.mock

import app.omnimail.core.contract.model.AccountAuthKind
import app.omnimail.core.contract.model.ConnectionProbeReport
import app.omnimail.core.contract.model.HandshakeStage
import app.omnimail.core.contract.model.HandshakeStepResult
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailProviderPreset
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.OAuthAuthSession
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.contract.seed.OmniDemoSeed
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

internal class MockWorkspaceAccountRepository(
    private val store: MockStateStore
) : WorkspaceAccountRepository {

    override fun observeWorkspaces(): Flow<List<WorkspaceProfile>> = store.workspaces

    override fun observeActiveWorkspaceId(): Flow<String> = store.activeWorkspaceId

    override fun observeAccounts(spaceId: String): Flow<List<MailAccount>> {
        return store.accounts.map { list -> list.filter { it.spaceId == spaceId } }
    }

    override fun getProviderPresets(): List<MailProviderPreset> = OmniDemoSeed.providerPresets

    override suspend fun switchWorkspace(spaceId: String) {
        if (store.workspaces.value.any { it.id == spaceId }) {
            store.activeWorkspaceId.value = spaceId
        }
    }

    override suspend fun createWorkspace(name: String, isPrivateVault: Boolean): WorkspaceProfile {
        val cleanName = name.trim().ifBlank { "独立加密空间" }
        val newSpace = WorkspaceProfile(
            id = "space-${System.currentTimeMillis()}",
            name = cleanName,
            subtitle = if (isPrivateVault) "独立 SQLite 库 · 指纹安全锁保护" else "0 个邮箱 · 本地加密已就绪",
            accentHex = if (isPrivateVault) "#4F46E5" else "#0EA5E9",
            isPrivateVault = isPrivateVault,
            biometricLockEnabled = isPrivateVault,
            accountCount = 0,
            unreadCount = 0,
            localCacheMegabytes = 2
        )
        store.workspaces.value = store.workspaces.value + newSpace
        store.activeWorkspaceId.value = newSpace.id
        return newSpace
    }

    override suspend fun probeConnection(
        email: String,
        secretOrToken: String,
        provider: MailProviderType,
        imapHostOverride: String?,
        smtpHostOverride: String?
    ): ConnectionProbeReport {
        delay(220)
        val preset = getProviderPresets().firstOrNull { it.type == provider }
        val inHost = imapHostOverride?.takeIf { it.isNotBlank() } ?: preset?.imapHost ?: "imap.example.org"
        val outHost = smtpHostOverride?.takeIf { it.isNotBlank() } ?: preset?.smtpHost ?: "smtp.example.org"
        val authOk = secretOrToken.trim().length >= 4
        val steps = listOf(
            HandshakeStepResult(HandshakeStage.DNS, "DNS 域名与 MX 解析", true, 18, "已解析 $inHost / $outHost"),
            HandshakeStepResult(HandshakeStage.TLS, "TLS 1.3 证书链与指纹校验", true, 34, "ALPN 与端到端加密通道已建立"),
            HandshakeStepResult(
                stage = HandshakeStage.INBOUND_AUTH,
                title = if (preset?.supportsJmap == true) "JMAP Session 收信鉴权" else "IMAP 993 收信握手鉴权",
                passed = authOk,
                latencyMs = 62,
                detail = if (authOk) "收件箱列表与增量 UID 游标同步就绪" else "鉴权凭据长度不足或应用专用密码无效",
                suggestion = if (authOk) "" else "请填写 16 位应用专用密码 / IMAP 授权码后重试"
            ),
            HandshakeStepResult(
                stage = HandshakeStage.OUTBOUND_SUBMISSION,
                title = "SMTP / HTTPS 发信通道探测",
                passed = authOk,
                latencyMs = 49,
                detail = if (authOk) "$outHost 发信投递通道验证通过" else "等待收信凭据校验通过后启用"
            )
        )
        return ConnectionProbeReport(
            email = email,
            provider = provider,
            allPassed = authOk,
            steps = steps,
            failureActionHint = if (authOk) "" else "授权码未通过校验，请核对服务商安全设置中的专用密码。"
        )
    }

    override suspend fun connectAccount(
        spaceId: String,
        displayName: String,
        email: String,
        secretOrToken: String,
        provider: MailProviderType
    ): MailAccount {
        val preset = getProviderPresets().firstOrNull { it.type == provider }
        val account = MailAccount(
            id = "acc-${System.currentTimeMillis()}",
            spaceId = spaceId,
            displayName = displayName.ifBlank { preset?.displayName ?: "新邮箱" },
            email = email.ifBlank { "user@omnimail.local" },
            provider = provider,
            authKind = preset?.authKind ?: app.omnimail.core.contract.model.AccountAuthKind.APP_PASSWORD,
            brandColorHex = preset?.badgeColorHex ?: "#2563EB",
            unreadCount = 0,
            syncState = SyncHealthState.HEALTHY,
            statusNote = "首次增量同步完成"
        )
        store.accounts.value = store.accounts.value + account
        store.encryptedSecrets.value = store.encryptedSecrets.value + ("acc.${account.id}" to "enc::keystore")
        store.syncWorkspaceUnreadCounters()
        return account
    }

    override suspend fun repairAccountCredential(accountId: String, newSecret: String): Boolean {
        if (newSecret.trim().length < 6) return false
        store.accounts.value = store.accounts.value.map { acc ->
            if (acc.id == accountId) {
                acc.copy(syncState = SyncHealthState.HEALTHY, statusNote = "凭据已修复 · 实时同步中")
            } else {
                acc
            }
        }
        return true
    }

    override suspend fun removeAccount(accountId: String) {
        store.accounts.value = store.accounts.value.filterNot { it.id == accountId }
        store.messages.value = store.messages.value.filterNot { it.accountId == accountId }
        store.syncWorkspaceUnreadCounters()
    }

    override suspend fun startOAuthSession(
        provider: MailProviderType,
        clientId: String,
        loginHint: String
    ): OAuthAuthSession {
        require(clientId.trim().length >= 8) { "请填写有效 OAuth Client ID" }
        return OAuthAuthSession(
            state = "mock-state",
            authorizeUrl = "https://accounts.example.com/oauth2/auth?state=mock-state",
            redirectUri = "app.omnimail.android:/oauth2redirect",
            provider = provider
        )
    }

    override suspend fun completeOAuthSession(
        spaceId: String,
        displayName: String,
        callbackUri: String
    ): MailAccount {
        require("code=" in callbackUri) { "未获取到 OAuth 授权码" }
        val account = MailAccount(
            id = "acc-oauth-${System.currentTimeMillis()}",
            spaceId = spaceId,
            displayName = displayName.ifBlank { "OAuth2 邮箱" },
            email = "oauth.mock@gmail.com",
            provider = MailProviderType.GMAIL,
            authKind = AccountAuthKind.OAUTH2_PKCE,
            brandColorHex = "#EA4335",
            unreadCount = 0,
            syncState = SyncHealthState.HEALTHY,
            statusNote = "OAuth2 PKCE 授权就绪"
        )
        store.accounts.value = store.accounts.value + account
        return account
    }
}

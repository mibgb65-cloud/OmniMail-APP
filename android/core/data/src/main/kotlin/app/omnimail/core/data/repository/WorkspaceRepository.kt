package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.data.db.CATALOG
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.*
import app.omnimail.core.data.protocol.*
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import java.util.UUID
import java.util.concurrent.atomic.AtomicReference
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable

@Serializable
internal data class EndpointConfig(
    val imapOverride: String?,
    val smtpOverride: String?,
    val sandbox: Boolean = false,
    val proxyRouteMode: AccountProxyRouteMode = AccountProxyRouteMode.FOLLOW_WORKSPACE,
    val proxyAddress: String = "",
    val proxyUsername: String = ""
) {
    fun blocksLiveTransport(email: String): Boolean =
        sandbox || demoAddress(email) || demoHostOverride(imapOverride) || demoHostOverride(smtpOverride)
}

internal fun accountKey(accountId: String) = "account:$accountId"
internal fun sandboxAccountKey(accountId: String) = "sandbox-account:$accountId"
internal fun endpointKey(accountId: String) = "endpoint:$accountId"

internal class WorkspaceRepository(
    private val store: RecordStore,
    private val vault: CredentialVault,
    private val probe: ConnectionProbeService,
    private val identity: ReplyIdentity,
    private val settings: SettingsDataRepository,
    private val oauthClient: OAuthPkceAndHttpsClient = OAuthPkceAndHttpsClient(HttpClientFactory.publicGateway()),
    private val routeResolver: ProxyRouteResolver = ProxyRouteResolver(store, vault, settings),
    private val onLiveAccountConnected: suspend (String, String) -> Unit = { _, _ -> }
) : WorkspaceAccountRepository {
    private data class VerifiedEndpoint(
        val spaceId: String, val email: String, val type: MailProviderType,
        val config: EndpointConfig, val proxyPassword: String = ""
    )
    private val pendingEndpoint = AtomicReference<VerifiedEndpoint?>()
    private val proxyOAuth = WorkspaceProxyAndOAuthSupport(store, vault, routeResolver, oauthClient, onLiveAccountConnected)

    override fun observeWorkspaces() = store.observe {
        store.read(CATALOG) { all<WorkspaceProfile>(WORKSPACE) }.map { profile ->
            store.read(profile.id) {
                val rows = access.search(MailSearchQuery(spaceId = space), null)
                val bytes = if (rows.isNotEmpty()) rows.sumOf { it.payload.size.toLong() } else access.records(ATTACHMENT, null).sumOf { it.payload.size.toLong() }
                val cacheMb = if (bytes == 0L) 0 else ((bytes - 1) / 1_048_576 + 1).coerceAtMost(Int.MAX_VALUE.toLong()).toInt()
                val accCount = all<MailAccount>(ACCOUNT).size
                val dynSub = if (profile.isPrivateVault) profile.subtitle else "${accCount} 个邮箱实时同步 · 本地加密"
                profile.copy(subtitle = dynSub, accountCount = accCount, unreadCount = rows.count { it.isUnread && it.folder == SystemFolderKind.INBOX.name }, localCacheMegabytes = cacheMb)
            }
        }
    }

    override fun observeActiveWorkspaceId() = store.observe { store.active() }
    override fun observeAccounts(spaceId: String) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) {
            val unread = access.search(MailSearchQuery(spaceId = space, folder = SystemFolderKind.INBOX, unreadOnly = true), null).groupingBy { it.accountId }.eachCount()
            all<MailAccount>(ACCOUNT).map { it.copy(unreadCount = unread[it.id] ?: 0) }
        }
    }

    override fun getProviderPresets() = ProviderCatalog.connectablePresets

    override suspend fun switchWorkspace(spaceId: String) {
        pendingEndpoint.set(null); identity.clear()
        store.write(CATALOG) {
            require(get<WorkspaceProfile>(WORKSPACE, spaceId) != null) { "工作空间不存在" }
            put(META, "active", spaceId)
        }
    }

    override suspend fun createWorkspace(name: String, isPrivateVault: Boolean): WorkspaceProfile {
        require(name.trim().length in 1..60 && name.none(Char::isISOControl)) { "空间名称格式无效" }
        return store.write(CATALOG) {
            val profile = WorkspaceProfile(UUID.randomUUID().toString(), name.trim(), "本地工作空间", "#2563EB", isPrivateVault)
            put(WORKSPACE, profile.id, profile)
            if (get<String>(META, "active").isNullOrEmpty()) put(META, "active", profile.id)
            profile
        }
    }

    override suspend fun probeConnection(
        email: String, secretOrToken: String, provider: MailProviderType, imapHostOverride: String?, smtpHostOverride: String?
    ): ConnectionProbeReport = probeConnectionWithProxy(email, secretOrToken, provider, imapHostOverride, smtpHostOverride, AccountProxySettings())

    override suspend fun probeConnectionWithProxy(
        email: String, secretOrToken: String, provider: MailProviderType,
        imapHostOverride: String?, smtpHostOverride: String?, proxySettings: AccountProxySettings
    ): ConnectionProbeReport {
        val space = store.active(); pendingEndpoint.set(null)
        val route = try { routeResolver.resolveTransient(space, proxySettings) } catch (err: ProxyUnreachableException) {
            val hint = err.message ?: "专用代理地址无效或不可达"
            return ConnectionProbeReport(email.trim(), provider, false,
                HandshakeStage.entries.mapIndexed { i, st -> HandshakeStepResult(st, st.name, false, 0, if (i == 0) hint else "未执行", if (i == 0) hint else "") }, hint)
        }
        val result = probe.assess(email, secretOrToken, provider, imapHostOverride, smtpHostOverride, settings.snapshot().offlineModeSimulated, route)
        return result.report.also {
            if (it.allPassed && store.active() == space) {
                val cfg = EndpointConfig(imapHostOverride, smtpHostOverride, result.sandbox, proxySettings.mode, proxySettings.proxyAddress.trim(), proxySettings.proxyUsername.trim())
                pendingEndpoint.set(VerifiedEndpoint(space, email.lowercase(), provider, cfg, proxySettings.proxyPassword))
            }
        }
    }

    override suspend fun connectAccount(spaceId: String, displayName: String, email: String, secretOrToken: String, provider: MailProviderType): MailAccount =
        connectInternal(spaceId, displayName, email, secretOrToken, provider, null)

    override suspend fun connectAccountWithProxy(
        spaceId: String, displayName: String, email: String, secretOrToken: String, provider: MailProviderType, proxySettings: AccountProxySettings
    ): MailAccount = connectInternal(spaceId, displayName, email, secretOrToken, provider, proxySettings)

    private suspend fun connectInternal(
        spaceId: String, displayName: String, email: String, secretOrToken: String, provider: MailProviderType, explicitProxy: AccountProxySettings?
    ): MailAccount = withContext(Dispatchers.IO) {
        require(store.known(spaceId) && store.active() == spaceId && InputBoundaryValidator.email(email) &&
            displayName.trim().length in 1..80 && displayName.none(Char::isISOControl)) { "账号资料无效" }
        val pending = pendingEndpoint.getAndSet(null)?.takeIf { it.spaceId == spaceId && it.email == email.lowercase() && it.type == provider }
        val effectiveProxy = explicitProxy ?: pending?.let {
            AccountProxySettings(it.config.proxyRouteMode, it.config.proxyAddress, it.config.proxyUsername, it.proxyPassword)
        } ?: AccountProxySettings()
        val config = pending?.config?.copy(proxyRouteMode = effectiveProxy.mode, proxyAddress = effectiveProxy.proxyAddress.trim(), proxyUsername = effectiveProxy.proxyUsername.trim())
            ?: EndpointConfig(null, null, false, effectiveProxy.mode, effectiveProxy.proxyAddress.trim(), effectiveProxy.proxyUsername.trim())
        val route = routeResolver.resolveTransient(spaceId, effectiveProxy)
        val result = probe.assess(email, secretOrToken, provider, config.imapOverride, config.smtpOverride, settings.snapshot().offlineModeSimulated, route)
        require(result.report.allPassed) { result.report.failureActionHint.ifBlank { "账号探测未通过，请检查连接报告" } }
        val secret = normalizeSecret(provider, secretOrToken, result.sandbox)
        require(store.active() == spaceId) { "连接期间工作空间已切换，请重新确认" }
        val preset = ProviderCatalog.preset(provider, email)
        val account = MailAccount(
            UUID.randomUUID().toString(), spaceId, displayName.trim(), email, provider,
            preset.authKind, preset.badgeColorHex, syncState = SyncHealthState.OFFLINE_CACHED,
            statusNote = if (result.sandbox) "本地沙盒离线核验通过" else "连接已验证", proxyRouteMode = effectiveProxy.mode
        )
        val key = credentialSlot(account.id, result.sandbox)
        try {
            store.write(spaceId) {
                require(all<MailAccount>(ACCOUNT).none { it.email.equals(email, true) }) { "此空间已有该邮箱" }
                vault.put(space, key, secret)
                if (effectiveProxy.mode == AccountProxyRouteMode.DEDICATED && effectiveProxy.proxyPassword.isNotEmpty()) {
                    InputBoundaryValidator.requireSecret(effectiveProxy.proxyPassword)
                    vault.put(space, accountProxyPasswordKey(account.id), effectiveProxy.proxyPassword)
                }
                put(ACCOUNT, account.id, account)
                put(META, endpointKey(account.id), config.copy(sandbox = result.sandbox))
            }
        } catch (error: Exception) {
            vault.remove(spaceId, key); vault.remove(spaceId, accountProxyPasswordKey(account.id)); throw error
        }
        if (!result.sandbox) runCatching { onLiveAccountConnected(spaceId, account.id) }
        account
    }

    override suspend fun repairAccountCredential(accountId: String, newSecret: String): Boolean = withContext(Dispatchers.IO) {
        val space = store.active()
        if (!store.known(space)) return@withContext false
        val (account, storedConfig) = store.read(space) { get<MailAccount>(ACCOUNT, accountId) to get<EndpointConfig>(META, endpointKey(accountId)) }
        if (account == null) return@withContext false
        val config = storedConfig ?: EndpointConfig(null, null)
        val route = runCatching { routeResolver.resolveForAccount(space, accountId) }.getOrElse { return@withContext false }
        val result = probe.assess(account.email, newSecret, account.provider, config.imapOverride, config.smtpOverride, settings.snapshot().offlineModeSimulated, route)
        if (!result.report.allPassed || store.active() != space) return@withContext false
        store.write(space) {
            if (get<MailAccount>(ACCOUNT, accountId) == null) return@write false
            vault.put(space, credentialSlot(accountId, result.sandbox), normalizeSecret(account.provider, newSecret, result.sandbox))
            put(META, endpointKey(accountId), config.copy(sandbox = result.sandbox))
            put(ACCOUNT, accountId, account.copy(syncState = SyncHealthState.HEALTHY, statusNote = if (result.sandbox) "本地沙盒离线核验通过" else "凭据已验证"))
            true
        }
    }

    override suspend fun removeAccount(accountId: String) = proxyOAuth.deleteAccountCascade(accountId)
    override suspend fun getAccountProxySettings(accountId: String) = proxyOAuth.readAccountProxy(accountId)
    override suspend fun updateAccountProxySettings(accountId: String, settings: AccountProxySettings) = proxyOAuth.saveAccountProxy(accountId, settings)
    override suspend fun startOAuthSession(provider: MailProviderType, clientId: String, loginHint: String) = proxyOAuth.startOAuth(provider, clientId, loginHint, AccountProxySettings())
    override suspend fun startOAuthSessionWithProxy(provider: MailProviderType, clientId: String, loginHint: String, proxySettings: AccountProxySettings) = proxyOAuth.startOAuth(provider, clientId, loginHint, proxySettings)
    override suspend fun completeOAuthSession(spaceId: String, displayName: String, callbackUri: String) = proxyOAuth.completeOAuth(spaceId, displayName, callbackUri)

    private fun normalizeSecret(provider: MailProviderType, value: String, sandbox: Boolean) =
        if (sandbox) requireNotNull(sandboxSecret(provider, value)) { "本地沙盒凭据无效" } else ProviderCatalog.normalizeSecret(provider, value)

    private fun credentialSlot(id: String, sandbox: Boolean) = if (sandbox) sandboxAccountKey(id) else accountKey(id)
}

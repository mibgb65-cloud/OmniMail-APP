package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.WorkspaceAccountRepository
import app.omnimail.core.data.db.CATALOG
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.OAuthPkceAndHttpsClient
import app.omnimail.core.data.network.StoredOAuthBundle
import app.omnimail.core.data.protocol.*
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.PendingSend
import java.util.UUID
import java.util.concurrent.atomic.AtomicReference
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json

@Serializable
internal data class EndpointConfig(val imapOverride: String?, val smtpOverride: String?, val sandbox: Boolean = false) {
    fun blocksLiveTransport(email: String): Boolean =
        sandbox || demoAddress(email) || demoHostOverride(imapOverride) || demoHostOverride(smtpOverride)
}

internal fun accountKey(accountId: String) = "account:$accountId"
internal fun sandboxAccountKey(accountId: String) = "sandbox-account:$accountId"
internal fun endpointKey(accountId: String) = "endpoint:$accountId"

internal class WorkspaceRepository(
    private val store: RecordStore, private val vault: CredentialVault, private val probe: ConnectionProbeService,
    private val identity: ReplyIdentity, private val settings: SettingsDataRepository,
    private val oauthClient: OAuthPkceAndHttpsClient = OAuthPkceAndHttpsClient(HttpClientFactory.publicGateway()),
    private val onLiveAccountConnected: suspend (String, String) -> Unit = { _, _ -> }
) : WorkspaceAccountRepository {
    private data class VerifiedEndpoint(val spaceId: String, val email: String, val type: MailProviderType, val config: EndpointConfig)
    private val pendingEndpoint = AtomicReference<VerifiedEndpoint?>()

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
            val unread = access.search(MailSearchQuery(spaceId = space, folder = SystemFolderKind.INBOX, unreadOnly = true), null)
                .groupingBy { it.accountId }.eachCount()
            all<MailAccount>(ACCOUNT).map { it.copy(unreadCount = unread[it.id] ?: 0) }
        }
    }

    override fun getProviderPresets() = ProviderCatalog.connectablePresets

    override suspend fun switchWorkspace(spaceId: String) {
        pendingEndpoint.set(null)
        identity.clear()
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
    ): ConnectionProbeReport {
        val space = store.active()
        pendingEndpoint.set(null)
        val result = probe.assess(email, secretOrToken, provider, imapHostOverride, smtpHostOverride, settings.snapshot().offlineModeSimulated)
        return result.report.also {
            if (it.allPassed && store.active() == space) {
                pendingEndpoint.set(VerifiedEndpoint(space, email.lowercase(), provider, EndpointConfig(imapHostOverride, smtpHostOverride)))
            }
        }
    }

    override suspend fun connectAccount(
        spaceId: String, displayName: String, email: String, secretOrToken: String, provider: MailProviderType
    ): MailAccount = withContext(Dispatchers.IO) {
        require(store.known(spaceId) && store.active() == spaceId && InputBoundaryValidator.email(email) &&
            displayName.trim().length in 1..80 && displayName.none(Char::isISOControl)) { "账号资料无效" }
        val config = pendingEndpoint.getAndSet(null)?.takeIf {
            it.spaceId == spaceId && it.email == email.lowercase() && it.type == provider
        }?.config ?: EndpointConfig(null, null)
        val result = probe.assess(email, secretOrToken, provider, config.imapOverride, config.smtpOverride, settings.snapshot().offlineModeSimulated)
        require(result.report.allPassed) { "账号探测未通过，请检查连接报告" }
        val secret = normalizeSecret(provider, secretOrToken, result.sandbox)
        require(store.active() == spaceId) { "连接期间工作空间已切换，请重新确认" }
        val preset = ProviderCatalog.preset(provider, email)
        val account = MailAccount(
            UUID.randomUUID().toString(), spaceId, displayName.trim(), email, provider,
            preset.authKind, preset.badgeColorHex, syncState = SyncHealthState.OFFLINE_CACHED,
            statusNote = if (result.sandbox) "本地沙盒离线核验通过" else "连接已验证"
        )
        val key = credentialSlot(account.id, result.sandbox)
        try {
            store.write(spaceId) {
                require(all<MailAccount>(ACCOUNT).none { it.email.equals(email, true) }) { "此空间已有该邮箱" }
                vault.put(space, key, secret)
                put(ACCOUNT, account.id, account)
                put(META, endpointKey(account.id), config.copy(sandbox = result.sandbox))
            }
        } catch (error: Exception) {
            vault.remove(spaceId, key)
            throw error
        }
        if (!result.sandbox) runCatching { onLiveAccountConnected(spaceId, account.id) }
        account
    }

    override suspend fun repairAccountCredential(accountId: String, newSecret: String): Boolean = withContext(Dispatchers.IO) {
        val space = store.active()
        if (!store.known(space)) return@withContext false
        val (account, storedConfig) = store.read(space) {
            get<MailAccount>(ACCOUNT, accountId) to get<EndpointConfig>(META, endpointKey(accountId))
        }
        if (account == null) return@withContext false
        val config = storedConfig ?: EndpointConfig(null, null)
        val result = probe.assess(account.email, newSecret, account.provider, config.imapOverride, config.smtpOverride, settings.snapshot().offlineModeSimulated)
        if (!result.report.allPassed || store.active() != space) return@withContext false
        store.write(space) {
            if (get<MailAccount>(ACCOUNT, accountId) == null) return@write false
            vault.put(space, credentialSlot(accountId, result.sandbox), normalizeSecret(account.provider, newSecret, result.sandbox))
            put(META, endpointKey(accountId), config.copy(sandbox = result.sandbox))
            val note = if (result.sandbox) "本地沙盒离线核验通过" else "凭据已验证"
            put(ACCOUNT, accountId, account.copy(syncState = SyncHealthState.HEALTHY, statusNote = note))
            true
        }
    }

    override suspend fun removeAccount(accountId: String) = withContext(Dispatchers.IO) {
        store.activeWrite {
            val account = get<MailAccount>(ACCOUNT, accountId) ?: return@activeWrite
            val jobs = all<PendingSend>(OUTBOX).filter { it.job.accountId == accountId }
            require(jobs.none { it.job.state == OutboxJobState.SENDING }) { "发信期间不能移除账号" }
            listOf(accountKey(accountId), sandboxAccountKey(accountId), oauthBundleKey(accountId)).forEach { vault.remove(space, it) }
            delete(ACCOUNT, account.id); delete(META, endpointKey(accountId))
            access.search(MailSearchQuery(spaceId = space, accountId = accountId), null).forEach { delete(MESSAGE, it.id); delete(UNDO, it.id) }
            all<ComposeDraft>(DRAFT).filter { it.fromAccountId == accountId }.forEach { delete(DRAFT, it.id) }
            jobs.forEach { delete(OUTBOX, it.job.id); delete(CHAT_SEND, it.job.id) }
        }
    }

    override suspend fun startOAuthSession(provider: MailProviderType, clientId: String, loginHint: String): OAuthAuthSession =
        oauthClient.createSession(provider, clientId, loginHint)

    override suspend fun completeOAuthSession(spaceId: String, displayName: String, callbackUri: String): MailAccount = withContext(Dispatchers.IO) {
        require(store.known(spaceId) && store.active() == spaceId) { "工作空间状态无效，请重新授权" }
        val exchanged = oauthClient.exchangeCallback(callbackUri)
        val resolvedEmail = exchanged.emailHint.takeIf(InputBoundaryValidator::email)
            ?: throw IllegalArgumentException("OAuth 令牌未包含邮箱地址，请勾选 email/openid 权限")
        val preset = ProviderCatalog.preset(exchanged.bundle.provider, resolvedEmail)
        val account = MailAccount(
            UUID.randomUUID().toString(), spaceId, displayName.trim().ifBlank { preset.displayName.substringBefore(" ") },
            resolvedEmail, exchanged.bundle.provider, AccountAuthKind.OAUTH2_PKCE, preset.badgeColorHex,
            syncState = SyncHealthState.HEALTHY, statusNote = "OAuth2 PKCE 授权就绪"
        )
        val bundleJson = Json.encodeToString(StoredOAuthBundle.serializer(), exchanged.bundle)
        try {
            store.write(spaceId) {
                require(all<MailAccount>(ACCOUNT).none { it.email.equals(resolvedEmail, true) }) { "此空间已有该邮箱" }
                vault.put(space, accountKey(account.id), exchanged.bundle.accessToken)
                vault.put(space, oauthBundleKey(account.id), bundleJson)
                put(ACCOUNT, account.id, account)
                put(META, endpointKey(account.id), EndpointConfig(null, null, sandbox = false))
            }
        } catch (error: Exception) {
            vault.remove(spaceId, accountKey(account.id)); vault.remove(spaceId, oauthBundleKey(account.id)); throw error
        }
        runCatching { onLiveAccountConnected(spaceId, account.id) }
        account
    }

    private fun normalizeSecret(provider: MailProviderType, value: String, sandbox: Boolean) =
        if (sandbox) requireNotNull(sandboxSecret(provider, value)) { "本地沙盒凭据无效" }
        else ProviderCatalog.normalizeSecret(provider, value)

    private fun credentialSlot(id: String, sandbox: Boolean) = if (sandbox) sandboxAccountKey(id) else accountKey(id)
}

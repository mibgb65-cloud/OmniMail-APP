package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.OAuthPkceAndHttpsClient
import app.omnimail.core.data.network.ProxyRouteResolver
import app.omnimail.core.data.network.ProxySocketDialer
import app.omnimail.core.data.network.StoredOAuthBundle
import app.omnimail.core.data.network.accountProxyPasswordKey
import app.omnimail.core.data.protocol.ProviderCatalog
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.PendingSend
import java.util.UUID
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json

internal class WorkspaceProxyAndOAuthSupport(
    private val store: RecordStore,
    private val vault: CredentialVault,
    private val routeResolver: ProxyRouteResolver,
    private val oauthClient: OAuthPkceAndHttpsClient,
    private val onLiveAccountConnected: suspend (String, String) -> Unit
) {
    suspend fun readAccountProxy(accountId: String): AccountProxySettings = withContext(Dispatchers.IO) {
        val space = store.active()
        if (!store.known(space)) return@withContext AccountProxySettings()
        val cfg = store.read(space) { get<EndpointConfig>(META, endpointKey(accountId)) } ?: return@withContext AccountProxySettings()
        val hasPass = vault.get(space, accountProxyPasswordKey(accountId)) != null
        AccountProxySettings(
            mode = cfg.proxyRouteMode,
            proxyAddress = cfg.proxyAddress,
            proxyUsername = cfg.proxyUsername,
            proxyPassword = "",
            hasStoredPassword = hasPass
        )
    }

    suspend fun saveAccountProxy(accountId: String, settings: AccountProxySettings) = withContext(Dispatchers.IO) {
        val space = store.active()
        require(store.known(space)) { "工作空间不存在" }
        val cleanAddr = settings.proxyAddress.trim()
        val cleanUser = settings.proxyUsername.trim()
        if (settings.mode == AccountProxyRouteMode.DEDICATED) {
            InputBoundaryValidator.proxyAddress(cleanAddr)
            if (cleanUser.isNotEmpty()) {
                require(cleanUser.length in 1..128 && cleanUser.none { it.isISOControl() || it == ':' }) { "代理用户名无效" }
            }
            if (settings.proxyPassword.isNotEmpty()) {
                InputBoundaryValidator.requireSecret(settings.proxyPassword)
            }
        }
        store.write(space) {
            val acc = get<MailAccount>(ACCOUNT, accountId) ?: error("邮箱账户不存在")
            val existing = get<EndpointConfig>(META, endpointKey(accountId)) ?: EndpointConfig(null, null)
            val updatedCfg = existing.copy(
                proxyRouteMode = settings.mode,
                proxyAddress = if (settings.mode == AccountProxyRouteMode.DEDICATED) cleanAddr else existing.proxyAddress,
                proxyUsername = if (settings.mode == AccountProxyRouteMode.DEDICATED) cleanUser else existing.proxyUsername
            )
            if (settings.mode == AccountProxyRouteMode.DEDICATED) {
                if (settings.proxyPassword.isNotEmpty()) {
                    vault.put(space, accountProxyPasswordKey(accountId), settings.proxyPassword)
                } else if (!settings.hasStoredPassword && cleanUser.isEmpty()) {
                    vault.remove(space, accountProxyPasswordKey(accountId))
                }
            }
            put(META, endpointKey(accountId), updatedCfg)
            put(ACCOUNT, accountId, acc.copy(proxyRouteMode = settings.mode))
        }
    }

    suspend fun startOAuth(
        provider: MailProviderType,
        clientId: String,
        loginHint: String,
        proxySettings: AccountProxySettings
    ): OAuthAuthSession = withContext(Dispatchers.IO) {
        val space = store.active()
        val route = routeResolver.resolveTransient(space, proxySettings)
        ProxySocketDialer.preflight(route)
        oauthClient.createSession(provider, clientId, loginHint, proxySettings)
    }

    suspend fun completeOAuth(spaceId: String, displayName: String, callbackUri: String): MailAccount = withContext(Dispatchers.IO) {
        require(store.known(spaceId) && store.active() == spaceId) { "工作空间状态无效，请重新授权" }
        val pendingProxy = oauthClient.peekPendingProxy()
        val route = routeResolver.resolveTransient(spaceId, pendingProxy)
        ProxySocketDialer.preflight(route)
        val exchanged = oauthClient.exchangeCallback(callbackUri, route)
        val resolvedEmail = exchanged.emailHint.takeIf(InputBoundaryValidator::email)
            ?: throw IllegalArgumentException("OAuth 令牌未包含邮箱地址，请勾选 email/openid 权限")
        val preset = ProviderCatalog.preset(exchanged.bundle.provider, resolvedEmail)
        val account = MailAccount(
            UUID.randomUUID().toString(), spaceId, displayName.trim().ifBlank { preset.displayName.substringBefore(" ") },
            resolvedEmail, exchanged.bundle.provider, AccountAuthKind.OAUTH2_PKCE, preset.badgeColorHex,
            syncState = SyncHealthState.HEALTHY, statusNote = "OAuth2 PKCE 授权就绪",
            proxyRouteMode = exchanged.proxySettings.mode
        )
        val bundleJson = Json.encodeToString(StoredOAuthBundle.serializer(), exchanged.bundle)
        val cfg = EndpointConfig(
            null, null, sandbox = false,
            proxyRouteMode = exchanged.proxySettings.mode,
            proxyAddress = exchanged.proxySettings.proxyAddress.trim(),
            proxyUsername = exchanged.proxySettings.proxyUsername.trim()
        )
        try {
            store.write(spaceId) {
                require(all<MailAccount>(ACCOUNT).none { it.email.equals(resolvedEmail, true) }) { "此空间已有该邮箱" }
                vault.put(space, accountKey(account.id), exchanged.bundle.accessToken)
                vault.put(space, oauthBundleKey(account.id), bundleJson)
                if (exchanged.proxySettings.mode == AccountProxyRouteMode.DEDICATED && exchanged.proxySettings.proxyPassword.isNotEmpty()) {
                    vault.put(space, accountProxyPasswordKey(account.id), exchanged.proxySettings.proxyPassword)
                }
                put(ACCOUNT, account.id, account)
                put(META, endpointKey(account.id), cfg)
            }
        } catch (error: Exception) {
            vault.remove(spaceId, accountKey(account.id))
            vault.remove(spaceId, oauthBundleKey(account.id))
            vault.remove(spaceId, accountProxyPasswordKey(account.id))
            throw error
        }
        runCatching { onLiveAccountConnected(spaceId, account.id) }
        account
    }

    suspend fun deleteAccountCascade(accountId: String) = withContext(Dispatchers.IO) {
        store.activeWrite {
            val account = get<MailAccount>(ACCOUNT, accountId) ?: return@activeWrite
            val jobs = all<PendingSend>(OUTBOX).filter { it.job.accountId == accountId }
            require(jobs.none { it.job.state == OutboxJobState.SENDING }) { "发信期间不能移除账号" }
            listOf(accountKey(accountId), sandboxAccountKey(accountId), oauthBundleKey(accountId), accountProxyPasswordKey(accountId))
                .forEach { vault.remove(space, it) }
            delete(ACCOUNT, account.id); delete(META, endpointKey(accountId))
            access.search(MailSearchQuery(spaceId = space, accountId = accountId), null).forEach { delete(MESSAGE, it.id); delete(UNDO, it.id) }
            all<ComposeDraft>(DRAFT).filter { it.fromAccountId == accountId }.forEach { delete(DRAFT, it.id) }
            jobs.forEach { delete(OUTBOX, it.job.id); delete(CHAT_SEND, it.job.id) }
        }
    }
}

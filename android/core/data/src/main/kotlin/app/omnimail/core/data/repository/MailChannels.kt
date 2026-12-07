package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.*
import app.omnimail.core.data.privacy.OtpExtractor
import app.omnimail.core.data.protocol.*
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.*
import java.io.IOException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json

internal fun oauthBundleKey(accountId: String) = "oauth:$accountId"

internal class MailChannels(
    private val store: RecordStore,
    private val vault: CredentialVault,
    private val attachmentStore: AttachmentBlobStorage = InMemoryAttachmentStore(),
    private val oauthClient: OAuthPkceAndHttpsClient = OAuthPkceAndHttpsClient(HttpClientFactory.publicGateway()),
    private val resolveRoute: suspend (String, String) -> ResolvedNetworkRoute = { _, _ -> ResolvedNetworkRoute.ForceDirect },
    private val onNewInboxMessages: suspend (String, List<MailMessage>) -> Unit = { _, _ -> }
) : OutboxTransport {
    private val imap = ImapInboxClient()

    override suspend fun send(draft: ComposeDraft): Delivery = withContext(Dispatchers.IO) {
        if (draft.attachmentNames.isNotEmpty() && draft.attachmentRefs.isEmpty()) {
            return@withContext Delivery.Failed("缺少附件文件句柄，未发送邮件")
        }
        val payloads = draft.attachmentRefs.map { ref ->
            attachmentStore.load(draft.spaceId, ref)
                ?: return@withContext Delivery.Failed("本地附件缓存已失效（${ref.fileName}），请重新挂载")
        }
        val details = store.read(draft.spaceId) {
            val account = get<MailAccount>(ACCOUNT, draft.fromAccountId) ?: return@read null
            val original = draft.replyToMessageId?.let { get<MailMessage>(MESSAGE, it) }
            if (PreSendInspector.inspect(draft, original?.accountId).identityMismatchWarning.isNotEmpty()) return@read null
            account to (get<EndpointConfig>(META, endpointKey(account.id)) ?: EndpointConfig(null, null))
        } ?: return@withContext Delivery.Failed("发件身份已失效，未发送邮件")
        val (account, config) = details
        if (config.blocksLiveTransport(account.email)) return@withContext Delivery.Failed("本地沙盒账号不进行真实投递")

        try {
            val route = resolveRoute(account.spaceId, account.id)
            val key = resolveActiveSecret(account, route) ?: return@withContext Delivery.Failed("没有已验证的发信凭据")
            PreSendInspector.validate(draft, sending = true)
            val endpoint = endpoints(account.email, account.provider, config.imapOverride, config.smtpOverride)
            endpoint.jmapUrl?.let {
                if (payloads.isNotEmpty()) return@withContext Delivery.Failed("JMAP 通道暂仅支持无附件投递")
                return@withContext JmapSubmissionClient(ProxyRouteResolver.httpClientFor(route))
                    .send(InputBoundaryValidator.httpsEndpoint(it), account.email, key, draft)
            }
            return@withContext try {
                openSmtpWithFallback(endpoint, account.provider, route).use {
                    it.authenticate(account.email, key, account.provider)
                    it.send(account.email, draft, payloads)
                }
                Delivery.Sent
            } catch (smtpConnectErr: IOException) {
                if (smtpConnectErr is SmtpDeliveryUncertain || smtpConnectErr is ProbeAuthRejected ||
                    smtpConnectErr is ProxyUnreachableException
                ) throw smtpConnectErr
                val httpsToken = resolveHttpsFallbackToken(account, route)
                if (httpsToken != null) {
                    oauthClient.sendViaHttpsApi(account.provider, httpsToken, account.email, draft, payloads, route)
                } else throw smtpConnectErr
            }
        } catch (failure: IOException) {
            when {
                failure is ProxyUnreachableException -> {
                    setHealth(account, SyncHealthState.OFFLINE_CACHED, "专用代理不可达，已阻断直连")
                    Delivery.Failed("专用代理不可达，已阻断直连并保留待发任务")
                }
                failure is ProbeAuthRejected || failure is RemoteServiceException && failure.failure == RemoteFailure.AUTH -> {
                    setHealth(account, SyncHealthState.AUTH_EXPIRED, "发信凭据被拒绝")
                    Delivery.Failed("发信凭据被拒绝，请修复账号凭据")
                }
                failure is SmtpDeliveryUncertain -> Delivery.Failed("投递结果待确认，请先核对服务端", uncertain = true)
                else -> Delivery.Failed("发信通道不可用，请检查账户连接")
            }
        } catch (_: IllegalArgumentException) {
            Delivery.Failed("发信配置或邮件参数无效")
        }
    }

    suspend fun refresh(space: String, accountId: String?, windowDays: Int): Int = withContext(Dispatchers.IO) {
        val accounts = store.read(space) { all<MailAccount>(ACCOUNT).filter { accountId == null || it.id == accountId } }
        accounts.sumOf { sync(it, windowDays) }
    }

    private suspend fun sync(account: MailAccount, days: Int): Int {
        val config = store.read(account.spaceId) {
            get<EndpointConfig>(META, endpointKey(account.id)) ?: EndpointConfig(null, null)
        }
        if (config.blocksLiveTransport(account.email)) return 0
        val messages = try {
            val route = resolveRoute(account.spaceId, account.id)
            val key = resolveActiveSecret(account, route) ?: return 0
            val endpoint = endpoints(account.email, account.provider, config.imapOverride, config.smtpOverride)
            if (endpoint.jmapUrl == null) imap.fetch(endpoint, account, key, days, route)
            else JmapInboxClient(ProxyRouteResolver.httpClientFor(route))
                .fetch(InputBoundaryValidator.httpsEndpoint(endpoint.jmapUrl), account, key, days)
        } catch (_: ProxyUnreachableException) {
            setHealth(account, SyncHealthState.OFFLINE_CACHED, "专用代理不可达，已阻断直连并保持离线缓存")
            return 0
        } catch (failure: RemoteServiceException) {
            val state = if (failure.failure == RemoteFailure.AUTH) SyncHealthState.AUTH_EXPIRED else SyncHealthState.DEGRADED
            setHealth(account, state, failure.message.orEmpty())
            return 0
        } catch (_: ProbeAuthRejected) {
            setHealth(account, SyncHealthState.AUTH_EXPIRED, "服务器拒绝凭据，请修复账户授权")
            return 0
        } catch (_: IOException) {
            setHealth(account, SyncHealthState.OFFLINE_CACHED, "同步连接受阻，继续显示本地缓存")
            return 0
        }
        val inserted = store.write(account.spaceId) {
            if (get<MailAccount>(ACCOUNT, account.id) == null) return@write emptyList()
            val rules = all<AutomationRule>(RULE).filter { it.enabled }.sortedBy { it.priority }
            val contacts = all<ContactProfile>(CONTACT).filter { it.isVip || it.isBlocked }.flatMap { contact ->
                (listOf(contact.primaryEmail) + contact.aliases).map { PeopleChatAggregator.canonical(it) to contact }
            }.toMap()
            messages.mapNotNull { message ->
                if (get<MailMessage>(MESSAGE, message.id) != null) null else {
                    val contact = contacts[PeopleChatAggregator.canonical(message.senderEmail)]
                    val next = message.copy(
                        isVip = contact?.isVip == true,
                        folder = if (contact?.isBlocked == true) SystemFolderKind.SPAM else message.folder,
                        otpSignal = OtpExtractor.extract(message)
                    )
                    val routed = if (next.folder == SystemFolderKind.SPAM) next else {
                        rules.fold(next) { mail, rule -> LocalAutomation.apply(rule.id, mail) }
                    }
                    putMessage(routed)
                    routed
                }
            }
        }
        setHealth(account, SyncHealthState.HEALTHY, "近期收件箱已同步")
        val notifyCandidates = inserted.filter { it.isUnread && it.folder == SystemFolderKind.INBOX }
        if (notifyCandidates.isNotEmpty()) {
            runCatching { onNewInboxMessages(account.spaceId, notifyCandidates) }
        }
        return inserted.size
    }

    internal suspend fun resolveActiveSecret(
        account: MailAccount,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): String? {
        val rawBundle = runCatching { vault.get(account.spaceId, oauthBundleKey(account.id)) }.getOrNull()
        if (rawBundle != null) {
            val bundle = runCatching { Json.decodeFromString(StoredOAuthBundle.serializer(), rawBundle) }.getOrNull()
            if (bundle != null) {
                val refreshed = if (bundle.expiryEpochMs in 1..(System.currentTimeMillis() + 90_000L)) {
                    runCatching { oauthClient.refreshAccessToken(bundle, forOutlookGraph = false, route = route) }.getOrDefault(bundle).also {
                        runCatching {
                            vault.put(account.spaceId, oauthBundleKey(account.id), Json.encodeToString(StoredOAuthBundle.serializer(), it))
                            vault.put(account.spaceId, accountKey(account.id), it.accessToken)
                        }
                    }
                } else bundle
                return refreshed.accessToken
            }
        }
        return runCatching { vault.get(account.spaceId, accountKey(account.id)) }.getOrNull()
    }

    private suspend fun resolveHttpsFallbackToken(account: MailAccount, route: ResolvedNetworkRoute): String? {
        val rawBundle = runCatching { vault.get(account.spaceId, oauthBundleKey(account.id)) }.getOrNull() ?: return null
        val bundle = runCatching { Json.decodeFromString(StoredOAuthBundle.serializer(), rawBundle) }.getOrNull() ?: return null
        return if (account.provider == MailProviderType.GMAIL) {
            resolveActiveSecret(account, route)
        } else if (account.provider == MailProviderType.OUTLOOK) {
            val updated = if (bundle.graphAccessToken.isBlank() || bundle.graphExpiryEpochMs <= System.currentTimeMillis() + 90_000L) {
                runCatching { oauthClient.refreshAccessToken(bundle, forOutlookGraph = true, route = route) }.getOrDefault(bundle).also {
                    vault.put(account.spaceId, oauthBundleKey(account.id), Json.encodeToString(StoredOAuthBundle.serializer(), it))
                }
            } else bundle
            updated.graphAccessToken.takeIf { it.isNotBlank() }
        } else null
    }

    private suspend fun setHealth(account: MailAccount, state: SyncHealthState, note: String) =
        store.write(account.spaceId) {
            get<MailAccount>(ACCOUNT, account.id)?.let { put(ACCOUNT, it.id, it.copy(syncState = state, statusNote = note)) }
            Unit
        }
}

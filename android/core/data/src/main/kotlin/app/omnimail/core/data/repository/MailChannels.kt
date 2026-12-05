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
    private val onNewInboxMessages: suspend (String, List<MailMessage>) -> Unit = { _, _ -> }
) : OutboxTransport {
    private val publicHttp = HttpClientFactory.publicGateway()
    private val jmap = JmapInboxClient(publicHttp)
    private val jmapSubmission = JmapSubmissionClient(publicHttp)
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

        val key = resolveActiveSecret(account) ?: return@withContext Delivery.Failed("没有已验证的发信凭据")
        try {
            PreSendInspector.validate(draft, sending = true)
            val endpoint = endpoints(account.email, account.provider, config.imapOverride, config.smtpOverride)
            endpoint.jmapUrl?.let {
                if (payloads.isNotEmpty()) return@withContext Delivery.Failed("JMAP 通道暂仅支持无附件投递")
                return@withContext jmapSubmission.send(InputBoundaryValidator.httpsEndpoint(it), account.email, key, draft)
            }
            return@withContext try {
                openSmtpWithFallback(endpoint, account.provider).use {
                    it.authenticate(account.email, key, account.provider)
                    it.send(account.email, draft, payloads)
                }
                Delivery.Sent
            } catch (smtpConnectErr: IOException) {
                if (smtpConnectErr is SmtpDeliveryUncertain || smtpConnectErr is ProbeAuthRejected) throw smtpConnectErr
                // 尚未进入 DATA 阶段，OAuth 账号可安全回退 HTTPS 发信 API（Gmail REST / Microsoft Graph）
                val httpsToken = resolveHttpsFallbackToken(account)
                if (httpsToken != null) {
                    oauthClient.sendViaHttpsApi(account.provider, httpsToken, account.email, draft, payloads)
                } else throw smtpConnectErr
            }
        } catch (failure: IOException) {
            when {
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
        val key = resolveActiveSecret(account) ?: return 0
        val messages = try {
            val endpoint = endpoints(account.email, account.provider, config.imapOverride, config.smtpOverride)
            if (endpoint.jmapUrl == null) imap.fetch(endpoint, account, key, days)
            else jmap.fetch(InputBoundaryValidator.httpsEndpoint(endpoint.jmapUrl), account, key, days)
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

    internal suspend fun resolveActiveSecret(account: MailAccount): String? {
        val rawBundle = vault.get(account.spaceId, oauthBundleKey(account.id))
        if (rawBundle != null) {
            val bundle = runCatching { Json.decodeFromString(StoredOAuthBundle.serializer(), rawBundle) }.getOrNull()
            if (bundle != null) {
                val refreshed = if (bundle.expiryEpochMs in 1..(System.currentTimeMillis() + 90_000L)) {
                    runCatching { oauthClient.refreshAccessToken(bundle, forOutlookGraph = false) }.getOrDefault(bundle).also {
                        vault.put(account.spaceId, oauthBundleKey(account.id), Json.encodeToString(StoredOAuthBundle.serializer(), it))
                        vault.put(account.spaceId, accountKey(account.id), it.accessToken)
                    }
                } else bundle
                return refreshed.accessToken
            }
        }
        return vault.get(account.spaceId, accountKey(account.id))
    }

    private suspend fun resolveHttpsFallbackToken(account: MailAccount): String? {
        val rawBundle = vault.get(account.spaceId, oauthBundleKey(account.id)) ?: return null
        val bundle = runCatching { Json.decodeFromString(StoredOAuthBundle.serializer(), rawBundle) }.getOrNull() ?: return null
        return if (account.provider == MailProviderType.GMAIL) {
            resolveActiveSecret(account)
        } else if (account.provider == MailProviderType.OUTLOOK) {
            val updated = if (bundle.graphAccessToken.isBlank() || bundle.graphExpiryEpochMs <= System.currentTimeMillis() + 90_000L) {
                runCatching { oauthClient.refreshAccessToken(bundle, forOutlookGraph = true) }.getOrDefault(bundle).also {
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

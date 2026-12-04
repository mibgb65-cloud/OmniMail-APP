package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.*
import app.omnimail.core.data.protocol.*
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal class MailChannels(private val store: RecordStore, private val vault: CredentialVault) : OutboxTransport {
    private val publicHttp = HttpClientFactory.publicGateway()
    private val jmap = JmapInboxClient(publicHttp)
    private val jmapSubmission = JmapSubmissionClient(publicHttp)
    private val imap = ImapInboxClient()

    override suspend fun send(draft: ComposeDraft): Delivery = withContext(Dispatchers.IO) {
        if (draft.attachmentNames.isNotEmpty()) return@withContext Delivery.Failed("缺少附件文件句柄，未发送邮件")
        val details = store.read(draft.spaceId) {
            val account = get<MailAccount>(ACCOUNT, draft.fromAccountId) ?: return@read null
            val original = draft.replyToMessageId?.let { get<MailMessage>(MESSAGE, it) }
            if (PreSendInspector.inspect(draft, original?.accountId).identityMismatchWarning.isNotEmpty()) return@read null
            account to (get<EndpointConfig>(META, endpointKey(account.id)) ?: EndpointConfig(null, null))
        } ?: return@withContext Delivery.Failed("发件身份已失效，未发送邮件")
        val (account, config) = details
        if (config.blocksLiveTransport(account.email))
            return@withContext Delivery.Failed("本地沙盒账号不进行真实投递")
        val key = vault.get(draft.spaceId, accountKey(account.id))
            ?: return@withContext Delivery.Failed("没有已验证的发信凭据")
        try {
            PreSendInspector.validate(draft, sending = true)
            val endpoint = endpoints(account.email, account.provider, config.imapOverride, config.smtpOverride)
            endpoint.jmapUrl?.let {
                return@withContext jmapSubmission.send(InputBoundaryValidator.httpsEndpoint(it), account.email, key, draft)
            }
            smtpSession(endpoint).use {
                it.authenticate(account.email, key, account.provider)
                it.send(account.email, draft)
            }
            Delivery.Sent
        } catch (failure: java.io.IOException) {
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
        val key = vault.get(account.spaceId, accountKey(account.id)) ?: return 0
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
        } catch (_: java.io.IOException) {
            setHealth(account, SyncHealthState.OFFLINE_CACHED, "同步连接受阻，继续显示本地缓存")
            return 0
        }
        val count = store.write(account.spaceId) {
            if (get<MailAccount>(ACCOUNT, account.id) == null) return@write 0
            val rules = all<AutomationRule>(RULE).filter { it.enabled }.sortedBy { it.priority }
            val contacts = all<ContactProfile>(CONTACT).filter { it.isVip || it.isBlocked }.flatMap { contact ->
                (listOf(contact.primaryEmail) + contact.aliases).map { PeopleChatAggregator.canonical(it) to contact }
            }.toMap()
            messages.count { message ->
                if (get<MailMessage>(MESSAGE, message.id) != null) false else {
                    val contact = contacts[PeopleChatAggregator.canonical(message.senderEmail)]
                    val next = message.copy(isVip = contact?.isVip == true,
                        folder = if (contact?.isBlocked == true) SystemFolderKind.SPAM else message.folder)
                    putMessage(if (next.folder == SystemFolderKind.SPAM) next else
                        rules.fold(next) { mail, rule -> LocalAutomation.apply(rule.id, mail) })
                    true
                }
            }
        }
        setHealth(account, SyncHealthState.HEALTHY, "近期收件箱已同步")
        return count
    }

    private suspend fun setHealth(account: MailAccount, state: SyncHealthState, note: String) =
        store.write(account.spaceId) {
            get<MailAccount>(ACCOUNT, account.id)?.let {
                put(ACCOUNT, it.id, it.copy(syncState = state, statusNote = note))
            }
            Unit
        }
}

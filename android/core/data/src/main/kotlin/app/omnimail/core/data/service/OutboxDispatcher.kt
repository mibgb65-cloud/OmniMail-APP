package app.omnimail.core.data.service

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.model.OutboxJobState.*
import app.omnimail.core.contract.seed.OmniExtendedDemoSeed
import app.omnimail.core.data.db.RecordKind
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.security.InputBoundaryValidator
import kotlinx.coroutines.CancellationException
import kotlinx.serialization.Serializable
import java.time.Instant

object PreSendInspector {
    private val attachment = Regex("附件|附上|见附表|\\battach(?:ed|ment|ments)\\b|\\benclosed\\b", RegexOption.IGNORE_CASE)

    fun inspect(draft: ComposeDraft, replyAccountId: String?): PreSendGuardResult = PreSendGuardResult(
        attachment.containsMatchIn(QuoteStripper.strip(draft.body).text) &&
            draft.attachmentNames.isEmpty() && draft.attachmentRefs.isEmpty(),
        draft.subject.isBlank(),
        if ((draft.identityLocked || draft.replyToMessageId != null) && draft.fromAccountId != replyAccountId)
            "回复必须使用接收原邮件的账号" else ""
    )

    internal fun validate(draft: ComposeDraft, sending: Boolean) {
        val recipients = draft.to + draft.cc + draft.bcc
        val allNames = draft.attachmentNames + draft.attachmentRefs.map { it.fileName }
        require(draft.id.length in 1..128 && draft.spaceId.length in 1..128 &&
            draft.fromAccountId.length in 1..128 && draft.subject.length <= 500 &&
            draft.subject.none { it.isISOControl() } && draft.body.length <= 250_000 &&
            recipients.size <= 100 && recipients.all(InputBoundaryValidator::email) &&
            allNames.size <= 100 && allNames.all {
                it.length in 1..255 && it.none { char -> char.isISOControl() || char in "/\\" }
            }) { "草稿字段或收件人无效" }
        require(!sending || recipients.isNotEmpty()) { "请添加收件人" }
    }
}

@Serializable
internal data class PendingSend(
    val job: OutboxJob,
    val draft: ComposeDraft?,
    val due: Long,
    val deliveryUncertain: Boolean = false,
    val demo: Boolean = false
) {
    // 兼容已入库但没有 demo 标记的种子，同时不把真实任务丢失草稿误报为送达。
    val isDemo: Boolean get() = draft == null && (demo || OmniExtendedDemoSeed.outboxJobs.any {
        it.id == job.id && it.spaceId == job.spaceId && it.accountId == job.accountId
    })

    fun display(now: Long) = job.copy(undoRemainingSeconds = if (canCancel(now) && job.state == QUEUED_UNDOABLE)
        ((due - now + 999) / 1000).toInt() else 0)

    fun canCancel(now: Long) = job.state in setOf(QUEUED_UNDOABLE, SCHEDULED) && now < due
    fun canClaim(now: Long) = job.state in setOf(QUEUED_UNDOABLE, SCHEDULED) && now >= due

    fun retry(now: Long) = copy(job = job.copy(state = QUEUED_UNDOABLE, diagnosticMessage = ""), due = now + 1000)

    fun completeDemo() = copy(job = job.copy(state = SENT, diagnosticMessage = "本地演示归档（未投递）",
        undoRemainingSeconds = 0), deliveryUncertain = false)

    fun wasArchivedByLegacyDispatcher() = isDemo && !demo && job.state == FAILED_RETRYABLE &&
        job.diagnosticMessage == "演示任务不进行真实投递"
}

internal sealed interface Delivery {
    data object Sent : Delivery
    data class Failed(val note: String, val uncertain: Boolean = false) : Delivery
}

internal fun interface OutboxTransport {
    suspend fun send(draft: ComposeDraft): Delivery
}

internal class OutboxDispatcher(
    private val store: RecordStore, private val transport: OutboxTransport,
    private val now: () -> Long
) {
    suspend fun dispatchDue(space: String, offline: Boolean = false) {
        val ids = store.read(space) {
            all<PendingSend>(RecordKind.OUTBOX).filter { it.canClaim(now()) && (!offline || it.isDemo) }
                .map { it.job.id }
        }
        for (id in ids) {
            val claimed = store.write(space) {
                val job = get<PendingSend>(RecordKind.OUTBOX, id)?.takeIf { it.canClaim(now()) } ?: return@write null
                if (job.isDemo) {
                    put(RecordKind.OUTBOX, id, job.completeDemo())
                    return@write null
                }
                if (offline) return@write null
                val next = job.copy(job = job.job.copy(state = SENDING))
                put(RecordKind.OUTBOX, id, next)
                next
            } ?: continue
            val result = try {
                claimed.draft?.let { transport.send(it) } ?: Delivery.Failed("缺少发送草稿，未投递")
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (_: Exception) {
                Delivery.Failed("投递结果待确认，请先核对服务端", uncertain = true)
            }
            store.write(space) {
                val latest = get<PendingSend>(RecordKind.OUTBOX, id) ?: return@write
                if (latest.job.state != SENDING) return@write
                when (result) {
                    Delivery.Sent -> {
                        put(RecordKind.OUTBOX, id, latest.copy(
                            job = latest.job.copy(state = SENT, diagnosticMessage = ""), draft = null))
                        claimed.draft?.let { sentDraft ->
                            val acc = get<MailAccount>(RecordKind.ACCOUNT, sentDraft.fromAccountId)
                            val msgId = "sent-$id"
                            val attModels = sentDraft.attachmentRefs.mapIndexed { idx, ref ->
                                MailAttachment("$msgId-$idx", msgId, ref.fileName, ref.mimeType, ref.sizeLabel, isCachedLocally = true)
                            }
                            putMessage(MailMessage(
                                id = msgId,
                                threadId = sentDraft.replyToMessageId ?: "thr-$id",
                                accountId = sentDraft.fromAccountId,
                                spaceId = space,
                                folder = SystemFolderKind.SENT,
                                senderName = acc?.displayName ?: "我",
                                senderEmail = acc?.email.orEmpty(),
                                senderAvatarText = "我",
                                senderAvatarHex = acc?.brandColorHex ?: "#2563EB",
                                recipients = sentDraft.to,
                                cc = sentDraft.cc,
                                subject = sentDraft.subject.ifBlank { "（无主题）" },
                                snippet = sentDraft.body.lineSequence().firstOrNull { it.isNotBlank() }.orEmpty().take(240),
                                bodyPlain = sentDraft.body,
                                timestampEpochMs = now(),
                                timeLabel = app.omnimail.core.data.protocol.HtmlMailPlainConverter.formatHumanTime(Instant.ofEpochMilli(now())),
                                isUnread = false,
                                attachments = attModels
                            ))
                        }
                    }
                    is Delivery.Failed -> put(RecordKind.OUTBOX, id, latest.copy(
                        job = latest.job.copy(state = FAILED_RETRYABLE, diagnosticMessage = result.note),
                        deliveryUncertain = result.uncertain))
                }
            }
        }
    }

    suspend fun recover(space: String) = store.write(space) {
        // 上次进程可能已提交 DATA，不能仅凭本地状态自动重投。
        all<PendingSend>(RecordKind.OUTBOX).filter { it.job.state == SENDING || it.wasArchivedByLegacyDispatcher() }.forEach {
            val recovered = if (it.isDemo) it.completeDemo() else it.copy(deliveryUncertain = true,
                job = it.job.copy(state = FAILED_RETRYABLE, diagnosticMessage = "投递结果待确认，请先核对服务端"))
            put(RecordKind.OUTBOX, it.job.id, recovered)
        }
    }
}

internal fun makePending(draft: ComposeDraft, now: Long, undoSeconds: Int, id: String): PendingSend {
    val scheduled = draft.scheduledEpochMs
    require(scheduled == null || scheduled in (now + 1)..(now + 366L * 86_400_000)) { "定时时间无效" }
    val state = if (scheduled == null) QUEUED_UNDOABLE else SCHEDULED
    val createdLabel = app.omnimail.core.data.protocol.HtmlMailPlainConverter.formatHumanTime(Instant.ofEpochMilli(now))
    val schedLabel = scheduled?.let {
        "定时投递 · " + app.omnimail.core.data.protocol.HtmlMailPlainConverter.formatHumanTime(Instant.ofEpochMilli(it))
    }.orEmpty()
    return PendingSend(OutboxJob(id, draft.spaceId, draft.fromAccountId,
        (draft.to + draft.cc + draft.bcc).joinToString(", ").take(200), draft.subject, state,
        createdLabel, schedLabel,
        undoRemainingSeconds = if (scheduled == null) undoSeconds else 0),
        draft, scheduled ?: (now + undoSeconds * 1000L))
}

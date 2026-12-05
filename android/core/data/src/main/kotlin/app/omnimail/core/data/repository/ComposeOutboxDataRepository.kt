package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.ComposeOutboxRepository
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.db.Records
import app.omnimail.core.data.service.*
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import java.util.UUID

internal class ComposeOutboxDataRepository(
    private val store: RecordStore, private val settings: SettingsDataRepository, private val identity: ReplyIdentity,
    private val now: () -> Long,
    private val attachmentStore: AttachmentBlobStorage = InMemoryAttachmentStore()
) : ComposeOutboxRepository {
    @OptIn(ExperimentalCoroutinesApi::class)
    override fun observeOutboxJobs(spaceId: String) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) { all<PendingSend>(OUTBOX) }
    }.flatMapLatest { pending ->
        flow {
            do {
                val jobs = pending.map { it.display(now()) }
                emit(jobs)
                if (jobs.none { it.undoRemainingSeconds > 0 }) break
                delay(1_000)
            } while (true)
        }
    }.distinctUntilChanged()

    override fun inspectPreSendGuard(draft: ComposeDraft) =
        PreSendInspector.inspect(draft, identity.find(draft.spaceId, draft.replyToMessageId))

    override suspend fun saveDraft(draft: ComposeDraft) {
        PreSendInspector.validate(draft, sending = false)
        store.activeWrite {
            verifyDraft(draft, validateReply = false)
            put(DRAFT, draft.id, draft)
        }
    }

    override suspend fun enqueueSend(draft: ComposeDraft): OutboxJob {
        PreSendInspector.validate(draft, sending = true)
        val undoWindow = settings.snapshot().undoSendWindowSeconds
        return store.activeWrite { enqueue(draft, undoWindow) }
    }

    override suspend fun cancelUndoableOutboxJob(jobId: String): Boolean = store.activeWrite {
        val existing = get<PendingSend>(OUTBOX, jobId)?.takeIf { it.canCancel(now()) } ?: return@activeWrite false
        existing.draft?.let { if (get<ComposeDraft>(DRAFT, it.id) == null) put(DRAFT, it.id, it) }
        delete(OUTBOX, jobId)
        delete(CHAT_SEND, jobId)
        true
    }

    override suspend fun retryFailedOutboxJob(jobId: String): OutboxJob? = store.activeWrite {
        val existing = get<PendingSend>(OUTBOX, jobId)?.takeIf {
            it.job.state == OutboxJobState.FAILED_RETRYABLE && !it.deliveryUncertain && (it.draft != null || it.isDemo)
        } ?: return@activeWrite null
        val account = get<MailAccount>(ACCOUNT, existing.job.accountId) ?: return@activeWrite null
        if (existing.isDemo && account.syncState != SyncHealthState.HEALTHY) return@activeWrite existing.job
        if (account.syncState == SyncHealthState.AUTH_EXPIRED) return@activeWrite existing.job
        val retry = existing.retry(now())
        put(OUTBOX, jobId, retry)
        retry.display(now())
    }

    override suspend fun stageAttachment(
        spaceId: String, fileName: String, mimeType: String, bytes: ByteArray
    ): StagedAttachmentRef = kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
        require(store.known(spaceId) && store.active() == spaceId) { "请先选择有效的工作空间" }
        attachmentStore.stage(spaceId, fileName, mimeType, bytes)
    }

    suspend fun Records.enqueue(draft: ComposeDraft, undoWindow: Int): OutboxJob {
        PreSendInspector.validate(draft, sending = true)
        verifyDraft(draft, validateReply = true)
        val queued = makePending(draft, now(), undoWindow, UUID.randomUUID().toString())
        put(OUTBOX, queued.job.id, queued)
        delete(DRAFT, draft.id)
        return queued.job
    }

    private suspend fun Records.verifyDraft(draft: ComposeDraft, validateReply: Boolean) {
        require(space == draft.spaceId && get<MailAccount>(ACCOUNT, draft.fromAccountId) != null) {
            "发件账号不属于当前空间"
        }
        if (validateReply) {
            val original = draft.replyToMessageId?.let { get<MailMessage>(MESSAGE, it) }
            val result = PreSendInspector.inspect(draft, original?.accountId)
            require(result.identityMismatchWarning.isEmpty()) { result.identityMismatchWarning }
        }
    }
}

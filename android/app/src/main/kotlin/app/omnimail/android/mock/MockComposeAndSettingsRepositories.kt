package app.omnimail.android.mock

import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.model.PreSendGuardResult
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.repository.ComposeOutboxRepository
import app.omnimail.core.contract.repository.SettingsSecurityRepository
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

internal class MockComposeOutboxRepository(
    private val store: MockStateStore
) : ComposeOutboxRepository {

    private val attachmentKeywords = listOf("附件", "附上", "查收文件", "attached", "attachment")

    override fun observeOutboxJobs(spaceId: String): Flow<List<OutboxJob>> {
        return store.outboxJobs.map { list -> list.filter { it.spaceId == spaceId } }
    }

    override fun inspectPreSendGuard(draft: ComposeDraft): PreSendGuardResult {
        val textLower = (draft.subject + "\n" + draft.body).lowercase()
        val mentionsAttachment = attachmentKeywords.any { textLower.contains(it) } &&
            draft.attachmentNames.isEmpty()
        val emptySubject = draft.subject.isBlank()
        val identityHint = if (draft.identityLocked) {
            "当前回复已锁定原收件账号身份，防止跨邮箱身份错发"
        } else ""
        return PreSendGuardResult(
            mentionsAttachmentWithoutFile = mentionsAttachment,
            emptySubject = emptySubject,
            identityMismatchWarning = identityHint
        )
    }

    override suspend fun saveDraft(draft: ComposeDraft) {
        val existing = store.drafts.value.filterNot { it.id == draft.id }
        store.drafts.value = existing + draft
    }

    override suspend fun enqueueSend(draft: ComposeDraft): OutboxJob {
        val undoSeconds = store.settings.value.undoSendWindowSeconds
        val isScheduled = draft.scheduledEpochMs != null
        val job = OutboxJob(
            id = "job-${System.currentTimeMillis()}",
            spaceId = draft.spaceId,
            accountId = draft.fromAccountId,
            recipientSummary = draft.to.joinToString(", ").ifBlank { "未指定收件人" },
            subject = draft.subject.ifBlank { "（无主题）" },
            state = if (isScheduled) OutboxJobState.SCHEDULED else OutboxJobState.QUEUED_UNDOABLE,
            createdTimeLabel = "刚刚",
            scheduledLabel = if (isScheduled) "定时发送已排程" else "",
            undoRemainingSeconds = if (isScheduled) 0 else undoSeconds
        )
        store.outboxJobs.value = listOf(job) + store.outboxJobs.value

        val fromAccount = store.accounts.value.firstOrNull { it.id == draft.fromAccountId }
        val sentPreview = MailMessage(
            id = "sent-${job.id}",
            threadId = draft.replyToMessageId ?: "thr-${job.id}",
            accountId = draft.fromAccountId,
            spaceId = draft.spaceId,
            folder = SystemFolderKind.SENT,
            senderName = fromAccount?.displayName ?: "我",
            senderEmail = fromAccount?.email ?: "me@omnimail.local",
            senderAvatarText = "我",
            senderAvatarHex = fromAccount?.brandColorHex ?: "#2563EB",
            recipients = draft.to,
            cc = draft.cc,
            subject = job.subject,
            snippet = draft.body.take(80),
            bodyPlain = draft.body,
            timestampEpochMs = System.currentTimeMillis(),
            timeLabel = "刚刚",
            isUnread = false
        )
        store.messages.value = listOf(sentPreview) + store.messages.value
        return job
    }

    override suspend fun cancelUndoableOutboxJob(jobId: String): Boolean {
        val target = store.outboxJobs.value.firstOrNull { it.id == jobId } ?: return false
        if (target.state != OutboxJobState.QUEUED_UNDOABLE && target.state != OutboxJobState.SCHEDULED) {
            return false
        }
        store.outboxJobs.value = store.outboxJobs.value.filterNot { it.id == jobId }
        store.messages.value = store.messages.value.filterNot { it.id == "sent-$jobId" }
        return true
    }

    override suspend fun retryFailedOutboxJob(jobId: String): OutboxJob? {
        var updated: OutboxJob? = null
        store.outboxJobs.value = store.outboxJobs.value.map { job ->
            if (job.id == jobId) {
                val next = job.copy(
                    state = OutboxJobState.SENT,
                    diagnosticMessage = "凭据修复后重试投递成功",
                    undoRemainingSeconds = 0
                )
                updated = next
                next
            } else job
        }
        return updated
    }
}

internal class MockSettingsSecurityRepository(
    private val store: MockStateStore
) : SettingsSecurityRepository {

    override fun observeSettings(): Flow<AppSettingsSnapshot> = store.settings

    override suspend fun updateThemeMode(mode: ThemeMode) {
        store.settings.value = store.settings.value.copy(themeMode = mode)
    }

    override suspend fun updateSettings(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot) {
        store.settings.value = transform(store.settings.value)
    }

    override suspend fun putEncryptedSecret(key: String, plainValue: String) {
        if (plainValue.isNotBlank()) {
            store.encryptedSecrets.value = store.encryptedSecrets.value + (key to "enc::aes256gcm")
        }
    }

    override suspend fun hasEncryptedSecret(key: String): Boolean {
        return store.encryptedSecrets.value.containsKey(key)
    }

    override suspend fun clearWorkspaceLocalCache(spaceId: String) {
        store.workspaces.value = store.workspaces.value.map { ws ->
            if (ws.id == spaceId) ws.copy(localCacheMegabytes = 8) else ws
        }
    }
}

package app.omnimail.android.mock

import app.omnimail.core.contract.model.DecryptedAttachmentPayload
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.MailFolderCounter
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.repository.MailRepository
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.map

internal class MockMailRepository(
    private val store: MockStateStore
) : MailRepository {

    override fun observeMessages(
        spaceId: String,
        accountId: String?,
        folder: SystemFolderKind,
        segment: MailFilterSegment
    ): Flow<List<MailMessage>> = store.messages.map { list ->
        list.asSequence()
            .filter { it.spaceId == spaceId }
            .filter { accountId == null || it.accountId == accountId }
            .filter { msg ->
                when (folder) {
                    SystemFolderKind.STARRED -> msg.isStarred && msg.folder != SystemFolderKind.TRASH
                    else -> msg.folder == folder
                }
            }
            .filter { msg ->
                when (segment) {
                    MailFilterSegment.ALL -> true
                    MailFilterSegment.UNREAD -> msg.isUnread
                    MailFilterSegment.STARRED -> msg.isStarred
                    MailFilterSegment.ATTACHMENTS -> msg.attachments.isNotEmpty()
                }
            }
            .sortedByDescending { it.timestampEpochMs }
            .toList()
    }

    override fun observeMessageDetail(messageId: String): Flow<MailMessage?> {
        return store.messages.map { list -> list.firstOrNull { it.id == messageId } }
    }

    override fun observeFolderCounters(
        spaceId: String,
        accountId: String?
    ): Flow<List<MailFolderCounter>> = combine(store.messages, store.outboxJobs, store.drafts) { msgs, outbox, drafts ->
        val spaceMsgs = msgs.filter { it.spaceId == spaceId && (accountId == null || it.accountId == accountId) }
        val spaceOutbox = outbox.filter { it.spaceId == spaceId }
        val spaceDrafts = drafts.filter { it.spaceId == spaceId }

        listOf(
            folderCounter(SystemFolderKind.INBOX, "统一收件箱", spaceMsgs.filter { it.folder == SystemFolderKind.INBOX }),
            MailFolderCounter(SystemFolderKind.STARRED, "星标邮件", spaceMsgs.count { it.isStarred && it.isUnread }, spaceMsgs.count { it.isStarred }),
            folderCounter(SystemFolderKind.SNOOZED, "稍后处理", spaceMsgs.filter { it.folder == SystemFolderKind.SNOOZED }),
            MailFolderCounter(SystemFolderKind.OUTBOX, "待发送队列", spaceOutbox.size, spaceOutbox.size),
            folderCounter(SystemFolderKind.SENT, "已发送", spaceMsgs.filter { it.folder == SystemFolderKind.SENT }),
            MailFolderCounter(SystemFolderKind.DRAFTS, "草稿箱", spaceDrafts.size, spaceDrafts.size),
            folderCounter(SystemFolderKind.NOTIFICATIONS_BOX, "通知收纳匣", spaceMsgs.filter { it.folder == SystemFolderKind.NOTIFICATIONS_BOX }),
            folderCounter(SystemFolderKind.ARCHIVE, "已归档", spaceMsgs.filter { it.folder == SystemFolderKind.ARCHIVE }),
            folderCounter(SystemFolderKind.TRASH, "废纸篓", spaceMsgs.filter { it.folder == SystemFolderKind.TRASH })
        )
    }

    private fun folderCounter(kind: SystemFolderKind, title: String, list: List<MailMessage>) =
        MailFolderCounter(kind, title, list.count { it.isUnread }, list.size)

    override fun observeAttachments(spaceId: String): Flow<List<MailAttachment>> {
        return store.messages.map { list ->
            list.filter { it.spaceId == spaceId }.flatMap { it.attachments }
        }
    }

    override suspend fun searchMessages(query: MailSearchQuery): List<MailMessage> {
        val kw = query.keyword.trim().lowercase()
        return store.messages.value.filter { msg ->
            msg.spaceId == query.spaceId &&
                (query.accountId == null || msg.accountId == query.accountId) &&
                (query.folder == null || msg.folder == query.folder) &&
                (!query.unreadOnly || msg.isUnread) &&
                (!query.starredOnly || msg.isStarred) &&
                (!query.hasAttachmentOnly || msg.attachments.isNotEmpty()) &&
                (!query.vipOnly || msg.isVip) &&
                (kw.isEmpty() || msg.subject.lowercase().contains(kw) ||
                    msg.senderName.lowercase().contains(kw) ||
                    msg.senderEmail.lowercase().contains(kw) ||
                    msg.bodyPlain.lowercase().contains(kw) ||
                    msg.labels.any { it.lowercase().contains(kw.removePrefix("#")) } ||
                    msg.attachments.any { it.fileName.lowercase().contains(kw) })
        }.sortedByDescending { it.timestampEpochMs }
    }

    override suspend fun toggleRead(messageIds: List<String>, markUnread: Boolean) {
        val idSet = messageIds.toSet()
        store.messages.value = store.messages.value.map { msg ->
            if (msg.id in idSet) msg.copy(isUnread = markUnread) else msg
        }
        store.syncWorkspaceUnreadCounters()
    }

    override suspend fun toggleStar(messageId: String) {
        store.messages.value = store.messages.value.map { msg ->
            if (msg.id == messageId) msg.copy(isStarred = !msg.isStarred) else msg
        }
    }

    override suspend fun archiveMessages(messageIds: List<String>) =
        moveMessagesToFolder(messageIds, SystemFolderKind.ARCHIVE)

    override suspend fun snoozeMessages(messageIds: List<String>, untilLabel: String) {
        val idSet = messageIds.toSet()
        store.messages.value = store.messages.value.map { msg ->
            if (msg.id in idSet) {
                store.lastFolderSnapshot[msg.id] = msg.folder
                msg.copy(
                    folder = SystemFolderKind.SNOOZED,
                    isUnread = false,
                    labels = (msg.labels + "稍后·$untilLabel").distinct()
                )
            } else msg
        }
        store.syncWorkspaceUnreadCounters()
    }

    override suspend fun moveToTrash(messageIds: List<String>) =
        moveMessagesToFolder(messageIds, SystemFolderKind.TRASH)

    override suspend fun undoLastMailAction(messageIds: List<String>) {
        val idSet = messageIds.toSet()
        store.messages.value = store.messages.value.map { msg ->
            if (msg.id in idSet) {
                val prev = store.lastFolderSnapshot[msg.id] ?: SystemFolderKind.INBOX
                msg.copy(folder = prev)
            } else msg
        }
        store.syncWorkspaceUnreadCounters()
    }

    override suspend fun refreshSync(spaceId: String, accountId: String?): Int {
        delay(260)
        store.syncWorkspaceUnreadCounters()
        return store.messages.value.count { it.spaceId == spaceId && it.isUnread }
    }

    override suspend fun ensureAttachmentCached(messageId: String, attachmentId: String): MailAttachment? {
        var updated: MailAttachment? = null
        store.messages.value = store.messages.value.map { msg ->
            if (msg.id != messageId) msg else msg.copy(
                attachments = msg.attachments.map { att ->
                    if (att.id != attachmentId) att else att.copy(
                        isCachedLocally = true,
                        safePreviewSummary = att.safePreviewSummary.takeUnless { it.startsWith("点击") } ?: "AES-256-GCM 模拟已缓存"
                    ).also { updated = it }
                }
            )
        }
        return updated
    }

    override suspend fun loadCachedAttachment(messageId: String, attachmentId: String): DecryptedAttachmentPayload? {
        val cached = ensureAttachmentCached(messageId, attachmentId) ?: return null
        val bytes = "OmniMail Mock Preview: ${cached.fileName}\n${cached.safePreviewSummary}".encodeToByteArray()
        return DecryptedAttachmentPayload(cached.id, cached.fileName, cached.mimeType, bytes)
    }

    private fun moveMessagesToFolder(messageIds: List<String>, target: SystemFolderKind) {
        val idSet = messageIds.toSet()
        store.messages.value = store.messages.value.map { msg ->
            if (msg.id in idSet) {
                store.lastFolderSnapshot[msg.id] = msg.folder
                msg.copy(folder = target, isUnread = false)
            } else msg
        }
        store.syncWorkspaceUnreadCounters()
    }
}

package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.model.SystemFolderKind.*
import app.omnimail.core.contract.repository.MailRepository
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.privacy.OtpExtractor
import kotlinx.serialization.Serializable

@Serializable
private data class UndoMail(val before: SystemFolderKind, val after: SystemFolderKind)

internal class MailDataRepository(
    private val store: RecordStore, private val settings: SettingsDataRepository, private val identity: ReplyIdentity,
    private val refresh: suspend (String, String?) -> Int
) : MailRepository {
    override fun observeMessages(
        spaceId: String, accountId: String?, folder: SystemFolderKind, segment: MailFilterSegment
    ) = store.observe {
        searchMessages(MailSearchQuery(
            spaceId = spaceId, accountId = accountId, folder = folder,
            unreadOnly = segment == MailFilterSegment.UNREAD, starredOnly = segment == MailFilterSegment.STARRED,
            hasAttachmentOnly = segment == MailFilterSegment.ATTACHMENTS
        ))
    }

    override fun observeMessageDetail(messageId: String) = store.observe {
        val space = store.active()
        if (!store.known(space)) null else store.read(space) {
            get<MailMessage>(MESSAGE, messageId)?.also { identity.remember(space, it.id, it.accountId) }
        }?.let { mail ->
            if (settings.snapshot().otpAutoExtractEnabled) mail.copy(otpSignal = OtpExtractor.extract(mail))
            else mail.copy(otpSignal = null)
        }
    }

    override fun observeFolderCounters(spaceId: String, accountId: String?) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) {
            val rows = access.search(MailSearchQuery(spaceId = space, accountId = accountId), null)
            SystemFolderKind.entries.map { folder ->
                val matching = rows.filter {
                    if (folder == STARRED) it.isStarred && it.folder !in setOf(SPAM.name, TRASH.name)
                    else it.folder == folder.name
                }
                MailFolderCounter(folder, folderTitles.getValue(folder), matching.count { it.isUnread }, matching.size)
            }
        }
    }

    override fun observeAttachments(spaceId: String) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) { all<MailAttachment>(ATTACHMENT) }
    }

    override suspend fun searchMessages(query: MailSearchQuery): List<MailMessage> =
        if (!store.known(query.spaceId)) emptyList() else store.read(query.spaceId) { messages(query) }

    override suspend fun toggleRead(messageIds: List<String>, markUnread: Boolean) =
        mutate(messageIds) { it.copy(isUnread = markUnread) }

    override suspend fun toggleStar(messageId: String) = mutate(listOf(messageId)) { it.copy(isStarred = !it.isStarred) }
    override suspend fun archiveMessages(messageIds: List<String>) = move(messageIds, ARCHIVE)
    override suspend fun moveToTrash(messageIds: List<String>) = move(messageIds, TRASH)

    override suspend fun snoozeMessages(messageIds: List<String>, untilLabel: String) {
        require(untilLabel.length in 1..60 && untilLabel.none(Char::isISOControl)) { "稍后处理时间无效" }
        move(messageIds, SNOOZED, untilLabel)
    }

    override suspend fun undoLastMailAction(messageIds: List<String>) = store.activeWrite {
        ids(messageIds).forEach { id ->
            val action = get<UndoMail>(UNDO, id) ?: return@forEach
            val message = get<MailMessage>(MESSAGE, id) ?: return@forEach
            if (message.folder == action.after) putMessage(message.copy(folder = action.before), reindex = false)
            delete(UNDO, id)
            delete(META, "snooze:$id")
        }
    }

    override suspend fun refreshSync(spaceId: String, accountId: String?): Int =
        if (!store.known(spaceId) || settings.snapshot().offlineModeSimulated) 0 else refresh(spaceId, accountId)

    private suspend fun mutate(messageIds: List<String>, transform: (MailMessage) -> MailMessage) = store.activeWrite {
        ids(messageIds).forEach { id ->
            get<MailMessage>(MESSAGE, id)?.let { putMessage(transform(it), reindex = false) }
        }
    }

    private suspend fun move(messageIds: List<String>, folder: SystemFolderKind, until: String? = null) =
        store.activeWrite {
            ids(messageIds).forEach { id ->
                val message = get<MailMessage>(MESSAGE, id) ?: return@forEach
                if (message.folder == folder) return@forEach
                put(UNDO, id, UndoMail(message.folder, folder))
                if (until != null) put(META, "snooze:$id", until)
                else delete(META, "snooze:$id")
                putMessage(message.copy(folder = folder), reindex = false)
            }
        }

    private fun ids(ids: List<String>): List<String> {
        require(ids.size <= 1000 && ids.all { it.length in 1..128 }) { "邮件标识无效" }
        return ids.distinct()
    }

    private companion object {
        val folderTitles = mapOf(INBOX to "收件箱", STARRED to "星标", SNOOZED to "稍后处理", SENT to "已发送",
            DRAFTS to "草稿", SystemFolderKind.OUTBOX to "待发送", ARCHIVE to "归档", SPAM to "垃圾邮件", TRASH to "回收站",
            NOTIFICATIONS_BOX to "通知收纳匣")
    }
}

internal class ReplyIdentity {
    private val entries = object : LinkedHashMap<Pair<String, String>, String>(64, 0.75f, true) {
        override fun removeEldestEntry(eldest: MutableMap.MutableEntry<Pair<String, String>, String>?) = size > 64
    }
    @Synchronized fun remember(space: String, id: String, account: String) { entries[space to id] = account }
    @Synchronized fun find(space: String, id: String?) = id?.let { entries[space to it] }
    @Synchronized fun clear() = entries.clear()
}

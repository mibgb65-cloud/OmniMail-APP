package app.omnimail.core.data.db

import androidx.room.withTransaction
import androidx.sqlite.db.SimpleSQLiteQuery
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.db.entity.*

internal class RoomDataEngine(private val open: (String) -> OmniMailDatabase) : DataEngine {
    private val databases = mutableMapOf<String, OmniMailDatabase>()

    override suspend fun <T> transact(space: String, block: suspend RecordAccess.() -> T): T {
        val database = synchronized(databases) { databases.getOrPut(space) { open(space) } }
        return database.withTransaction { RoomRecordAccess(database).block() }
    }
}

private class RoomRecordAccess(private val db: OmniMailDatabase) : RecordAccess {
    private val dao = db.mailbox()

    override suspend fun records(kind: RecordKind, id: String?): List<BlobRecord> {
        val (where, args) = when {
            id != null -> " WHERE id = ?" to arrayOf(kind.key(id))
            kind.prefixed -> " WHERE id >= ? AND id < ?" to arrayOf("${kind.name}:", "${kind.name};")
            else -> "" to emptyArray()
        }
        return dao.records(SimpleSQLiteQuery("SELECT id,payload FROM ${kind.table}$where ORDER BY rowid", args))
            .map { it.copy(id = kind.identity(it.id)) }
    }

    override suspend fun put(kind: RecordKind, id: String, payload: ByteArray) {
        when (kind) {
            RecordKind.WORKSPACE -> dao.put(WorkspaceEntity(id, payload))
            RecordKind.ACCOUNT -> dao.put(MailAccountEntity(id, payload))
            RecordKind.OUTBOX -> dao.put(OutboxJobEntity(id, payload))
            RecordKind.DRAFT -> dao.put(ComposeDraftEntity(id, payload))
            RecordKind.CONTACT -> dao.put(ContactEntity(id, payload))
            RecordKind.EVENT -> dao.put(CalendarEventEntity(id, payload))
            RecordKind.RULE -> dao.put(AutomationRuleEntity(id, payload))
            RecordKind.MESSAGE, RecordKind.ATTACHMENT -> error("邮件与附件必须一起写入")
            else -> dao.put(AuxiliaryEntity(kind.key(id), payload))
        }
    }

    override suspend fun delete(kind: RecordKind, id: String) {
        if (kind == RecordKind.MESSAGE) {
            dao.deleteIndex(id)
            dao.deleteAttachments(id)
        }
        db.openHelper.writableDatabase.execSQL("DELETE FROM ${kind.table} WHERE id = ?", arrayOf(kind.key(id)))
    }

    override suspend fun search(query: MailSearchQuery, match: String?): List<MailMessageEntity> {
        val conditions = mutableListOf("spaceId = ?")
        val args = mutableListOf<Any>(query.spaceId)
        query.accountId?.let { conditions += "accountId = ?"; args += it }
        when (val folder = query.folder) {
            SystemFolderKind.STARRED -> conditions += "isStarred = 1 AND folder NOT IN ('TRASH','SPAM')"
            null -> Unit
            else -> { conditions += "folder = ?"; args += folder.name }
        }
        if (query.unreadOnly) conditions += "isUnread = 1"
        if (query.starredOnly) conditions += "isStarred = 1"
        if (query.hasAttachmentOnly) conditions += "hasAttachment = 1"
        if (query.vipOnly) conditions += "isVip = 1"
        if (match != null) {
            conditions += "id IN (SELECT messageId FROM mail_search WHERE mail_search MATCH ?)"
            args += match
        }
        return dao.search(SimpleSQLiteQuery(
            "SELECT * FROM messages WHERE ${conditions.joinToString(" AND ")} ORDER BY timestamp DESC, id",
            args.toTypedArray()
        ))
    }

    override suspend fun putMessage(
        row: MailMessageEntity, tokens: String?, attachments: List<MailAttachmentEntity>
    ) {
        dao.put(row)
        if (tokens != null) {
            dao.deleteIndex(row.id)
            if (tokens.isNotEmpty()) dao.put(MailSearchEntity(row.id, tokens))
            dao.deleteAttachments(row.id)
            attachments.forEach { dao.put(it) }
        }
    }

    override suspend fun clearMail() {
        dao.clearIndex()
        dao.clearAttachments()
        dao.clearMessages()
    }
}

package app.omnimail.core.data.db

import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.data.db.entity.MailAttachmentEntity
import app.omnimail.core.data.db.entity.MailMessageEntity

internal const val CATALOG = "@catalog"

internal enum class RecordKind(val table: String, val prefixed: Boolean = false) {
    WORKSPACE("workspaces"), ACCOUNT("accounts"), MESSAGE("messages"), ATTACHMENT("attachments"),
    OUTBOX("outbox"), DRAFT("drafts"), CONTACT("contacts"), EVENT("calendar_events"),
    RULE("automation_rules"), META("documents", true), UNDO("documents", true),
    THREAD("documents", true), BUBBLE("documents", true), CHAT_SEND("documents", true), DUPLICATE("documents", true),
    SUBSCRIPTION("documents", true), AGENT("documents", true), VACATION("documents", true);

    fun key(id: String): String = if (prefixed) "$name:$id" else id
    fun identity(key: String): String = if (prefixed) key.substringAfter(':') else key
}

internal data class BlobRecord(val id: String, val payload: ByteArray)

internal interface DataEngine {
    suspend fun <T> transact(space: String, block: suspend RecordAccess.() -> T): T
}

internal interface RecordAccess {
    suspend fun records(kind: RecordKind, id: String?): List<BlobRecord>
    suspend fun put(kind: RecordKind, id: String, payload: ByteArray)
    suspend fun delete(kind: RecordKind, id: String)
    suspend fun search(query: MailSearchQuery, match: String?): List<MailMessageEntity>
    suspend fun putMessage(row: MailMessageEntity, tokens: String?, attachments: List<MailAttachmentEntity>)
    suspend fun clearMail()
}

package app.omnimail.core.data

import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.db.*
import app.omnimail.core.data.db.entity.MailAttachmentEntity
import app.omnimail.core.data.db.entity.MailMessageEntity
import app.omnimail.core.data.repository.SettingsStorage
import app.omnimail.core.data.security.RowCipher
import app.omnimail.core.data.security.aesKey
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import javax.crypto.spec.SecretKeySpec

internal class MemorySettings : SettingsStorage {
    override val values = MutableStateFlow(AppSettingsSnapshot())
    override suspend fun update(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot) {
        values.update(transform)
    }
}

internal fun memoryStore(seed: Boolean = true, now: () -> Long = System::currentTimeMillis): RecordStore {
    val cipher = aesKey()
    return RecordStore(MemoryEngine(), RowCipher { cipher },
        PrivateSearchIndex { SecretKeySpec(ByteArray(32) { 5 }, "HmacSHA256") }, seed, now)
}

private class MemoryEngine : DataEngine {
    private val bySpace = mutableMapOf<String, MemoryRecords>()
    private val gate = Mutex()
    override suspend fun <T> transact(space: String, block: suspend RecordAccess.() -> T): T = gate.withLock {
        val next = bySpace[space]?.copy() ?: MemoryRecords()
        next.block().also { bySpace[space] = next }
    }
}

private class MemoryRecords(
    private val documents: MutableMap<Pair<RecordKind, String>, ByteArray> = linkedMapOf(),
    private val mail: MutableMap<String, MailMessageEntity> = linkedMapOf(),
    private val index: MutableMap<String, String> = linkedMapOf(),
    private val attachments: MutableMap<String, MailAttachmentEntity> = linkedMapOf()
) : RecordAccess {
    fun copy() = MemoryRecords(documents.toMutableMap(), mail.toMutableMap(), index.toMutableMap(),
        attachments.toMutableMap())

    override suspend fun records(kind: RecordKind, id: String?): List<BlobRecord> {
        val values = when (kind) {
            RecordKind.MESSAGE -> mail.mapValues { it.value.payload }
            RecordKind.ATTACHMENT -> attachments.mapValues { it.value.payload }
            else -> documents.filterKeys { it.first == kind }.mapKeys { it.key.second }
        }
        return values.filterKeys { id == null || it == id }.map { BlobRecord(it.key, it.value) }
    }

    override suspend fun put(kind: RecordKind, id: String, payload: ByteArray) {
        documents[kind to id] = payload
    }

    override suspend fun delete(kind: RecordKind, id: String) {
        if (kind == RecordKind.MESSAGE) {
            mail.remove(id)
            index.remove(id)
            attachments.values.removeAll { it.messageId == id }
        } else documents.remove(kind to id)
    }

    override suspend fun search(query: MailSearchQuery, match: String?): List<MailMessageEntity> =
        mail.values.filter {
            it.spaceId == query.spaceId && (query.accountId == null || query.accountId == it.accountId) &&
                when (val folder = query.folder) {
                    SystemFolderKind.STARRED -> it.isStarred && it.folder !in setOf("SPAM", "TRASH")
                    null -> true
                    else -> folder.name == it.folder
                } &&
                (!query.unreadOnly || it.isUnread) && (!query.starredOnly || it.isStarred) &&
                (!query.vipOnly || it.isVip) && (!query.hasAttachmentOnly || it.hasAttachment) &&
                (match == null || index[it.id]?.split(' ')?.containsAll(match.split(' ')) == true)
        }.sortedByDescending { it.timestamp }

    override suspend fun putMessage(
        row: MailMessageEntity, tokens: String?, attachments: List<MailAttachmentEntity>
    ) {
        mail[row.id] = row
        if (tokens != null) {
            index[row.id] = tokens
            this.attachments.values.removeAll { it.messageId == row.id }
            attachments.forEach { this.attachments[it.id] = it }
        }
    }

    override suspend fun clearMail() {
        mail.clear()
        index.clear()
        attachments.clear()
    }
}

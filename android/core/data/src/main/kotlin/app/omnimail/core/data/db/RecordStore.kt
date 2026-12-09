package app.omnimail.core.data.db

import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.data.db.entity.MailAttachmentEntity
import app.omnimail.core.data.db.entity.MailMessageEntity
import app.omnimail.core.data.security.RowCipher
import kotlin.coroutines.CoroutineContext
import kotlin.coroutines.EmptyCoroutineContext
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json

internal class RecordStore(
    private val engine: DataEngine,
    private val cipher: RowCipher,
    private val index: PrivateSearchIndex,
    private val seed: Boolean,
    private val now: () -> Long = System::currentTimeMillis,
    private val ioContext: CoroutineContext = EmptyCoroutineContext
) {
    private val gate = Mutex()
    private val revision = MutableStateFlow(0L)
    @Volatile private var initialized = false

    suspend fun <T> read(space: String, block: suspend Records.() -> T): T = withContext(ioContext) {
        ready()
        raw(space, block)
    }

    suspend fun <T> write(space: String, block: suspend Records.() -> T): T =
        read(space, block).also { revision.update { it + 1 } }

    fun <T> observe(block: suspend () -> T): Flow<T> =
        revision.map { block() }.distinctUntilChanged().flowOn(ioContext)

    suspend fun active(): String = read(CATALOG) { get<String>(RecordKind.META, "active").orEmpty() }

    suspend fun known(space: String): Boolean =
        space.isNotBlank() && space != CATALOG && read(CATALOG) {
            access.records(RecordKind.WORKSPACE, space).isNotEmpty()
        }

    suspend fun <T> activeWrite(block: suspend Records.() -> T): T {
        val space = active()
        require(known(space)) { "请先选择工作空间" }
        return write(space, block)
    }

    private suspend fun ready() {
        if (initialized) return
        gate.withLock {
            if (!initialized) {
                DatabaseSeeder.initialize(seed, now, ::raw)
                initialized = true
            }
        }
    }

    private suspend fun <T> raw(space: String, block: suspend Records.() -> T): T =
        engine.transact(space) { Records(space, this, cipher, index).block() }
}

internal class Records(
    val space: String,
    val access: RecordAccess,
    private val cipher: RowCipher,
    private val index: PrivateSearchIndex
) {
    inline fun <reified T> encode(kind: RecordKind, id: String, value: T): ByteArray =
        seal(kind, id, Json.encodeToString(kotlinx.serialization.serializer<T>(), value))

    inline fun <reified T> decode(kind: RecordKind, record: BlobRecord): T =
        Json.decodeFromString(kotlinx.serialization.serializer<T>(), open(kind, record))

    suspend inline fun <reified T> all(kind: RecordKind): List<T> =
        access.records(kind, null).map { decode(kind, it) }

    suspend inline fun <reified T> get(kind: RecordKind, id: String): T? =
        access.records(kind, id).singleOrNull()?.let { decode(kind, it) }

    suspend inline fun <reified T> put(kind: RecordKind, id: String, value: T) =
        access.put(kind, id, encode(kind, id, value))

    suspend fun delete(kind: RecordKind, id: String) = access.delete(kind, id)

    suspend fun messages(query: MailSearchQuery, terms: List<String> = listOf(query.keyword)): List<MailMessage> {
        require(query.spaceId == space && query.keyword.length <= 256 && terms.size <= 256 &&
            terms.sumOf { it.length } <= 256) { "搜索条件无效" }
        return access.search(query, index.match(space, terms))
            .map { decode<MailMessage>(RecordKind.MESSAGE, BlobRecord(it.id, it.payload)) }
            .filter { index.verifies(it, terms) }
    }

    suspend fun putMessage(value: MailMessage, reindex: Boolean = true) {
        require(value.spaceId == space) { "邮件工作空间不匹配" }
        val row = MailMessageEntity(value.id, space, value.accountId, value.folder.name, value.timestampEpochMs,
            value.isUnread, value.isStarred, value.isVip, value.attachments.isNotEmpty(),
            encode(RecordKind.MESSAGE, value.id, value))
        val attachments = if (reindex) value.attachments.map {
            MailAttachmentEntity(it.id, row.id, encode(RecordKind.ATTACHMENT, it.id, it))
        } else emptyList()
        access.putMessage(row, if (reindex) index.index(space, value) else null, attachments)
    }

    fun seal(kind: RecordKind, id: String, text: String) = cipher.seal(scope(kind, id), text)
    fun open(kind: RecordKind, record: BlobRecord) = cipher.open(scope(kind, record.id), record.payload)
    private fun scope(kind: RecordKind, id: String) = "$space\u0000${kind.name}\u0000$id"
}

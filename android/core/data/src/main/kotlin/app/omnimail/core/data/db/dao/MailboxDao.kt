package app.omnimail.core.data.db.dao

import androidx.room.Dao
import androidx.room.Insert
import androidx.room.OnConflictStrategy
import androidx.room.Query
import androidx.room.RawQuery
import androidx.sqlite.db.SupportSQLiteQuery
import app.omnimail.core.data.db.BlobRecord
import app.omnimail.core.data.db.entity.*

@Dao
internal interface MailboxDao {
    @RawQuery suspend fun records(query: SupportSQLiteQuery): List<BlobRecord>
    @RawQuery suspend fun search(query: SupportSQLiteQuery): List<MailMessageEntity>

    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: WorkspaceEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: MailAccountEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: MailMessageEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: MailAttachmentEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: OutboxJobEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: ComposeDraftEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: ContactEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: CalendarEventEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: AutomationRuleEntity)
    @Insert(onConflict = OnConflictStrategy.REPLACE) suspend fun put(row: AuxiliaryEntity)
    @Insert suspend fun put(row: MailSearchEntity)

    @Query("DELETE FROM mail_search WHERE messageId = :id")
    suspend fun deleteIndex(id: String)
    @Query("DELETE FROM attachments WHERE messageId = :id")
    suspend fun deleteAttachments(id: String)
    @Query("DELETE FROM mail_search") suspend fun clearIndex()
    @Query("DELETE FROM attachments") suspend fun clearAttachments()
    @Query("DELETE FROM messages") suspend fun clearMessages()
}

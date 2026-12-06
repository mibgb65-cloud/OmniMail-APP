package app.omnimail.core.data.db

import android.content.Context
import androidx.room.Database
import androidx.room.Room
import androidx.room.RoomDatabase
import app.omnimail.core.data.db.dao.MailboxDao
import app.omnimail.core.data.db.entity.*
import app.omnimail.core.data.security.diskId
import java.io.File

@Database(
    entities = [
        WorkspaceEntity::class, MailAccountEntity::class, MailMessageEntity::class,
        MailAttachmentEntity::class, OutboxJobEntity::class, ComposeDraftEntity::class,
        ContactEntity::class, CalendarEventEntity::class, AutomationRuleEntity::class,
        AuxiliaryEntity::class, MailSearchEntity::class
    ],
    version = 1, exportSchema = false
)
abstract class OmniMailDatabase : RoomDatabase() {
    internal abstract fun mailbox(): MailboxDao

    companion object {
        fun open(context: Context, spaceId: String): OmniMailDatabase {
            require(spaceId.length in 1..128) { "工作空间标识无效" }
            val root = File(context.noBackupFilesDir, "omni-mailboxes")
            check(root.isDirectory || root.mkdirs()) { "无法创建工作空间存储" }
            return Room.databaseBuilder(
                context.applicationContext, OmniMailDatabase::class.java,
                File(root, "${diskId(spaceId)}.sqlite").absolutePath
            ).build()
        }

        fun inMemory(context: Context): OmniMailDatabase =
            Room.inMemoryDatabaseBuilder(context.applicationContext, OmniMailDatabase::class.java).build()
    }
}

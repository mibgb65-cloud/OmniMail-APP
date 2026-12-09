package app.omnimail.core.data.db.entity

import androidx.room.Entity
import androidx.room.Fts4
import androidx.room.Index
import androidx.room.PrimaryKey

@Entity(tableName = "workspaces")
internal data class WorkspaceEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(tableName = "accounts")
internal data class MailAccountEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(
    tableName = "messages",
    indices = [
        Index("spaceId", "folder", "timestamp"), Index("accountId", "folder", "timestamp"),
        Index("isUnread"), Index("isStarred"), Index("isVip"), Index("hasAttachment")
    ]
)
internal data class MailMessageEntity(
    @PrimaryKey val id: String,
    val spaceId: String,
    val accountId: String,
    val folder: String,
    val timestamp: Long,
    val isUnread: Boolean,
    val isStarred: Boolean,
    val isVip: Boolean,
    val hasAttachment: Boolean,
    val payload: ByteArray
)

@Fts4(notIndexed = ["messageId"])
@Entity(tableName = "mail_search")
internal data class MailSearchEntity(val messageId: String, val tokens: String)

@Entity(tableName = "attachments", indices = [Index("messageId")])
internal data class MailAttachmentEntity(
    @PrimaryKey val id: String, val messageId: String, val payload: ByteArray
)

@Entity(tableName = "outbox")
internal data class OutboxJobEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(tableName = "drafts")
internal data class ComposeDraftEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(tableName = "contacts")
internal data class ContactEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(tableName = "calendar_events")
internal data class CalendarEventEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(tableName = "automation_rules")
internal data class AutomationRuleEntity(@PrimaryKey val id: String, val payload: ByteArray)

@Entity(tableName = "documents")
internal data class AuxiliaryEntity(@PrimaryKey val id: String, val payload: ByteArray)

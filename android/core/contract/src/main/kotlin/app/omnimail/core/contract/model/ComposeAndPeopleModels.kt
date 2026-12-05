package app.omnimail.core.contract.model

import kotlinx.serialization.Serializable

@Serializable
enum class OutboxJobState { QUEUED_UNDOABLE, SCHEDULED, SENDING, FAILED_RETRYABLE, SENT }

@Serializable
data class StagedAttachmentRef(
    val id: String,
    val fileName: String,
    val mimeType: String,
    val sizeBytes: Long,
    val sizeLabel: String
)

@Serializable
data class ComposeDraft(
    val id: String,
    val spaceId: String,
    val fromAccountId: String,
    val identityLocked: Boolean = false,
    val to: List<String> = emptyList(),
    val cc: List<String> = emptyList(),
    val bcc: List<String> = emptyList(),
    val subject: String = "",
    val body: String = "",
    val attachmentNames: List<String> = emptyList(),
    val attachmentRefs: List<StagedAttachmentRef> = emptyList(),
    val scheduledEpochMs: Long? = null,
    val replyToMessageId: String? = null
)

@Serializable
data class PreSendGuardResult(
    val mentionsAttachmentWithoutFile: Boolean,
    val emptySubject: Boolean,
    val identityMismatchWarning: String = ""
)

@Serializable
data class OutboxJob(
    val id: String,
    val spaceId: String,
    val accountId: String,
    val recipientSummary: String,
    val subject: String,
    val state: OutboxJobState,
    val createdTimeLabel: String,
    val scheduledLabel: String = "",
    val diagnosticMessage: String = "",
    val undoRemainingSeconds: Int = 0
)

@Serializable
enum class ChatConversationKind { DIRECT, GROUP_DISCUSSION, SUBSCRIPTION_DIGEST }

@Serializable
data class PeopleChatThread(
    val id: String,
    val spaceId: String,
    val title: String,
    val primaryEmail: String,
    val avatarText: String,
    val avatarHex: String,
    val kind: ChatConversationKind = ChatConversationKind.DIRECT,
    val lastMessagePreview: String,
    val timeLabel: String,
    val unreadCount: Int = 0,
    val isVip: Boolean = false,
    val mergedAliases: List<String> = emptyList(),
    val participantCount: Int = 2
)

@Serializable
data class ChatBubbleMessage(
    val id: String,
    val chatThreadId: String,
    val senderName: String,
    val isOutgoing: Boolean,
    val strippedText: String,
    val subjectTag: String = "",
    val timeLabel: String,
    val hasQuotedOriginal: Boolean = false,
    val attachmentNames: List<String> = emptyList(),
    val sortEpochMs: Long = 0L
)

@Serializable
data class ContactProfile(
    val id: String,
    val spaceId: String,
    val displayName: String,
    val organization: String,
    val primaryEmail: String,
    val aliases: List<String> = emptyList(),
    val avatarText: String,
    val avatarHex: String,
    val isVip: Boolean = false,
    val isBlocked: Boolean = false,
    val interactionCount: Int = 0,
    val lastContactLabel: String = ""
)

@Serializable
data class DuplicateContactCandidate(
    val groupId: String,
    val primaryName: String,
    val emails: List<String>,
    val reason: String,
    val contactIds: List<String>
)

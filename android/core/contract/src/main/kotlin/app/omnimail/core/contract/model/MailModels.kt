package app.omnimail.core.contract.model

import kotlinx.serialization.Serializable

@Serializable
enum class SystemFolderKind {
    INBOX,
    STARRED,
    SNOOZED,
    SENT,
    DRAFTS,
    OUTBOX,
    ARCHIVE,
    SPAM,
    TRASH,
    NOTIFICATIONS_BOX
}

@Serializable
enum class MailFilterSegment { ALL, UNREAD, STARRED, ATTACHMENTS }

@Serializable
enum class SecurityBannerLevel { VERIFIED, TRACKER_BLOCKED, PHISHING_RISK }

@Serializable
data class MailAttachment(
    val id: String,
    val messageId: String,
    val fileName: String,
    val mimeType: String,
    val sizeLabel: String,
    val isCachedLocally: Boolean = true,
    val safePreviewSummary: String = "",
    val remoteFetchLocator: String = ""
)

class DecryptedAttachmentPayload(
    val attachmentId: String,
    val fileName: String,
    val mimeType: String,
    val bytes: ByteArray
)

@Serializable
data class MailOtpSignal(
    val code: String,
    val issuer: String,
    val expiresInSeconds: Int,
    val isExpired: Boolean = false
)

@Serializable
data class CalendarInviteCard(
    val eventId: String,
    val title: String,
    val timeRangeLabel: String,
    val locationLabel: String,
    val organizer: String,
    val conflictHint: String = "",
    val rsvpStatus: RsvpStatus = RsvpStatus.PENDING
)

@Serializable
enum class RsvpStatus { PENDING, ACCEPTED, TENTATIVE, DECLINED }

@Serializable
data class MailMessage(
    val id: String,
    val threadId: String,
    val accountId: String,
    val spaceId: String,
    val folder: SystemFolderKind = SystemFolderKind.INBOX,
    val senderName: String,
    val senderEmail: String,
    val senderAvatarText: String,
    val senderAvatarHex: String,
    val recipients: List<String>,
    val cc: List<String> = emptyList(),
    val subject: String,
    val snippet: String,
    val bodyPlain: String,
    val bodyHtml: String = "",
    val translatedParagraphs: List<String> = emptyList(),
    val timestampEpochMs: Long,
    val timeLabel: String,
    val isUnread: Boolean = true,
    val isStarred: Boolean = false,
    val isVip: Boolean = false,
    val labels: List<String> = emptyList(),
    val attachments: List<MailAttachment> = emptyList(),
    val otpSignal: MailOtpSignal? = null,
    val securityLevel: SecurityBannerLevel = SecurityBannerLevel.VERIFIED,
    val blockedTrackersCount: Int = 0,
    val aiSummaryBullets: List<String> = emptyList(),
    val aiQuickReplies: List<String> = emptyList(),
    val inviteCard: CalendarInviteCard? = null
)

@Serializable
data class MailFolderCounter(
    val folder: SystemFolderKind,
    val title: String,
    val unreadCount: Int,
    val totalCount: Int
)

@Serializable
data class MailSearchQuery(
    val keyword: String = "",
    val spaceId: String,
    val accountId: String? = null,
    val folder: SystemFolderKind? = null,
    val unreadOnly: Boolean = false,
    val starredOnly: Boolean = false,
    val hasAttachmentOnly: Boolean = false,
    val vipOnly: Boolean = false
)

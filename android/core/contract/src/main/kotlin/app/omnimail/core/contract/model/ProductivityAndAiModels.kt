package app.omnimail.core.contract.model

import kotlinx.serialization.Serializable

@Serializable
enum class CalendarSourceKind { ICS_INVITE, AI_EXTRACTED, LOCAL_MANUAL }

@Serializable
data class CalendarAgendaEvent(
    val id: String,
    val spaceId: String,
    val title: String,
    val dateLabel: String,
    val startTimeLabel: String,
    val endTimeLabel: String,
    val location: String,
    val organizer: String,
    val sourceKind: CalendarSourceKind,
    val rsvpStatus: RsvpStatus = RsvpStatus.ACCEPTED,
    val sourceMessageId: String? = null,
    val hasConflict: Boolean = false
)

@Serializable
data class AutomationRule(
    val id: String,
    val spaceId: String,
    val name: String,
    val conditionSummary: String,
    val actionSummary: String,
    val priority: Int,
    val enabled: Boolean = true,
    val matchedLast30Days: Int = 0
)

@Serializable
data class OutOfOfficeConfig(
    val spaceId: String,
    val enabled: Boolean = false,
    val startDateLabel: String = "2026-12-05",
    val endDateLabel: String = "2026-12-08",
    val replySubject: String = "自动回复：休假外出中",
    val replyBody: String = "您好，我目前正在休假，紧急事务请联系团队值班邮箱。本回复遵循 RFC3834 防循环保护。",
    val contactsOnly: Boolean = true
)

@Serializable
data class SubscriptionSenderItem(
    val id: String,
    val senderName: String,
    val senderEmail: String,
    val monthlyCount: Int,
    val supportsOneClickUnsubscribe: Boolean = true,
    val mutedToBox: Boolean = true
)

@Serializable
data class AgentMailEndpointStatus(
    val id: String,
    val providerName: String,
    val address: String,
    val modeLabel: String,
    val dailyQuotaUsed: Int,
    val dailyQuotaLimit: Int,
    val isConnected: Boolean
)

@Serializable
enum class PrivacyGuardDecision { ALLOWED, SOFT_REDACTED_OTP, HARD_BLOCKED_SENSITIVE }

@Serializable
data class AiPrivacyAuditResult(
    val decision: PrivacyGuardDecision,
    val sanitizedText: String,
    val reason: String
)

@Serializable
data class AiCitationAnswer(
    val query: String,
    val answerMarkdown: String,
    val citedSubjects: List<String>,
    val privacyAudit: AiPrivacyAuditResult
)

@Serializable
enum class DraftTonePreset { CONCISE, POLITE, FORMAL, BILINGUAL }

@Serializable
data class AppSettingsSnapshot(
    val themeMode: ThemeMode = ThemeMode.SYSTEM,
    val refreshRatePolicy: RefreshRatePolicy = RefreshRatePolicy.ADAPTIVE_LTPO,
    val backgroundSyncMinutes: Int = 15,
    val defaultInboxView: DefaultInboxView = DefaultInboxView.UNIFIED,
    val biometricLockEnabled: Boolean = false,
    val maskNotificationPreview: Boolean = true,
    val offlineModeSimulated: Boolean = false,
    val syncWindowDays: Int = 90,
    val backfillIncludeSpamTrash: Boolean = false,
    val workspaceProxyMode: ProxyMode = ProxyMode.SYSTEM,
    val swipeRightActionLabel: String = "归档",
    val swipeLeftActionLabel: String = "稍后处理",
    val undoSendWindowSeconds: Int = 10,
    val mailSignature: String = "发自 OmniMail Android · 本地加密优先",
    val aiGatewayProvider: String = "DeepSeek / BYOK 本地网关",
    val aiAutoSummaryEnabled: Boolean = false,
    val otpAutoExtractEnabled: Boolean = true,
    val translationEngineLabel: String = "内置免密脱敏翻译"
)

package app.omnimail.core.contract.repository

import app.omnimail.core.contract.model.AgentMailEndpointStatus
import app.omnimail.core.contract.model.AiCitationAnswer
import app.omnimail.core.contract.model.AiPrivacyAuditResult
import app.omnimail.core.contract.model.AutomationRule
import app.omnimail.core.contract.model.CalendarAgendaEvent
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.contract.model.ChatBubblePage
import app.omnimail.core.contract.model.ContactProfile
import app.omnimail.core.contract.model.DraftTonePreset
import app.omnimail.core.contract.model.DuplicateContactCandidate
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.OutOfOfficeConfig
import app.omnimail.core.contract.model.PeopleChatThread
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SubscriptionSenderItem
import kotlinx.coroutines.flow.Flow

interface PeopleContactsRepository {
    fun observePeopleThreads(spaceId: String): Flow<List<PeopleChatThread>>
    fun observeChatBubbles(chatThreadId: String): Flow<List<ChatBubbleMessage>>
    suspend fun loadChatBubblesPage(
        chatThreadId: String,
        beforeCursor: String? = null,
        limit: Int? = null
    ): ChatBubblePage = ChatBubblePage()
    suspend fun backfillContactHistory(spaceId: String, chatThreadId: String): Int = 0
    fun observeContacts(spaceId: String): Flow<List<ContactProfile>>
    fun observeDuplicateCandidates(spaceId: String): Flow<List<DuplicateContactCandidate>>
    suspend fun sendChatReply(chatThreadId: String, fromAccountId: String, text: String): ChatBubbleMessage
    suspend fun toggleVip(contactId: String)
    suspend fun toggleBlocked(contactId: String)
    suspend fun mergeDuplicateGroup(groupId: String): Boolean
}

interface CalendarRulesRepository {
    fun observeAgendaEvents(spaceId: String): Flow<List<CalendarAgendaEvent>>
    fun observeAutomationRules(spaceId: String): Flow<List<AutomationRule>>
    fun observeOutOfOffice(spaceId: String): Flow<OutOfOfficeConfig>
    fun observeSubscriptions(spaceId: String): Flow<List<SubscriptionSenderItem>>
    fun observeAgentMailStatuses(spaceId: String): Flow<List<AgentMailEndpointStatus>>
    suspend fun respondToInvite(eventId: String, status: RsvpStatus)
    suspend fun extractScheduleFromMail(message: MailMessage): CalendarAgendaEvent
    suspend fun toggleAutomationRule(ruleId: String, enabled: Boolean)
    suspend fun updateOutOfOffice(config: OutOfOfficeConfig)
    suspend fun unsubscribeSender(senderId: String)
}

interface AiAssistantRepository {
    fun auditMailPrivacy(message: MailMessage, allowSoftOtpRedaction: Boolean = false): AiPrivacyAuditResult
    suspend fun summarizeMessage(message: MailMessage, allowSoftOtpRedaction: Boolean = false): List<String>
    suspend fun translateMessage(message: MailMessage, targetLanguage: String = "zh-CN"): List<String>
    suspend fun askAcrossMailbox(spaceId: String, question: String): AiCitationAnswer
    suspend fun refineDraftBody(originalDraft: String, tone: DraftTonePreset): String
}

interface OmniMailRepositoryBundle {
    val workspaceAccounts: WorkspaceAccountRepository
    val mail: MailRepository
    val composeOutbox: ComposeOutboxRepository
    val peopleContacts: PeopleContactsRepository
    val calendarRules: CalendarRulesRepository
    val aiAssistant: AiAssistantRepository
    val settingsSecurity: SettingsSecurityRepository
}

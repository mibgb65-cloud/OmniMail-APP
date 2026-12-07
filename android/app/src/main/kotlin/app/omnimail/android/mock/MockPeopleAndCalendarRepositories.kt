package app.omnimail.android.mock

import app.omnimail.core.contract.model.AgentMailEndpointStatus
import app.omnimail.core.contract.model.AutomationRule
import app.omnimail.core.contract.model.CalendarAgendaEvent
import app.omnimail.core.contract.model.CalendarSourceKind
import app.omnimail.core.contract.model.ChatBubbleMessage
import app.omnimail.core.contract.model.ChatBubblePage
import app.omnimail.core.contract.model.ContactProfile
import app.omnimail.core.contract.model.DuplicateContactCandidate
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.OutOfOfficeConfig
import app.omnimail.core.contract.model.PeopleChatThread
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SubscriptionSenderItem
import app.omnimail.core.contract.repository.CalendarRulesRepository
import app.omnimail.core.contract.repository.PeopleContactsRepository
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

internal class MockPeopleContactsRepository(
    private val store: MockStateStore
) : PeopleContactsRepository {

    override fun observePeopleThreads(spaceId: String): Flow<List<PeopleChatThread>> =
        store.peopleThreads.map { list -> list.filter { it.spaceId == spaceId } }

    override fun observeChatBubbles(chatThreadId: String): Flow<List<ChatBubbleMessage>> =
        store.chatBubbles.map { list -> list.filter { it.chatThreadId == chatThreadId } }

    override suspend fun loadChatBubblesPage(
        chatThreadId: String,
        beforeCursor: String?,
        limit: Int?
    ): ChatBubblePage {
        val full = store.chatBubbles.value.filter { it.chatThreadId == chatThreadId }
            .mapIndexed { idx, b -> if (b.sortEpochMs == 0L) b.copy(sortEpochMs = (idx + 1).toLong()) else b }
        val pageSize = (limit ?: 50).coerceIn(1, 200)
        val candidates = if (beforeCursor.isNullOrBlank()) full else {
            val cid = beforeCursor.substringAfter(':', beforeCursor)
            val pos = full.indexOfFirst { it.id == cid }
            if (pos >= 0) full.subList(0, pos) else full
        }
        val slice = candidates.takeLast(pageSize)
        val more = candidates.size > slice.size
        return ChatBubblePage(
            items = slice,
            nextCursor = if (more && slice.isNotEmpty()) "${slice.first().sortEpochMs}:${slice.first().id}" else null,
            hasMoreLocal = more,
            totalLocalCount = full.size,
            canBackfillRemote = false
        )
    }

    override fun observeContacts(spaceId: String): Flow<List<ContactProfile>> =
        store.contacts.map { list -> list.filter { it.spaceId == spaceId } }

    override fun observeDuplicateCandidates(spaceId: String): Flow<List<DuplicateContactCandidate>> =
        store.duplicates

    override suspend fun sendChatReply(
        chatThreadId: String,
        fromAccountId: String,
        text: String
    ): ChatBubbleMessage {
        val clean = text.trim().ifBlank { "收到，稍后同步详情。" }
        val bubble = ChatBubbleMessage(
            id = "bub-${System.currentTimeMillis()}",
            chatThreadId = chatThreadId,
            senderName = "陆砚（我）",
            isOutgoing = true,
            strippedText = clean,
            subjectTag = "快捷邮件气泡回复",
            timeLabel = "刚刚"
        )
        store.chatBubbles.value = store.chatBubbles.value + bubble
        store.peopleThreads.value = store.peopleThreads.value.map { thr ->
            if (thr.id == chatThreadId) {
                thr.copy(lastMessagePreview = clean, timeLabel = "刚刚", unreadCount = 0)
            } else thr
        }
        return bubble
    }

    override suspend fun toggleVip(contactId: String) {
        var targetEmail: String? = null
        var newVip = false
        store.contacts.value = store.contacts.value.map { c ->
            if (c.id == contactId) {
                targetEmail = c.primaryEmail
                newVip = !c.isVip
                c.copy(isVip = newVip)
            } else c
        }
        targetEmail?.let { email ->
            store.messages.value = store.messages.value.map { m ->
                if (m.senderEmail == email) m.copy(isVip = newVip) else m
            }
            store.peopleThreads.value = store.peopleThreads.value.map { t ->
                if (t.primaryEmail == email) t.copy(isVip = newVip) else t
            }
        }
    }

    override suspend fun toggleBlocked(contactId: String) {
        store.contacts.value = store.contacts.value.map { c ->
            if (c.id == contactId) c.copy(isBlocked = !c.isBlocked) else c
        }
    }

    override suspend fun mergeDuplicateGroup(groupId: String): Boolean {
        val candidate = store.duplicates.value.firstOrNull { it.groupId == groupId } ?: return false
        store.contacts.value = store.contacts.value.map { c ->
            if (c.id in candidate.contactIds) {
                c.copy(aliases = (c.aliases + candidate.emails).distinct() - c.primaryEmail)
            } else c
        }
        store.duplicates.value = store.duplicates.value.filterNot { it.groupId == groupId }
        return true
    }
}

internal class MockCalendarRulesRepository(
    private val store: MockStateStore
) : CalendarRulesRepository {

    override fun observeAgendaEvents(spaceId: String): Flow<List<CalendarAgendaEvent>> =
        store.agendaEvents.map { list -> list.filter { it.spaceId == spaceId } }

    override fun observeAutomationRules(spaceId: String): Flow<List<AutomationRule>> =
        store.automationRules.map { list -> list.filter { it.spaceId == spaceId }.sortedBy { it.priority } }

    override fun observeOutOfOffice(spaceId: String): Flow<OutOfOfficeConfig> =
        store.outOfOfficeMap.map { map -> map[spaceId] ?: OutOfOfficeConfig(spaceId) }

    override fun observeSubscriptions(spaceId: String): Flow<List<SubscriptionSenderItem>> =
        store.subscriptions

    override fun observeAgentMailStatuses(spaceId: String): Flow<List<AgentMailEndpointStatus>> =
        store.agentStatuses

    override suspend fun respondToInvite(eventId: String, status: RsvpStatus) {
        store.agendaEvents.value = store.agendaEvents.value.map { evt ->
            if (evt.id == eventId) evt.copy(rsvpStatus = status) else evt
        }
        store.messages.value = store.messages.value.map { msg ->
            val card = msg.inviteCard
            if (card != null && card.eventId == eventId) {
                msg.copy(inviteCard = card.copy(rsvpStatus = status))
            } else msg
        }
    }

    override suspend fun extractScheduleFromMail(message: MailMessage): CalendarAgendaEvent {
        val existing = store.agendaEvents.value.firstOrNull { it.sourceMessageId == message.id }
        if (existing != null) return existing
        val created = CalendarAgendaEvent(
            id = "evt-${System.currentTimeMillis()}",
            spaceId = message.spaceId,
            title = "AI 提取：${message.subject.take(24)}",
            dateLabel = "2026-12-05",
            startTimeLabel = "15:00",
            endTimeLabel = "15:45",
            location = "端侧自动提取 · 待确认地点",
            organizer = message.senderEmail,
            sourceKind = CalendarSourceKind.AI_EXTRACTED,
            rsvpStatus = RsvpStatus.TENTATIVE,
            sourceMessageId = message.id
        )
        store.agendaEvents.value = listOf(created) + store.agendaEvents.value
        return created
    }

    override suspend fun toggleAutomationRule(ruleId: String, enabled: Boolean) {
        store.automationRules.value = store.automationRules.value.map { r ->
            if (r.id == ruleId) r.copy(enabled = enabled) else r
        }
    }

    override suspend fun updateOutOfOffice(config: OutOfOfficeConfig) {
        store.outOfOfficeMap.value = store.outOfOfficeMap.value + (config.spaceId to config)
    }

    override suspend fun unsubscribeSender(senderId: String) {
        store.subscriptions.value = store.subscriptions.value.filterNot { it.id == senderId }
    }
}

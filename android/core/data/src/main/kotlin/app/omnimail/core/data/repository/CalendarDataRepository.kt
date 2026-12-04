package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.CalendarRulesRepository
import app.omnimail.core.data.db.RecordKind
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.security.diskId
import app.omnimail.core.data.service.IcsParser
import java.time.LocalDate

internal class CalendarDataRepository(private val store: RecordStore) : CalendarRulesRepository {
    override fun observeAgendaEvents(spaceId: String) = observe<CalendarAgendaEvent>(spaceId, EVENT)
    override fun observeAutomationRules(spaceId: String) = observe<AutomationRule>(spaceId, RULE)
    override fun observeSubscriptions(spaceId: String) = observe<SubscriptionSenderItem>(spaceId, SUBSCRIPTION)
    override fun observeAgentMailStatuses(spaceId: String) = observe<AgentMailEndpointStatus>(spaceId, AGENT)
    override fun observeOutOfOffice(spaceId: String) = store.observe {
        if (!store.known(spaceId)) OutOfOfficeConfig(spaceId) else store.read(spaceId) {
            get<OutOfOfficeConfig>(VACATION, "config") ?: OutOfOfficeConfig(spaceId)
        }
    }

    override suspend fun respondToInvite(eventId: String, status: RsvpStatus) = store.activeWrite {
        val event = get<CalendarAgendaEvent>(EVENT, eventId) ?: return@activeWrite
        put(EVENT, eventId, event.copy(rsvpStatus = status))
        event.sourceMessageId?.let { get<MailMessage>(MESSAGE, it) }?.let { mail ->
            val card = mail.inviteCard
            if (card?.eventId == eventId) putMessage(mail.copy(inviteCard = card.copy(rsvpStatus = status)), false)
        }
        Unit
    }

    override suspend fun extractScheduleFromMail(message: MailMessage): CalendarAgendaEvent = store.activeWrite {
        require(message.spaceId == space && message.id.length in 1..128) { "邮件不属于当前空间" }
        val mail = get<MailMessage>(MESSAGE, message.id) ?: error("邮件不存在")
        val card = mail.inviteCard
        card?.let { get<CalendarAgendaEvent>(EVENT, it.eventId) }?.let { return@activeWrite it }
        val ics = IcsParser.parse(space, mail.bodyPlain.take(262_144), mail.id).firstOrNull()
        val date = localDate.find(mail.bodyPlain)?.value?.let {
            runCatching { LocalDate.parse(it).toString() }.getOrNull()
        }.orEmpty()
        val times = localTime.findAll(mail.bodyPlain.take(262_144)).take(2).map { it.value }.toList()
        require(ics != null || card != null || date.isNotEmpty() && times.isNotEmpty()) { "邮件里未找到明确的日程时间" }
        val event = ics ?: CalendarAgendaEvent(card?.eventId ?: "local-${diskId("$space:${mail.id}")}", space,
            card?.title ?: mail.subject, date, times.firstOrNull().orEmpty(),
            times.getOrNull(1).orEmpty(), card?.locationLabel.orEmpty(), card?.organizer ?: mail.senderEmail,
            if (card == null) CalendarSourceKind.AI_EXTRACTED else CalendarSourceKind.ICS_INVITE,
            card?.rsvpStatus ?: RsvpStatus.PENDING, mail.id)
        get<CalendarAgendaEvent>(EVENT, event.id)?.let { return@activeWrite it }
        val conflict = event.dateLabel.isNotEmpty() && event.startTimeLabel.isNotEmpty() &&
            all<CalendarAgendaEvent>(EVENT).any {
                it.dateLabel == event.dateLabel && it.rsvpStatus != RsvpStatus.DECLINED &&
                    it.startTimeLabel < event.endTimeLabel && event.startTimeLabel < it.endTimeLabel
            }
        event.copy(hasConflict = conflict || card?.conflictHint?.isNotBlank() == true).also { put(EVENT, it.id, it) }
    }

    override suspend fun toggleAutomationRule(ruleId: String, enabled: Boolean) = store.activeWrite {
        get<AutomationRule>(RULE, ruleId)?.let { put(RULE, ruleId, it.copy(enabled = enabled)) }
        Unit
    }

    override suspend fun updateOutOfOffice(config: OutOfOfficeConfig) {
        require(config.replySubject.length in 1..200 && config.replySubject.none(Char::isISOControl) &&
            config.replyBody.length in 1..10_000 && config.startDateLabel.length == 10 && config.endDateLabel.length == 10 &&
            runCatching { LocalDate.parse(config.startDateLabel) <= LocalDate.parse(config.endDateLabel) }.getOrDefault(false)) {
            "休假时间或回复内容无效"
        }
        store.activeWrite {
            require(space == config.spaceId) { "休假设置不属于当前空间" }
            put(VACATION, "config", config)
        }
    }

    override suspend fun unsubscribeSender(senderId: String) = store.activeWrite {
        // 当前契约没有 List-Unsubscribe URL 或用户确认令牌，不能替用户发送外部退订请求。
        delete(SUBSCRIPTION, senderId)
    }

    private inline fun <reified T> observe(space: String, kind: RecordKind) = store.observe {
        if (!store.known(space)) emptyList() else store.read(space) { all<T>(kind) }
    }

    private companion object {
        val localDate = Regex("""\b\d{4}-\d{2}-\d{2}\b""")
        val localTime = Regex("""\b(?:[01]\d|2[0-3]):[0-5]\d\b""")
    }
}

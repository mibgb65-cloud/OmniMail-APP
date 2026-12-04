package app.omnimail.core.data.service

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.security.diskId
import java.time.LocalDate
import java.time.LocalDateTime
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.ResolverStyle
import java.util.Locale

object IcsParser {
    private val dateTime = DateTimeFormatter.ofPattern("uuuuMMdd'T'HHmmss").withResolverStyle(ResolverStyle.STRICT)
    private val timeLabel = DateTimeFormatter.ofPattern("HH:mm")
    private val escapes = Regex("""\\([nN,;\\])""")
    private val unfolded = Regex("\\r?\\n[ \\t]")

    fun parse(spaceId: String, ics: String, sourceMessageId: String? = null): List<CalendarAgendaEvent> {
        require(spaceId.length in 1..128 && ics.length <= 262_144) { "日历输入超出允许范围" }
        val lines = unfolded.replace(ics, "").lineSequence()
        var event: MutableMap<String, Pair<String, String>>? = null
        val result = mutableListOf<CalendarAgendaEvent>()
        for (line in lines) {
            when (line.uppercase(Locale.ROOT)) {
                "BEGIN:VEVENT" -> event = linkedMapOf()
                "END:VEVENT" -> {
                    event?.let { build(spaceId, sourceMessageId, it) }?.let(result::add)
                    event = null
                    if (result.size >= 100) break
                }
                else -> {
                    if (event == null || ':' !in line || line.length > 8192) continue
                    val key = line.substringBefore(':')
                    event.putIfAbsent(key.substringBefore(';').uppercase(Locale.ROOT), key to line.substringAfter(':'))
                }
            }
        }
        return result
    }

    private fun build(space: String, messageId: String?, fields: Map<String, Pair<String, String>>): CalendarAgendaEvent? {
        fun field(name: String) = fields[name]?.second.orEmpty()
        val uid = field("UID").takeIf { it.length in 1..1024 } ?: return null
        val start = fields["DTSTART"]?.let(::date) ?: return null
        val end = fields["DTEND"]?.let { date(it) ?: return null } ?: start
        if (end.isBefore(start)) return null
        val rawOrganizer = field("ORGANIZER")
        val organizer = rawOrganizer.substringAfter(':', rawOrganizer).takeIf(InputBoundaryValidator::email).orEmpty()
        return CalendarAgendaEvent("ics-${diskId("$space\u0000$uid")}", space, text(field("SUMMARY")).ifBlank { "未命名日程" },
            start.toLocalDate().toString(), start.format(timeLabel), end.format(timeLabel),
            text(field("LOCATION")), organizer, CalendarSourceKind.ICS_INVITE, RsvpStatus.PENDING, messageId)
    }

    private fun date(field: Pair<String, String>): LocalDateTime? = runCatching {
        val (parameters, value) = field
        when {
            value.length == 8 -> LocalDate.parse(value, DateTimeFormatter.BASIC_ISO_DATE).atStartOfDay()
            value.endsWith("Z") -> LocalDateTime.parse(value.dropLast(1), dateTime).atOffset(ZoneOffset.UTC)
                .atZoneSameInstant(ZoneId.systemDefault()).toLocalDateTime()
            else -> {
                val local = LocalDateTime.parse(value, dateTime)
                val tz = parameters.split(';').firstOrNull { it.startsWith("TZID=", ignoreCase = true) }
                    ?.substringAfter('=')?.trim('"')
                if (tz == null) local else local.atZone(ZoneId.of(tz)).withZoneSameInstant(ZoneId.systemDefault()).toLocalDateTime()
            }
        }
    }.getOrNull()

    private fun text(raw: String) = escapes.replace(raw) {
        if (it.groupValues[1].equals("n", true)) " " else it.groupValues[1]
    }.filterNot(Char::isISOControl).take(500)
}

object VacationLoopGuard {
    private val automaticPrecedence = setOf("bulk", "list", "junk")
    fun mayReply(
        config: OutOfOfficeConfig, headers: Map<String, String>, envelopeSender: String,
        isContact: Boolean, date: LocalDate, previouslyReplied: Boolean
    ): Boolean {
        if (!config.enabled || previouslyReplied || config.contactsOnly && !isContact ||
            !InputBoundaryValidator.email(envelopeSender)) return false
        val normalized = headers.entries.associate { it.key.lowercase(Locale.ROOT) to it.value.trim() }
        val autoSubmitted = normalized["auto-submitted"]?.substringBefore(';')?.trim()
        if ((autoSubmitted != null && !autoSubmitted.equals("no", true)) ||
            normalized["precedence"]?.lowercase(Locale.ROOT) in automaticPrecedence ||
            normalized.keys.any { it.startsWith("list-") } ||
            normalized.containsKey("x-auto-response-suppress") ||
            normalized["return-path"] == "<>") return false
        val sender = envelopeSender.substringBefore('@').lowercase(Locale.ROOT)
        if (sender in setOf("mailer-daemon", "postmaster", "noreply", "no-reply")) return false
        return runCatching { date in LocalDate.parse(config.startDateLabel)..LocalDate.parse(config.endDateLabel) }
            .getOrDefault(false)
    }
}

internal object LocalAutomation {
    // 共享契约只含展示文案；不把它作为可执行表达式解析。
    fun apply(ruleId: String, message: MailMessage): MailMessage = when (ruleId) {
        "rule-1" -> if (message.isVip || message.senderEmail.endsWith("@design.studio", true))
            message.copy(isVip = true) else message
        "rule-2" -> if (message.senderEmail.equals("notifications@github.com", true))
            message.copy(folder = SystemFolderKind.NOTIFICATIONS_BOX) else message
        "rule-3" -> if (Regex("发票|invoice", RegexOption.IGNORE_CASE).containsMatchIn(message.subject) &&
            message.attachments.any { it.mimeType.equals("application/pdf", true) })
            message.copy(labels = (message.labels + "财务归档").distinct()) else message
        else -> message
    }
}

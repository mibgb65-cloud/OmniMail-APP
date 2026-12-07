package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.CalendarInviteCard
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SecurityBannerLevel
import java.time.Instant
import java.time.LocalDate
import java.time.LocalDateTime
import java.time.ZoneId
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.util.Locale

/**
 * 真实邮件头安全审计（SPF/DKIM/DMARC）与 `.ics` 日历邀请解析器。
 */
internal object MailHeaderSignalParser {
    private val emailInDisplay = Regex("""[A-Za-z0-9._%+-]+@([A-Za-z0-9.-]+\.[A-Za-z]{2,24})""")
    private val dmarcFail = Regex("""\bdmarc\s*=\s*(?:fail|quarantine|reject)\b""", RegexOption.IGNORE_CASE)
    private val spfFail = Regex("""\bspf\s*=\s*(?:fail|softfail)\b""", RegexOption.IGNORE_CASE)
    private val dkimFail = Regex("""\bdkim\s*=\s*(?:fail|temperror|permerror)\b""", RegexOption.IGNORE_CASE)
    private val icsUnfold = Regex("""\r?\n[ \t]""")
    private val veventBlock = Regex("""(?is)BEGIN:VEVENT\b(.*?)END:VEVENT\b""")
    private val icsUtcFmt = DateTimeFormatter.ofPattern("uuuuMMdd'T'HHmmss'Z'")
    private val icsLocalFmt = DateTimeFormatter.ofPattern("uuuuMMdd'T'HHmmss")
    private val icsDateOnlyFmt = DateTimeFormatter.ofPattern("uuuuMMdd")
    private val displayRangeStartFmt = DateTimeFormatter.ofPattern("MM-dd HH:mm")
    private val displayRangeEndFmt = DateTimeFormatter.ofPattern("HH:mm")

    fun evaluateSecurity(
        headers: Map<String, String>,
        senderDisplayName: String,
        senderEmail: String,
        blockedTrackers: Int
    ): SecurityBannerLevel {
        val auth = buildString {
            append(headers["authentication-results"].orEmpty())
            append(' ')
            append(headers["arc-authentication-results"].orEmpty())
            append(' ')
            append(headers["received-spf"].orEmpty())
        }
        if (dmarcFail.containsMatchIn(auth)) return SecurityBannerLevel.PHISHING_RISK
        if (spfFail.containsMatchIn(auth) && dkimFail.containsMatchIn(auth)) return SecurityBannerLevel.PHISHING_RISK

        val actualDomain = senderEmail.substringAfter('@', "").lowercase(Locale.ROOT)
        val displayDomain = emailInDisplay.find(senderDisplayName)?.groupValues?.get(1)?.lowercase(Locale.ROOT)
        if (!displayDomain.isNullOrBlank() && actualDomain.isNotBlank() &&
            displayDomain != actualDomain && !actualDomain.endsWith(".$displayDomain")
        ) {
            return SecurityBannerLevel.PHISHING_RISK
        }
        return if (blockedTrackers > 0) SecurityBannerLevel.TRACKER_BLOCKED else SecurityBannerLevel.VERIFIED
    }

    fun parseCalendarInvite(
        icsRaw: String?,
        fallbackOrganizer: String,
        fallbackEventSeed: String,
        zone: ZoneId = ZoneId.systemDefault()
    ): CalendarInviteCard? {
        if (icsRaw.isNullOrBlank() || !icsRaw.contains("BEGIN:VEVENT", ignoreCase = true)) return null
        val unfolded = icsUnfold.replace(icsRaw.take(65_536), "")
        val body = veventBlock.find(unfolded)?.groupValues?.get(1) ?: return null
        val props = mutableMapOf<String, String>()
        body.lineSequence().map(String::trim).filter { ':' in it }.forEach { line ->
            val rawKey = line.substringBefore(':')
            val baseKey = rawKey.substringBefore(';').uppercase(Locale.ROOT)
            val value = line.substringAfter(':').trim()
            if (baseKey !in props && value.isNotEmpty()) {
                props[baseKey] = unescapeIcsText(value)
            }
        }
        val summary = props["SUMMARY"]?.take(160)?.ifBlank { null } ?: return null
        val uid = props["UID"]?.filter { it.isLetterOrDigit() || it in "._-@" }?.take(96)
            .orEmpty().ifBlank { "ics-$fallbackEventSeed" }
        val location = props["LOCATION"]?.take(120).orEmpty().ifBlank { "线上或待定地点" }
        val organizer = props["ORGANIZER"]
            ?.removePrefix("mailto:")?.removePrefix("MAILTO:")
            ?.trim()?.take(120).orEmpty().ifBlank { fallbackOrganizer }
        val timeLabel = formatIcsRange(props["DTSTART"], props["DTEND"], zone)
        return CalendarInviteCard(
            eventId = uid,
            title = summary,
            timeRangeLabel = timeLabel,
            locationLabel = location,
            organizer = organizer,
            rsvpStatus = RsvpStatus.PENDING
        )
    }

    private fun formatIcsRange(dtStart: String?, dtEnd: String?, zone: ZoneId): String {
        val start = parseIcsInstant(dtStart, zone) ?: return dtStart?.take(32).orEmpty().ifBlank { "时间待确认" }
        val startZoned = start.atZone(zone)
        val end = parseIcsInstant(dtEnd, zone)?.atZone(zone)
        return if (end != null && end.toLocalDate() == startZoned.toLocalDate()) {
            "${startZoned.format(displayRangeStartFmt)} - ${end.format(displayRangeEndFmt)}"
        } else if (end != null) {
            "${startZoned.format(displayRangeStartFmt)} ~ ${end.format(displayRangeStartFmt)}"
        } else {
            startZoned.format(displayRangeStartFmt)
        }
    }

    private fun parseIcsInstant(raw: String?, zone: ZoneId): Instant? {
        if (raw.isNullOrBlank()) return null
        val token = raw.trim()
        runCatching {
            if (token.endsWith("Z", ignoreCase = true)) {
                return LocalDateTime.parse(token.uppercase(Locale.ROOT), icsUtcFmt).toInstant(ZoneOffset.UTC)
            }
        }
        runCatching { return LocalDateTime.parse(token.take(15), icsLocalFmt).atZone(zone).toInstant() }
        runCatching { return LocalDate.parse(token.take(8), icsDateOnlyFmt).atStartOfDay(zone).toInstant() }
        return null
    }

    private fun unescapeIcsText(value: String): String =
        value.replace("\\n", " ").replace("\\N", " ")
            .replace("\\,", ",").replace("\\;", ";").replace("\\\\", "\\")
            .filterNot(Char::isISOControl).trim()
}

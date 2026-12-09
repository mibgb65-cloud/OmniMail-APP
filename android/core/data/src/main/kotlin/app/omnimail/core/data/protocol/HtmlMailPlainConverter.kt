package app.omnimail.core.data.protocol

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter
import java.util.Locale

/**
 * 纯 HTML 邮件正文安全转纯文本与真实邮件时间戳可读格式化（零脚本执行、保留换行与链接文本）。
 */
internal object HtmlMailPlainConverter {
    private val ignoredBlocks = Regex("(?is)<(script|style|head|svg|noscript)[^>]*>.*?</\\1>")
    private val lineBreakTags = Regex("(?i)<\\s*(?:br\\s*/?|/p|/div|/li|/tr|/h[1-6]|/blockquote|/section)\\s*>")
    private val listBulletTags = Regex("(?i)<\\s*li(?:\\s[^>]*)?>")
    private val allHtmlTags = Regex("(?s)<[^>]+>")
    private val numericEntity = Regex("&#(x?[0-9a-fA-F]{1,6});")
    private val multiSpaces = Regex("[ \\t\\x0B\\f]+")
    private val excessiveNewlines = Regex("\\n{3,}")

    private val fallbackDateFormats = listOf(
        DateTimeFormatter.RFC_1123_DATE_TIME,
        DateTimeFormatter.ofPattern("EEE, d MMM uuuu HH:mm:ss Z (z)", Locale.US),
        DateTimeFormatter.ofPattern("d MMM uuuu HH:mm:ss Z", Locale.US),
        DateTimeFormatter.ofPattern("EEE, d MMM uuuu HH:mm Z", Locale.US)
    )

    private val timeOnlyFmt = DateTimeFormatter.ofPattern("HH:mm")
    private val monthDayFmt = DateTimeFormatter.ofPattern("MM-dd HH:mm")
    private val fullDateFmt = DateTimeFormatter.ofPattern("uuuu-MM-dd")

    fun htmlToPlain(html: String): String {
        if (html.isBlank()) return ""
        val withoutScripts = ignoredBlocks.replace(html, "")
        val withBullets = listBulletTags.replace(withoutScripts, "\n• ")
        val withBreaks = lineBreakTags.replace(withBullets, "\n")
        val stripped = allHtmlTags.replace(withBreaks, " ")
        val unescaped = decodeEntities(stripped)
        return unescaped
            .replace("\r\n", "\n")
            .replace('\r', '\n')
            .lineSequence()
            .map { multiSpaces.replace(it, " ").trim() }
            .joinToString("\n")
            .let { excessiveNewlines.replace(it, "\n\n") }
            .trim()
    }

    fun parseMailDateHeader(raw: String?): Instant? {
        if (raw.isNullOrBlank()) return null
        val cleaned = raw.replace(Regex("\\s*\\([^)]*\\)\\s*$"), "").trim()
        for (fmt in fallbackDateFormats) {
            runCatching { return Instant.from(fmt.parse(cleaned)) }
        }
        return runCatching { ZonedDateTime.parse(cleaned).toInstant() }.getOrNull()
    }

    fun formatHumanTime(instant: Instant, zone: ZoneId = ZoneId.systemDefault(), now: Instant = Instant.now()): String {
        val local = instant.atZone(zone)
        val today: LocalDate = now.atZone(zone).toLocalDate()
        val msgDate = local.toLocalDate()
        return when {
            msgDate == today -> local.format(timeOnlyFmt)
            msgDate == today.minusDays(1) -> "昨天 ${local.format(timeOnlyFmt)}"
            msgDate.year == today.year -> local.format(monthDayFmt)
            else -> local.format(fullDateFmt)
        }
    }

    private fun decodeEntities(input: String): String {
        val named = input
            .replace("&nbsp;", " ", ignoreCase = true)
            .replace("&amp;", "&", ignoreCase = true)
            .replace("&lt;", "<", ignoreCase = true)
            .replace("&gt;", ">", ignoreCase = true)
            .replace("&quot;", "\"", ignoreCase = true)
            .replace("&#39;", "'")
            .replace("&apos;", "'", ignoreCase = true)
            .replace("&mdash;", "—", ignoreCase = true)
            .replace("&ndash;", "–", ignoreCase = true)
            .replace("&hellip;", "…", ignoreCase = true)
        return numericEntity.replace(named) { m ->
            val token = m.groupValues[1]
            val codePoint = if (token.startsWith("x", true)) token.drop(1).toIntOrNull(16) else token.toIntOrNull(10)
            if (codePoint != null && codePoint in 32..0x10FFFF) String(Character.toChars(codePoint)) else ""
        }
    }
}

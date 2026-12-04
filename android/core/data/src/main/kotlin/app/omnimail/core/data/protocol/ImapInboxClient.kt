package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailMessage
import java.io.IOException
import java.time.Instant
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.util.Locale

internal class ImapInboxClient {
    fun fetch(endpoint: MailEndpoints, account: MailAccount, secret: String, days: Int): List<MailMessage> {
        secureSocket(endpoint.imap, endpoint.imapPort).use { socket ->
            val wire = MailWire(socket)
            authenticateImap(wire, account.email, secret, account.provider)
            wire.write("a03 EXAMINE INBOX")
            var generation: String? = null
            if (!wire.imapStatus("a03") { line ->
                uidValidity.find(line)?.let { generation = it.groupValues[1] }
            }) throw IOException()
            val validity = generation ?: throw IOException()
            val since = day.format(Instant.now().minusSeconds(days * 86_400L))
            wire.write("a04 UID SEARCH SINCE $since")
            val ids = readSearch(wire)
            return ids.takeLast(20).mapNotNull { uid -> fetchMail(wire, uid, validity, account) }
        }
    }

    private fun readSearch(wire: MailWire): List<String> {
        var ids = emptyList<String>()
        repeat(64) {
            val line = wire.read(65_536)
            if (line.startsWith("* SEARCH ", true)) {
                ids = line.drop(9).trim().split(' ').filter { uid.matches(it) }
            }
            if (line.startsWith("a04 ", true)) {
                if (!line.startsWith("a04 OK", true)) throw IOException()
                return ids
            }
        }
        throw IOException()
    }

    private fun fetchMail(wire: MailWire, id: String, validity: String, account: MailAccount): MailMessage? {
        wire.write("a05 UID FETCH $id (UID FLAGS INTERNALDATE BODY.PEEK[]<0.32768>)")
        var result: MailMessage? = null
        repeat(64) {
            val line = wire.read()
            if (line.startsWith("a05 ", true)) {
                if (!line.startsWith("a05 OK", true)) throw IOException()
                return result
            }
            val size = literal.find(line)?.groupValues?.get(1)?.toIntOrNull() ?: return@repeat
            val raw = wire.readLiteral(size)
            if (line.startsWith("* ") && line.contains("FETCH", true)) {
                val metadata = wire.read()
                if (!metadata.endsWith(')')) throw IOException()
                val attributes = "$line $metadata"
                if (uidAttribute.find(attributes)?.groupValues?.get(1) == id) {
                    val time = internalDate.find(attributes)?.groupValues?.get(1)
                        ?.let { runCatching { Instant.from(mailDate.parse(it.trim())) }.getOrNull() }
                    result = ImapCachedMessage.parse(raw, account, "$validity:$id", time, attributes.contains("\\Seen", true),
                        attributes.contains("\\Flagged", true))
                }
            }
        }
        throw IOException()
    }

    private companion object {
        val literal = Regex("""\{(\d{1,6})\}$""")
        val uid = Regex("[1-9][0-9]{0,9}")
        val uidValidity = Regex("""\[UIDVALIDITY\s+([0-9]{1,10})]""", RegexOption.IGNORE_CASE)
        val uidAttribute = Regex("""\bUID\s+([0-9]+)\b""", RegexOption.IGNORE_CASE)
        val internalDate = Regex("""\bINTERNALDATE\s+"([^"]+)"""", RegexOption.IGNORE_CASE)
        val day = DateTimeFormatter.ofPattern("dd-MMM-uuuu", Locale.US).withZone(ZoneOffset.UTC)
        val mailDate = DateTimeFormatter.ofPattern("d-MMM-uuuu HH:mm:ss Z", Locale.US)
    }
}

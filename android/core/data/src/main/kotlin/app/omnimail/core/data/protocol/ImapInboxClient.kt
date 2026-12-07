package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.network.ResolvedNetworkRoute
import java.io.IOException
import java.time.Instant
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.util.Locale

internal class ImapInboxClient {
    fun fetch(
        endpoint: MailEndpoints, account: MailAccount, secret: String, days: Int,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): List<MailMessage> {
        secureSocket(endpoint.imap, endpoint.imapPort, route).use { socket ->
            socket.soTimeout = 15_000
            return fetchSession(MailWire(socket, timeoutSeconds = 60L), account, secret, days, endpoint.imap)
        }
    }

    internal fun fetchSession(
        wire: MailWire, account: MailAccount, secret: String, days: Int, imapHost: String = ""
    ): List<MailMessage> {
        authenticateImap(wire, account.email, secret, account.provider, imapHost)
        val validity = examineMailbox(wire, "INBOX")
        var ids = if (days > 0) {
            val since = day.format(Instant.now().minusSeconds(days * 86_400L))
            wire.write("a04 UID SEARCH SINCE $since")
            readSearch(wire, "a04")
        } else emptyList()
        if (ids.isEmpty()) {
            wire.write("a04b UID SEARCH ALL")
            ids = readSearch(wire, "a04b").takeLast(if (days <= 0) 30 else 20)
        }
        return ids.takeLast(30).mapNotNull { id -> fetchMail(wire, id, validity, account) }
    }

    fun fetchAttachment(
        endpoint: MailEndpoints,
        account: MailAccount,
        secret: String,
        locator: String,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): OutboundAttachmentPayload? {
        val parts = locator.split(':')
        if (parts.size != 3) return null
        val (expectedValidity, targetUid, ordinalStr) = parts
        val ordinal = ordinalStr.toIntOrNull() ?: return null
        if (!uid.matches(targetUid) || ordinal !in 0..29) return null
        secureSocket(endpoint.imap, endpoint.imapPort, route).use { socket ->
            socket.soTimeout = 20_000
            val wire = MailWire(socket, timeoutSeconds = 45L)
            authenticateImap(wire, account.email, secret, account.provider, endpoint.imap)
            wire.write("a03 EXAMINE INBOX")
            var generation: String? = null
            if (!wire.imapStatus("a03") { line ->
                uidValidity.find(line)?.let { generation = it.groupValues[1] }
            }) throw IOException()
            if ((generation ?: "1") != expectedValidity) throw IOException("远端邮箱 UIDVALIDITY 已变化")
            wire.write("a06 UID FETCH $targetUid (UID BODY.PEEK[]<0.16777216>)")
            var extracted: OutboundAttachmentPayload? = null
            repeat(96) {
                val line = wire.read()
                if (line.startsWith("a06 ", true)) {
                    if (!line.startsWith("a06 OK", true)) throw IOException()
                    return extracted
                }
                val size = largeLiteral.find(line)?.groupValues?.get(1)?.toIntOrNull() ?: return@repeat
                val raw = wire.readLiteral(size, maxBytes = 16_777_216)
                if (line.startsWith("* ") && line.contains("FETCH", true)) {
                    var metadata = wire.read()
                    var guard = 0
                    while (!metadata.trimEnd().endsWith(')') && guard++ < 8) {
                        metadata += " " + wire.read()
                    }
                    if (uidAttribute.find("$line $metadata")?.groupValues?.get(1) == targetUid) {
                        extracted = ImapCachedMessage.extractAttachmentPart(raw, ordinal)
                    }
                }
            }
            throw IOException()
        }
    }

    internal fun examineMailbox(wire: MailWire, mailboxName: String, tag: String = "a03"): String {
        val safeBox = if (mailboxName == "INBOX") "INBOX" else "\"" + mailboxName.replace("\\", "\\\\").replace("\"", "\\\"") + "\""
        wire.write("$tag EXAMINE $safeBox")
        var generation: String? = null
        if (!wire.imapStatus(tag) { line ->
            uidValidity.find(line)?.let { generation = it.groupValues[1] }
        }) throw IOException()
        return generation ?: "1"
    }

    internal fun readSearch(wire: MailWire, tag: String): List<String> {
        val ids = mutableListOf<String>()
        repeat(160) {
            val line = wire.read(65_536)
            if (line.startsWith("* SEARCH ", true)) {
                ids += line.drop(9).trim().split(Regex("\\s+")).filter { uid.matches(it) }
            }
            if (line.startsWith("$tag ", true)) {
                if (!line.startsWith("$tag OK", true)) throw IOException()
                return ids
            }
        }
        throw IOException()
    }

    internal fun fetchMail(
        wire: MailWire,
        id: String,
        validity: String,
        account: MailAccount,
        folder: SystemFolderKind = SystemFolderKind.INBOX
    ): MailMessage? {
        wire.write("a05 UID FETCH $id (UID FLAGS INTERNALDATE BODY.PEEK[]<0.131072>)")
        var result: MailMessage? = null
        repeat(200) {
            val line = wire.read()
            if (line.startsWith("a05 ", true)) {
                if (!line.startsWith("a05 OK", true)) throw IOException()
                return result
            }
            val size = largeLiteral.find(line)?.groupValues?.get(1)?.toIntOrNull() ?: return@repeat
            val raw = wire.readLiteralCapped(size, keepBytes = 262_144)
            if (line.startsWith("* ") && line.contains("FETCH", true)) {
                var metadata = wire.read()
                var guard = 0
                while (!metadata.trimEnd().endsWith(')') && guard++ < 8) {
                    metadata += " " + wire.read()
                }
                val attributes = "$line $metadata"
                if (uidAttribute.find(attributes)?.groupValues?.get(1) == id) {
                    val time = internalDate.find(attributes)?.groupValues?.get(1)
                        ?.let { runCatching { Instant.from(mailDate.parse(it.trim())) }.getOrNull() }
                    result = runCatching {
                        ImapCachedMessage.parse(raw, account, "$validity:$id", time, attributes.contains("\\Seen", true),
                            attributes.contains("\\Flagged", true))?.copy(folder = folder)
                    }.getOrNull()
                }
            }
        }
        throw IOException()
    }

    internal companion object {
        val largeLiteral = Regex("""\{(\d{1,8})\}$""")
        val uid = Regex("[1-9][0-9]{0,19}")
        val uidValidity = Regex("""\[UIDVALIDITY\s+([0-9]{1,20})]""", RegexOption.IGNORE_CASE)
        val uidAttribute = Regex("""\bUID\s+([0-9]+)\b""", RegexOption.IGNORE_CASE)
        val internalDate = Regex("""\bINTERNALDATE\s+"([^"]+)"""", RegexOption.IGNORE_CASE)
        val day = DateTimeFormatter.ofPattern("dd-MMM-uuuu", Locale.US).withZone(ZoneOffset.UTC)
        val mailDate = DateTimeFormatter.ofPattern("d-MMM-uuuu HH:mm:ss Z", Locale.US)
    }
}

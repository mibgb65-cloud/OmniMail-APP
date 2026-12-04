package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.security.diskId
import java.io.ByteArrayOutputStream
import java.nio.charset.Charset
import java.time.Instant
import java.time.format.DateTimeFormatter
import java.util.Base64
import java.util.Locale

internal object ImapCachedMessage {
    private val encodedWord = Regex("""=\?([\w.-]{1,40})\?([bBqQ])\?([^?]{1,4096})\?=""")
    private val folding = Regex("\\r?\\n[ \\t]+")
    private val mailbox = Regex("<([^<>]{1,254})>")
    private val charset = Regex("""(?i)(?:^|;)\s*charset\s*=\s*"?([-\w.]{1,40})""")
    private val boundary = Regex("""(?i)(?:^|;)\s*boundary\s*=\s*(?:"([^"]{1,100})"|([^;\s]{1,100}))""")
    private val filename = Regex("""(?i)(?:^|;)\s*(?:filename|name)\s*=\s*(?:"([^"]{1,255})"|([^;]{1,255}))""")

    fun parse(bytes: ByteArray, account: MailAccount, uid: String, received: Instant?,
        read: Boolean, starred: Boolean): MailMessage? {
        val content = bytes.toString(Charsets.ISO_8859_1)
        val (headerText, text) = splitHeader(content)
        val headers = headers(headerText)
        val from = decodeWords(headers["from"].orEmpty())
        val address = address(from)
        val sender = from.substringBefore('<').trim().trim('"').take(200).ifBlank {
            address.ifBlank { "未知发件人" }
        }
        val subject = decodeWords(headers["subject"].orEmpty()).filterNot(Char::isISOControl).take(500)
        val body = plain(headers, text, 0).orEmpty().take(16_384)
        val time = received ?: headers["date"]?.let {
            runCatching { Instant.from(DateTimeFormatter.RFC_1123_DATE_TIME.parse(it)) }.getOrNull()
        } ?: return null
        val id = "imap-${diskId("${account.id}:$uid")}"
        val thread = headers["references"]?.substringBefore(' ') ?: headers["in-reply-to"] ?: headers["message-id"] ?: uid
        val attachments = attachmentMetadata(headers, text, 0).take(50).mapIndexed { index, (name, type) ->
            MailAttachment("$id-$index", id, name, type, "未下载", isCachedLocally = false)
        }.toList()
        return MailMessage(id, "imap-${diskId("${account.id}:$thread")}", account.id, account.spaceId,
            senderName = sender, senderEmail = address, senderAvatarText = sender.take(1), senderAvatarHex = "#2563EB",
            recipients = addresses(headers["to"]), cc = addresses(headers["cc"]), subject = subject,
            snippet = body.lineSequence().firstOrNull { it.isNotBlank() }.orEmpty().take(300),
            bodyPlain = body, timestampEpochMs = time.toEpochMilli(), timeLabel = time.toString(),
            isUnread = !read, isStarred = starred, attachments = attachments)
    }

    private fun plain(fields: Map<String, String>, text: String, depth: Int): String? {
        if (depth > 3 || fields["content-disposition"]?.startsWith("attachment", true) == true) return null
        val type = fields["content-type"] ?: "text/plain"
        if (type.startsWith("multipart/", true)) {
            return parts(type, text).firstNotNullOfOrNull { (part, body) -> plain(part, body, depth + 1) }
        }
        if (type.substringBefore(';').trim().lowercase(Locale.ROOT) !in setOf("text/plain", "text/calendar")) return null
        val encoding = fields["content-transfer-encoding"]?.lowercase(Locale.ROOT)
        val data = runCatching {
            when (encoding) {
                "base64" -> Base64.getMimeDecoder().decode(text)
                "quoted-printable" -> quotedPrintable(text)
                else -> text.toByteArray(Charsets.ISO_8859_1)
            }
        }.getOrNull() ?: return null
        return data.toString(findCharset(charset.find(type)?.groupValues?.get(1))).replace("\u0000", "")
    }

    private fun attachmentMetadata(
        fields: Map<String, String>, text: String, depth: Int
    ): Sequence<Pair<String, String>> {
        if (depth > 3) return emptySequence()
        val type = fields["content-type"].orEmpty()
        val disposition = fields["content-disposition"].orEmpty()
        val name = (filename.find(disposition) ?: filename.find(type))
            ?.let { decodeWords(it.groupValues[1].ifBlank { it.groupValues[2] }.trim()) }
            ?.filterNot { it.isISOControl() || it in "/\\" }?.take(255)
        if (!name.isNullOrBlank() || disposition.startsWith("attachment", true))
            return sequenceOf((name ?: "未命名附件") to type.substringBefore(';').take(100).ifBlank { "application/octet-stream" })
        return parts(type, text).flatMap { (part, body) -> attachmentMetadata(part, body, depth + 1) }
    }

    private fun parts(type: String, text: String): Sequence<Pair<Map<String, String>, String>> {
        if (!type.startsWith("multipart/", true)) return emptySequence()
        val divider = boundary.find(type)?.let { it.groupValues[1].ifBlank { it.groupValues[2] } } ?: return emptySequence()
        return text.splitToSequence("--$divider").drop(1).take(20).map {
            val (header, body) = splitHeader(it.trimStart('\r', '\n'))
            headers(header) to body
        }
    }

    private fun headers(text: String): Map<String, String> =
        folding.replace(text, " ").lineSequence().filter { ':' in it }.take(256)
            .associate { it.substringBefore(':').lowercase(Locale.ROOT) to it.substringAfter(':').trim().take(8192) }

    private fun splitHeader(raw: String): Pair<String, String> {
        val separator = if ("\r\n\r\n" in raw) "\r\n\r\n" else "\n\n"
        return raw.substringBefore(separator) to raw.substringAfter(separator, "")
    }

    private fun decodeWords(text: String) = encodedWord.replace(text) { match ->
        val (_, encoding, value) = match.destructured
        runCatching {
            val data = if (encoding.equals("B", true)) Base64.getDecoder().decode(value)
                else quotedPrintable(value.replace('_', ' '))
            data.toString(findCharset(match.groupValues[1]))
        }.getOrDefault("�")
    }

    private fun address(raw: String) = (mailbox.find(raw)?.groupValues?.get(1) ?: raw.trim())
        .takeIf(InputBoundaryValidator::email).orEmpty()

    private fun addresses(raw: String?) = raw.orEmpty().split(',').take(100).map(::address).filter(String::isNotEmpty)
    private fun findCharset(name: String?) = runCatching { Charset.forName(name ?: "UTF-8") }.getOrDefault(Charsets.UTF_8)

    private fun quotedPrintable(text: String): ByteArray {
        val value = text.replace("=\r\n", "").replace("=\n", "")
        val output = ByteArrayOutputStream()
        var index = 0
        while (index < value.length) {
            val byte = if (value[index] == '=' && index + 2 < value.length)
                value.substring(index + 1, index + 3).toIntOrNull(16) else null
            output.write(byte ?: value[index].code)
            index += if (byte == null) 1 else 3
        }
        return output.toByteArray()
    }
}

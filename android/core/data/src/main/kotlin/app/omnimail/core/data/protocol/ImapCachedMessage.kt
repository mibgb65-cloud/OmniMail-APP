package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.security.diskId
import app.omnimail.core.data.service.AttachmentBlobStorage
import java.io.ByteArrayOutputStream
import java.nio.charset.Charset
import java.time.Instant
import java.util.Base64
import java.util.Locale

internal object ImapCachedMessage {
    private val adjacentWords = Regex("""(\?=)\s+(?==\?)""")
    private val encodedWord = Regex("""=\?([\w.-]{1,40})\?([bBqQ])\?([^?]{1,4096})\?=""")
    private val folding = Regex("\\r?\\n[ \\t]+")
    private val mailbox = Regex("<([^<>]{1,254})>")
    private val charset = Regex("""(?i)(?:^|;)\s*charset\s*=\s*"?([-\w.]{1,40})""")
    private val boundary = Regex("""(?i)(?:^|;)\s*boundary\s*=\s*(?:"([^"]{1,100})"|([^;\s]{1,100}))""")
    private val filename = Regex("""(?i)(?:^|;)\s*(?:filename|name)\s*=\s*(?:"([^"]{1,255})"|([^;]{1,255}))""")

    private class RawPart(val headers: Map<String, String>, val rawBody: String, val fileName: String, val mimeType: String)

    fun parse(
        bytes: ByteArray, account: MailAccount, uid: String, received: Instant?, read: Boolean, starred: Boolean
    ): MailMessage? {
        val content = bytes.toString(Charsets.ISO_8859_1)
        val (headerText, text) = splitHeader(content)
        val headers = headers(headerText)
        val from = decodeWords(headers["from"].orEmpty())
        val address = address(from)
        val sender = from.substringBefore('<').trim().trim('"').take(200).ifBlank { address.ifBlank { "未知发件人" } }
        val subject = decodeWords(headers["subject"].orEmpty()).filterNot(Char::isISOControl).take(500)
        val rawPlain = plain(headers, text, 0, setOf("text/plain"))
        val rawHtml = plain(headers, text, 0, setOf("text/html"))
        val calendarRaw = plain(headers, text, 0, setOf("text/calendar"), allowAttachment = true)
        val cidMap = collectInlineCids(headers, text, 0).take(6).toMap()
        val sanitizedHtml = rawHtml?.let { HtmlMailSandboxSanitizer.sanitize(it, cidMap) }
        val body = (rawPlain ?: rawHtml?.let(HtmlMailPlainConverter::htmlToPlain) ?: calendarRaw).orEmpty().take(32_768)
        val time = received ?: HtmlMailPlainConverter.parseMailDateHeader(headers["date"]) ?: Instant.now()
        val id = "imap-${diskId("${account.id}:$uid")}"
        val thread = headers["references"]?.substringBefore(' ') ?: headers["in-reply-to"] ?: headers["message-id"] ?: uid
        val attachments = collectAttachmentParts(headers, text, 0).take(30).mapIndexed { index, part ->
            val approxBytes = (part.rawBody.length * 3L / 4L).coerceAtLeast(1L)
            MailAttachment(
                id = "$id-$index",
                messageId = id,
                fileName = part.fileName,
                mimeType = part.mimeType,
                sizeLabel = "约 ${AttachmentBlobStorage.formatBytes(approxBytes)}",
                isCachedLocally = false,
                safePreviewSummary = "点击按需拉取并加密缓存至本地空间",
                remoteFetchLocator = "$uid:$index"
            )
        }.toList()
        val blockedCount = sanitizedHtml?.blockedRemoteResources ?: 0
        val security = MailHeaderSignalParser.evaluateSecurity(headers, sender, address, blockedCount)
        val invite = MailHeaderSignalParser.parseCalendarInvite(calendarRaw, address, diskId("${account.id}:$uid"))
        return MailMessage(
            id = id, threadId = "imap-${diskId("${account.id}:$thread")}", accountId = account.id, spaceId = account.spaceId,
            senderName = sender, senderEmail = address, senderAvatarText = sender.take(1).uppercase(), senderAvatarHex = account.brandColorHex,
            recipients = addresses(headers["to"]), cc = addresses(headers["cc"]), subject = subject.ifBlank { "（无主题）" },
            snippet = body.lineSequence().firstOrNull { it.isNotBlank() }.orEmpty().take(300),
            bodyPlain = body, bodyHtml = sanitizedHtml?.html.orEmpty(),
            timestampEpochMs = time.toEpochMilli(), timeLabel = HtmlMailPlainConverter.formatHumanTime(time),
            isUnread = !read, isStarred = starred, attachments = attachments,
            securityLevel = security, blockedTrackersCount = blockedCount, inviteCard = invite
        )
    }

    fun extractAttachmentPart(bytes: ByteArray, ordinal: Int): OutboundAttachmentPayload? {
        if (ordinal < 0) return null
        val (headerText, text) = splitHeader(bytes.toString(Charsets.ISO_8859_1))
        val target = collectAttachmentParts(headers(headerText), text, 0).drop(ordinal).firstOrNull() ?: return null
        val decoded = decodeTransferBytes(target.headers["content-transfer-encoding"], target.rawBody) ?: return null
        if (decoded.isEmpty() || decoded.size > AttachmentBlobStorage.MAX_ATTACHMENT_BYTES) return null
        return OutboundAttachmentPayload(AttachmentBlobStorage.sanitizeName(target.fileName), target.mimeType, decoded)
    }

    private fun plain(
        fields: Map<String, String>, text: String, depth: Int, acceptedTypes: Set<String>, allowAttachment: Boolean = false
    ): String? {
        if (depth > 4) return null
        if (!allowAttachment && fields["content-disposition"]?.startsWith("attachment", true) == true) return null
        val type = fields["content-type"] ?: "text/plain"
        if (type.startsWith("multipart/", true)) {
            return parts(type, text).firstNotNullOfOrNull { (part, body) -> plain(part, body, depth + 1, acceptedTypes, allowAttachment) }
        }
        val cleanMime = type.substringBefore(';').trim().lowercase(Locale.ROOT)
        val isIcsByName = allowAttachment && "text/calendar" in acceptedTypes &&
            (filename.find(fields["content-disposition"].orEmpty()) ?: filename.find(type))
                ?.value?.contains(".ics", ignoreCase = true) == true
        if (cleanMime !in acceptedTypes && !isIcsByName) return null
        val data = decodeTransferBytes(fields["content-transfer-encoding"], text) ?: return null
        return data.toString(findCharset(charset.find(type)?.groupValues?.get(1))).replace("\u0000", "")
    }

    private fun collectInlineCids(fields: Map<String, String>, text: String, depth: Int): Sequence<Pair<String, String>> {
        if (depth > 4) return emptySequence()
        val type = fields["content-type"].orEmpty()
        if (type.startsWith("multipart/", true)) {
            return parts(type, text).flatMap { (p, b) -> collectInlineCids(p, b, depth + 1) }
        }
        val cleanMime = type.substringBefore(';').trim().lowercase(Locale.ROOT)
        val cid = fields["content-id"]?.trim()?.trim('<', '>')?.lowercase(Locale.ROOT).orEmpty()
        if (cid.isBlank() || !cleanMime.startsWith("image/") || cleanMime.contains("svg")) return emptySequence()
        val bytes = decodeTransferBytes(fields["content-transfer-encoding"], text) ?: return emptySequence()
        if (bytes.isEmpty() || bytes.size > 393_216) return emptySequence()
        return sequenceOf(cid to "data:$cleanMime;base64,${Base64.getEncoder().encodeToString(bytes)}")
    }

    private fun collectAttachmentParts(fields: Map<String, String>, text: String, depth: Int): Sequence<RawPart> {
        if (depth > 4) return emptySequence()
        val type = fields["content-type"].orEmpty()
        if (type.startsWith("multipart/", true)) {
            return parts(type, text).flatMap { (part, body) -> collectAttachmentParts(part, body, depth + 1) }
        }
        val disposition = fields["content-disposition"].orEmpty()
        val name = (filename.find(disposition) ?: filename.find(type))
            ?.let { decodeWords(it.groupValues[1].ifBlank { it.groupValues[2] }.trim()) }
            ?.filterNot { it.isISOControl() || it in "/\\" }?.take(255)
        val hasInlineCid = !fields["content-id"].isNullOrBlank() && !disposition.startsWith("attachment", true)
        if ((!name.isNullOrBlank() || disposition.startsWith("attachment", true)) && !hasInlineCid) {
            val cleanMime = type.substringBefore(';').trim().take(100).ifBlank { "application/octet-stream" }
            return sequenceOf(RawPart(fields, text, name ?: "attachment.bin", cleanMime))
        }
        return emptySequence()
    }

    private fun decodeTransferBytes(encodingHeader: String?, text: String): ByteArray? = runCatching {
        when (encodingHeader?.trim()?.lowercase(Locale.ROOT)) {
            "base64" -> Base64.getMimeDecoder().decode(text)
            "quoted-printable" -> quotedPrintable(text)
            else -> text.toByteArray(Charsets.ISO_8859_1)
        }
    }.getOrNull()

    private fun parts(type: String, text: String): Sequence<Pair<Map<String, String>, String>> {
        if (!type.startsWith("multipart/", true)) return emptySequence()
        val divider = boundary.find(type)?.let { it.groupValues[1].ifBlank { it.groupValues[2] } } ?: return emptySequence()
        return text.splitToSequence("--$divider").drop(1).filterNot { it.startsWith("--") }.take(24).map {
            val (header, body) = splitHeader(it.trimStart('\r', '\n'))
            headers(header) to body.trimEnd('\r', '\n')
        }
    }

    private fun headers(text: String): Map<String, String> =
        folding.replace(text, " ").lineSequence().filter { ':' in it }.take(256)
            .associate { it.substringBefore(':').lowercase(Locale.ROOT) to it.substringAfter(':').trim().take(8192) }

    private fun splitHeader(raw: String): Pair<String, String> {
        val separator = if ("\r\n\r\n" in raw) "\r\n\r\n" else "\n\n"
        return raw.substringBefore(separator) to raw.substringAfter(separator, "")
    }

    private fun decodeWords(text: String) = encodedWord.replace(adjacentWords.replace(text, "$1")) { match ->
        val (_, encoding, value) = match.destructured
        runCatching {
            val data = if (encoding.equals("B", true)) Base64.getMimeDecoder().decode(value)
            else quotedPrintable(value.replace('_', ' '))
            data.toString(findCharset(match.groupValues[1]))
        }.getOrDefault("")
    }

    private fun address(raw: String) = (mailbox.find(raw)?.groupValues?.get(1) ?: raw.trim()).takeIf(InputBoundaryValidator::email).orEmpty()
    private fun addresses(raw: String?) = raw.orEmpty().split(',').take(100).map(::address).filter(String::isNotEmpty)
    private fun findCharset(name: String?): Charset {
        val mapped = when (val norm = name?.trim()?.trim('"', '\'')?.lowercase(Locale.ROOT).orEmpty()) {
            "", "utf8" -> "UTF-8"
            "gb2312", "gb_2312-80", "x-gbk" -> "GBK"
            "ks_c_5601-1987", "ks_c_5601-1989" -> "EUC-KR"
            else -> norm
        }
        return runCatching { Charset.forName(mapped) }.getOrDefault(Charsets.UTF_8)
    }

    private fun quotedPrintable(text: String): ByteArray {
        val value = text.replace("=\r\n", "").replace("=\n", "")
        val output = ByteArrayOutputStream()
        var index = 0
        while (index < value.length) {
            val byte = if (value[index] == '=' && index + 2 < value.length) value.substring(index + 1, index + 3).toIntOrNull(16) else null
            output.write(byte ?: value[index].code)
            index += if (byte == null) 1 else 3
        }
        return output.toByteArray()
    }
}

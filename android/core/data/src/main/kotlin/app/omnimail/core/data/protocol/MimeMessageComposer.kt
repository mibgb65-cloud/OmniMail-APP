package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.ComposeDraft
import java.time.ZoneOffset
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter
import java.util.Base64
import java.util.UUID

internal data class OutboundAttachmentPayload(
    val fileName: String,
    val mimeType: String,
    val bytes: ByteArray
)

/**
 * 标准 RFC 5322 / MIME 信件编码器（支持 UTF-8 Base64 主题、纯文本与多附件 `multipart/mixed` 封装及 SMTP 点转义）。
 */
internal object MimeMessageComposer {

    fun composeLines(
        fromEmail: String,
        draft: ComposeDraft,
        attachments: List<OutboundAttachmentPayload>,
        includeBccHeader: Boolean = false
    ): List<String> {
        val out = mutableListOf<String>()
        out += "From: <$fromEmail>"
        appendAddressHeader(out, "To", draft.to)
        appendAddressHeader(out, "Cc", draft.cc)
        if (includeBccHeader) {
            appendAddressHeader(out, "Bcc", draft.bcc)
        }
        val subjectText = draft.subject.ifBlank { "(No Subject)" }
        subjectText.codePoints().toArray().toList().chunked(12).forEachIndexed { idx, pts ->
            val part = String(pts.toIntArray(), 0, pts.size)
            out += (if (idx == 0) "Subject: " else " ") + "=?UTF-8?B?${b64(part)}?="
        }
        out += "Date: ${ZonedDateTime.now(ZoneOffset.UTC).format(DateTimeFormatter.RFC_1123_DATE_TIME)}"
        out += "Message-ID: <${UUID.randomUUID()}@${fromEmail.substringAfter('@', "omnimail.local")}>"
        out += "MIME-Version: 1.0"

        if (attachments.isEmpty()) {
            out += "Content-Type: text/plain; charset=UTF-8"
            out += "Content-Transfer-Encoding: base64"
            out += ""
            appendBase64Body(out, draft.body.toByteArray(Charsets.UTF_8))
        } else {
            val boundary = "omnimail_${UUID.randomUUID().toString().replace("-", "")}"
            out += "Content-Type: multipart/mixed; boundary=\"$boundary\""
            out += ""
            out += "--$boundary"
            out += "Content-Type: text/plain; charset=UTF-8"
            out += "Content-Transfer-Encoding: base64"
            out += ""
            appendBase64Body(out, draft.body.toByteArray(Charsets.UTF_8))

            for (att in attachments) {
                val safeMime = att.mimeType.takeIf { it.matches(Regex("[A-Za-z0-9!#$&^_.+-]+/[A-Za-z0-9!#$&^_.+-]+")) }
                    ?: "application/octet-stream"
                val encodedName = "=?UTF-8?B?${b64(att.fileName.take(180))}?="
                out += "--$boundary"
                out += "Content-Type: $safeMime; name=\"$encodedName\""
                out += "Content-Disposition: attachment; filename=\"$encodedName\""
                out += "Content-Transfer-Encoding: base64"
                out += ""
                appendBase64Body(out, att.bytes)
            }
            out += "--$boundary--"
        }
        return out
    }

    fun composeRawRfc822(
        fromEmail: String,
        draft: ComposeDraft,
        attachments: List<OutboundAttachmentPayload>,
        includeBccHeader: Boolean = true
    ): ByteArray {
        val joined = composeLines(fromEmail, draft, attachments, includeBccHeader).joinToString("\r\n") + "\r\n"
        return joined.toByteArray(Charsets.UTF_8)
    }

    /** SMTP DATA 透明点填充（RFC 5321 §4.5.2：以 `.` 开头的行前置一个 `.`）。 */
    fun dotStuff(line: String): String = if (line.startsWith(".")) ".$line" else line

    private fun appendAddressHeader(out: MutableList<String>, header: String, addresses: List<String>) {
        addresses.forEachIndexed { idx, addr ->
            out += (if (idx == 0) "$header: " else " ") + "<$addr>" + if (idx == addresses.lastIndex) "" else ","
        }
    }

    private fun appendBase64Body(out: MutableList<String>, bytes: ByteArray) {
        if (bytes.isEmpty()) {
            out += ""
            return
        }
        val encoded = Base64.getMimeEncoder(76, "\r\n".toByteArray()).encodeToString(bytes)
        encoded.split("\r\n").forEach { out += it }
    }
}

package app.omnimail.core.data

import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.protocol.ImapCachedMessage
import app.omnimail.core.data.protocol.ImapInboxClient
import app.omnimail.core.data.protocol.MailWire
import app.omnimail.core.data.protocol.ProviderCatalog
import app.omnimail.core.data.protocol.SmtpSession
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.nio.charset.Charset
import java.time.Instant
import org.junit.Assert.*
import org.junit.Test

class ImapMessageTest {
    @Test fun readsTextAttachmentMetadataAndSeparatesUidGenerations() {
        val wire = """
            From: Person <case@example.com>
            To: user@example.com
            Subject: =?UTF-8?B?5rWL6K+V?=
            Message-ID: <one@example.com>
            Content-Type: multipart/mixed; boundary="token"

            --token
            Content-Type: text/plain; charset=utf-8
            Content-Transfer-Encoding: quoted-printable

            Hello=20World
            --token
            Content-Type: application/pdf; name="report.pdf"
            Content-Disposition: attachment; filename="report.pdf"

            not selected
            --token--
        """.trimIndent()
        val account = OmniDemoSeed.accounts.first()
        fun parse(uid: String) = ImapCachedMessage.parse(wire.toByteArray(), account, uid,
            Instant.parse("2026-12-04T01:02:00Z"), read = false, starred = true)!!
        val message = parse("31:9")
        assertEquals("测试", message.subject)
        assertEquals("case@example.com", message.senderEmail)
        assertEquals("Hello World", message.bodyPlain.trim())
        assertFalse(message.bodyPlain.contains("not selected"))
        assertEquals("report.pdf", message.attachments.single().fileName)
        assertFalse(message.attachments.single().isCachedLocally)
        assertTrue(message.isUnread)
        assertTrue(message.isStarred)
        assertNotEquals(message.id, parse("32:9").id)
    }

    @Test fun joinsAdjacentRfc2047WordsAndDecodesGb2312Body() {
        val gbkBytes = "网易邮箱中文正文测试".toByteArray(Charset.forName("GBK"))
        val b64Body = java.util.Base64.getEncoder().encodeToString(gbkBytes)
        val raw = (
            "From: =?UTF-8?B?6L+Q57u0?= =?UTF-8?B?5Zui6Zif?= <ops@example.com>\r\n" +
                "To: dev@example.com\r\n" +
                "Subject: =?UTF-8?B?T21uaU1haWwg5a6J5Y2T?= =?UTF-8?B?5pS25Y+R6YCa6Lev6aqM6K+B?=\r\n" +
                "Content-Type: text/plain; charset=\"gb2312\"\r\n" +
                "Content-Transfer-Encoding: base64\r\n\r\n" +
                b64Body
            ).toByteArray(Charsets.ISO_8859_1)
        val parsed = ImapCachedMessage.parse(raw, OmniDemoSeed.accounts.first(), "77:1", null, read = true, starred = false)!!
        assertEquals("运维团队", parsed.senderName)
        assertEquals("OmniMail 安卓收发通路验证", parsed.subject)
        assertEquals("网易邮箱中文正文测试", parsed.bodyPlain.trim())
    }

    @Test fun neteaseImapSendsPostLoginIdAndFallsBackToMultiLineSearchAll() {
        val mailPayload = (
            "From: Sender <sender@example.com>\r\nTo: receiver@163.com\r\nSubject: Old Archive\r\n\r\nHello NetEase\r\n"
            ).toByteArray(Charsets.UTF_8)
        val serverReplies = buildString {
            append("* OK Coremail System IMap Server Ready\r\n")
            append("a01 OK ID completed\r\n")
            append("a02 OK LOGIN completed\r\n")
            append("a02i OK ID completed\r\n")
            append("* OK [UIDVALIDITY 1733400000123] UIDs valid\r\n")
            append("a03 OK [READ-ONLY] EXAMINE completed\r\n")
            append("* SEARCH\r\n")
            append("a04 OK SEARCH completed\r\n")
            append("* SEARCH 101\r\n")
            append("* SEARCH 102\r\n")
            append("a04b OK SEARCH completed\r\n")
            append("* 1 FETCH (UID 101 FLAGS (\\Seen) INTERNALDATE \" 5-Dec-2026 20:00:00 +0800\" BODY[]<0> {${mailPayload.size}}\r\n")
        }.toByteArray(Charsets.ISO_8859_1) + mailPayload +
            ")\r\na05 OK FETCH completed\r\n* 2 FETCH (UID 102 FLAGS () BODY[]<0> {${mailPayload.size}}\r\n".toByteArray(Charsets.ISO_8859_1) +
            mailPayload + ")\r\na05 OK FETCH completed\r\n".toByteArray(Charsets.ISO_8859_1)

        val clientOut = ByteArrayOutputStream()
        val wire = MailWire(ByteArrayInputStream(serverReplies), clientOut)
        val acc = OmniDemoSeed.accounts.first().copy(email = "receiver@163.com", provider = MailProviderType.NETEASE_163)
        val list = ImapInboxClient().fetchSession(wire, acc, "mock-token-value", days = 30, imapHost = "imap.163.com")
        val transcript = clientOut.toString(Charsets.UTF_8)
        assertTrue(transcript.indexOf("a02 LOGIN") < transcript.indexOf("a02i ID"))
        assertTrue(transcript.contains("a04b UID SEARCH ALL"))
        assertEquals(2, list.size)
        assertEquals("Old Archive", list.first().subject)
    }

    @Test fun smtpFallsBackFromPlainToLoginAndCatalogFiltersAgentConnectors() {
        val smtpReplies = (
            "250-smtp.example.com\r\n250 AUTH PLAIN LOGIN\r\n" +
                "535 5.7.8 PLAIN disabled\r\n" +
                "334 VXNlcm5hbWU6\r\n334 UGFzc3dvcmQ6\r\n235 2.7.0 Authentication successful\r\n"
            ).toByteArray(Charsets.UTF_8)
        val out = ByteArrayOutputStream()
        val session = SmtpSession(MailWire(ByteArrayInputStream(smtpReplies), out))
        session.command("EHLO omnimail.local", 250)
        session.authenticate("user@linux.do", "synthetic-secret", MailProviderType.LINUX_DO)
        val sent = out.toString(Charsets.UTF_8)
        assertTrue(sent.contains("AUTH PLAIN"))
        assertTrue(sent.contains("AUTH LOGIN"))
        assertEquals(MailProviderType.LINUX_DO, ProviderCatalog.detect("member@linux.do"))
        assertTrue(ProviderCatalog.connectablePresets.none { it.type == MailProviderType.WORKBUDDY_AGENT })
        assertEquals("abcd1234efgh5678", ProviderCatalog.normalizeSecret(MailProviderType.YANDEX, "abcd 1234 efgh 5678"))
    }
}

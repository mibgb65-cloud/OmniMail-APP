package app.omnimail.core.data

import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.protocol.ImapCachedMessage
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
}

package app.omnimail.core.data

import app.omnimail.core.contract.model.AccountAuthKind
import app.omnimail.core.contract.model.ChatConversationKind
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.SecurityBannerLevel
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.protocol.HtmlMailSandboxSanitizer
import app.omnimail.core.data.protocol.ImapCachedMessage
import app.omnimail.core.data.protocol.MailHeaderSignalParser
import app.omnimail.core.data.security.InMemoryEncryptedVault
import java.time.Instant
import java.util.Base64
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test

class HtmlSandboxAndAttachmentTest {

    @Test
    fun sanitizerStripsScriptsRewritesTrackersAndResolvesCid() {
        val raw = """
            <html><head><script>alert(1)</script></head>
            <body onload="evil()">
              <p>Hello <a href="javascript:steal()">Link</a></p>
              <img src="cid:BrandLogo@Omni" alt="logo"/>
              <img src="https://tracker.example.com/open.gif" onerror="x()"/>
              <div style="background:url('https://tracker.example.com/bg.png')">Card</div>
            </body></html>
        """.trimIndent()
        val res = HtmlMailSandboxSanitizer.sanitize(raw, mapOf("brandlogo@omni" to "data:image/png;base64,AAAA"))
        assertFalse(res.html.contains("<script", ignoreCase = true))
        assertFalse(res.html.contains("onload", ignoreCase = true))
        assertFalse(res.html.contains("onerror", ignoreCase = true))
        assertFalse(res.html.contains("javascript:", ignoreCase = true))
        assertTrue(res.html.contains("src=\"data:image/png;base64,AAAA\""))
        assertTrue(res.html.contains("data-omnimail-src=\"https://tracker.example.com/open.gif\""))
        assertEquals(2, res.blockedRemoteResources)

        val blockedDoc = HtmlMailSandboxSanitizer.buildDocument(res.html, isDark = true, allowRemoteImages = false)
        assertTrue(blockedDoc.contains("img-src data:;"))
        assertFalse(blockedDoc.contains(" src=\"https://tracker.example.com/open.gif\""))
        assertTrue(blockedDoc.contains("data-omnimail-src=\"https://tracker.example.com/open.gif\""))

        val allowedDoc = HtmlMailSandboxSanitizer.buildDocument(res.html, isDark = false, allowRemoteImages = true)
        assertTrue(allowedDoc.contains("img-src data: https: http:;"))
        assertTrue(allowedDoc.contains(" src=\"https://tracker.example.com/open.gif\""))
    }

    @Test
    fun headerSignalsAndMultipartCidIcsAttachmentParseCleanly() {
        val pngBytes = byteArrayOf(0x89.toByte(), 0x50, 0x4E, 0x47)
        val fileBytes = "Quarterly Zero-Cloud Audit OK".toByteArray()
        val mime = buildString {
            append("From: \"Security Team\" <sec@omnimail.org>\r\n")
            append("To: user@omnimail.org\r\n")
            append("Subject: Architecture Review\r\n")
            append("Authentication-Results: mx.omnimail.org; spf=pass; dkim=pass; dmarc=pass\r\n")
            append("Content-Type: multipart/mixed; boundary=\"B1\"\r\n\r\n")
            append("--B1\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n")
            append("<div><p>Review</p><img src=\"cid:inline-1\"/><img src=\"https://px.example.org/t.gif\"/></div>\r\n")
            append("--B1\r\nContent-Type: image/png\r\nContent-ID: <inline-1>\r\nContent-Transfer-Encoding: base64\r\n\r\n")
            append(Base64.getEncoder().encodeToString(pngBytes)).append("\r\n")
            append("--B1\r\nContent-Type: text/calendar; charset=UTF-8\r\n\r\n")
            append("BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:evt-900\r\nSUMMARY:Sync Review\r\nDTSTART:20261206T090000Z\r\nDTEND:20261206T093000Z\r\nLOCATION:Room A\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n")
            append("--B1\r\nContent-Type: text/plain; name=\"audit.txt\"\r\nContent-Disposition: attachment; filename=\"audit.txt\"\r\nContent-Transfer-Encoding: base64\r\n\r\n")
            append(Base64.getEncoder().encodeToString(fileBytes)).append("\r\n--B1--\r\n")
        }.toByteArray(Charsets.ISO_8859_1)

        val account = MailAccount("acc-1", "space-work", "Work", "user@omnimail.org", MailProviderType.CUSTOM_IMAP, AccountAuthKind.APP_PASSWORD, "#2563EB", 0)
        val parsed = ImapCachedMessage.parse(mime, account, "10:88", Instant.parse("2026-12-05T07:00:00Z"), read = false, starred = false)!!
        assertEquals(SecurityBannerLevel.TRACKER_BLOCKED, parsed.securityLevel)
        assertEquals(1, parsed.blockedTrackersCount)
        assertTrue(parsed.bodyHtml.contains("data:image/png;base64,"))
        assertEquals("Sync Review", parsed.inviteCard?.title)
        assertEquals("10:88:0", parsed.attachments.single().remoteFetchLocator)

        val extracted = ImapCachedMessage.extractAttachmentPart(mime, 0)!!
        assertEquals("audit.txt", extracted.fileName)
        assertArrayEquals(fileBytes, extracted.bytes)

        val spoof = MailHeaderSignalParser.evaluateSecurity(mapOf("authentication-results" to "dmarc=fail"), "Admin <ceo@paypal.com>", "attacker@evil.example", 0)
        assertEquals(SecurityBannerLevel.PHISHING_RISK, spoof)
    }

    @Test
    fun inboundAttachmentCachesOnDemandAndDiagnosticsLeakZeroPii() = runTest {
        val vault = InMemoryEncryptedVault()
        val repo = DataRepositories(memoryStore(), MemorySettings(), vault, ConnectionProbeService(fakeProbe()))
        val payload = repo.mail.loadCachedAttachment("msg-102", "att-4")
        assertNotNull(payload)
        assertTrue(String(payload!!.bytes).contains("PR-418"))
        val refreshedMsg = repo.mail.observeMessageDetail("msg-102").first()!!
        assertTrue(refreshedMsg.attachments.single().isCachedLocally)

        vault.put("space-work", "user:ai.apiKey", "sk-super-secret-do-not-leak")
        val report = repo.settingsSecurity.buildSanitizedDiagnosticReport("0.1.0-alpha.7")
        assertFalse(report.contains("@"))
        assertFalse(report.contains("sk-super-secret"))
        assertTrue(report.contains("0 PII") || report.contains("0 emails"))

        val tagHits = repo.mail.searchMessages(MailSearchQuery(keyword = "#设计评审", spaceId = "space-work"))
        assertEquals(1, tagHits.size)
        assertEquals("msg-101", tagHits.single().id)

        val outboxCounter = repo.mail.observeFolderCounters("space-work").first().first { it.folder == SystemFolderKind.OUTBOX }
        assertTrue(outboxCounter.totalCount >= 1)

        val threads = repo.peopleContacts.observePeopleThreads("space-work").first()
        assertTrue(threads.any { it.kind == ChatConversationKind.SUBSCRIPTION_DIGEST })
        assertTrue(threads.any { it.kind == ChatConversationKind.DIRECT })

        repo.settingsSecurity.updateSettings { it.copy(mailSignature = "Sent from OmniMail Local-First") }
        assertEquals("Sent from OmniMail Local-First", repo.settingsSecurity.observeSettings().first().mailSignature)
    }
}

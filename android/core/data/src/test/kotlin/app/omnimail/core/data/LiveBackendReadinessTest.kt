package app.omnimail.core.data

import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.OAuthPkceAndHttpsClient
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.protocol.ImapCachedMessage
import app.omnimail.core.data.protocol.MailEndpoints
import app.omnimail.core.data.protocol.MimeMessageComposer
import app.omnimail.core.data.protocol.OutboundAttachmentPayload
import app.omnimail.core.data.protocol.SmtpSession
import app.omnimail.core.data.protocol.openSmtpWithFallback
import app.omnimail.core.data.security.InMemoryEncryptedVault
import app.omnimail.core.data.security.RowCipher
import app.omnimail.core.data.security.aesKey
import app.omnimail.core.data.service.Delivery
import app.omnimail.core.data.service.EncryptedFileAttachmentStore
import app.omnimail.core.data.service.OutboxDispatcher
import app.omnimail.core.data.service.OutboxTransport
import java.net.SocketTimeoutException
import java.nio.file.Files
import java.util.Base64
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test

class LiveBackendReadinessTest {

    @Test
    fun parsesHtmlOnlyEmailStripsScriptsAndFormatsReadableTime() {
        val raw = """
            From: Billing <notify@service.io>
            To: user@gmail.com
            Subject: Monthly Receipt
            Date: Fri, 4 Dec 2026 09:30:00 +0800 (CST)
            Content-Type: text/html; charset=UTF-8

            <html><head><style>body{color:red}</style><script>alert(1)</script></head>
            <body><h2>您的账单已生成</h2><p>金额：&yen;128.00 &amp; 已结清</p><ul><li>本地优先</li></ul></body></html>
        """.trimIndent()
        val msg = ImapCachedMessage.parse(
            raw.toByteArray(Charsets.UTF_8),
            OmniDemoSeed.accounts.first(),
            "99:42",
            received = null,
            read = false,
            starred = false
        )!!
        assertTrue(msg.bodyPlain.contains("您的账单已生成"))
        assertTrue(msg.bodyPlain.contains("已结清"))
        assertTrue(msg.bodyPlain.contains("• 本地优先"))
        assertFalse(msg.bodyPlain.contains("alert(1)"))
        assertFalse(msg.timeLabel.contains("2026-12-04T"))
    }

    @Test
    fun stagesEncryptedAttachmentComposesMimeAndArchivesSentCopy() = runTest {
        val tempDir = Files.createTempDirectory("omnimail-att-test").toFile()
        try {
            val fixedKey = aesKey()
            val attachmentStore = EncryptedFileAttachmentStore(tempDir, RowCipher { fixedKey })
            val staged = attachmentStore.stage("space-1", "验收清单.pdf", "application/pdf", "%PDF-1.7-demo".toByteArray())
            val loaded = attachmentStore.load("space-1", staged)!!
            assertEquals("验收清单.pdf", loaded.fileName)
            assertEquals("%PDF-1.7-demo", String(loaded.bytes))

            val draft = ComposeDraft(
                id = "d-att",
                spaceId = "space-1",
                fromAccountId = "acc-1",
                to = listOf("bob@gmail.com"),
                bcc = listOf("audit@gmail.com"),
                subject = "带真实附件测试",
                body = ".首行点号与正文",
                attachmentRefs = listOf(staged)
            )
            val smtpLines = MimeMessageComposer.composeLines("alice@gmail.com", draft, listOf(loaded), includeBccHeader = false)
            assertTrue(smtpLines.any { it.startsWith("Content-Type: multipart/mixed;") })
            assertFalse(smtpLines.any { it.startsWith("Bcc:") })
            assertEquals("..首行点号", MimeMessageComposer.dotStuff(".首行点号"))

            var now = 5_000L
            val store = memoryStore(seed = false, now = { now })
            val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()), { now }, attachmentStore)
            val ws = repo.workspaceAccounts.createWorkspace("实测空间", false)
            val acc = repo.workspaceAccounts.connectAccount(ws.id, "Gmail", "alice@gmail.com", "abcd efgh ijkl mnop", MailProviderType.GMAIL)
            val spaceStaged = repo.composeOutbox.stageAttachment(ws.id, "合同.txt", "text/plain", "hello".toByteArray())
            repo.composeOutbox.enqueueSend(draft.copy(spaceId = ws.id, fromAccountId = acc.id, attachmentRefs = listOf(spaceStaged)))
            now += 15_000L
            val dispatcher = OutboxDispatcher(store, OutboxTransport { Delivery.Sent }) { now }
            dispatcher.dispatchDue(ws.id)
            val sentMails = repo.mail.observeMessages(ws.id, acc.id, SystemFolderKind.SENT).first()
            assertEquals(1, sentMails.size)
            assertEquals("合同.txt", sentMails.single().attachments.single().fileName)
        } finally {
            tempDir.deleteRecursively()
        }
    }

    @Test
    fun gmailSmtp465TimeoutFallsBackTo587AndDemoCleanupKeepsRealAccounts() = runTest {
        val triedPorts = mutableListOf<Int>()
        val ep = MailEndpoints("imap.gmail.com", 993, "smtp.gmail.com", 465)
        runCatching {
            openSmtpWithFallback(ep, MailProviderType.GMAIL) { candidate ->
                triedPorts += candidate.smtpPort
                if (candidate.smtpPort == 465) throw SocketTimeoutException("465 blocked")
                throw IllegalStateException("reached-587")
            }
        }
        assertEquals(listOf(465, 587), triedPorts)

        val store = memoryStore(seed = true)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
        val space = repo.workspaceAccounts.observeActiveWorkspaceId().first()
        repo.workspaceAccounts.connectAccount(space, "真实邮箱", "real.user@qq.com", "real-auth-secret", MailProviderType.QQ)
        val removed = repo.settingsSecurity.clearDemoSeedData()
        assertTrue(removed >= 3)
        val remaining = repo.workspaceAccounts.observeAccounts(space).first()
        assertEquals(listOf("real.user@qq.com"), remaining.map { it.email })
    }

    @Test
    fun oauthPkceExchangesCodeAndDeliversViaHttpsFallback() = runTest {
        MockWebServer().use { server ->
            val idPayload = Base64.getUrlEncoder().withoutPadding().encodeToString("""{"email":"oauth.user@outlook.com"}""".toByteArray())
            server.enqueue(MockResponse().setBody("""{"access_token":"ya29.valid_access_token_value_1234567890","refresh_token":"rf_123","expires_in":3600,"id_token":"h.$idPayload.s"}"""))
            server.enqueue(MockResponse().setResponseCode(202))

            val oauth = OAuthPkceAndHttpsClient(
                client = HttpClientFactory.create(),
                googleTokenUrl = server.url("/token"),
                outlookTokenUrl = server.url("/token"),
                gmailSendUrl = server.url("/gmail/send"),
                outlookGraphSendUrl = server.url("/graph/sendMail")
            )
            val sess = oauth.createSession(MailProviderType.OUTLOOK, "client-id-123456", "oauth.user@outlook.com")
            assertTrue(sess.authorizeUrl.contains("code_challenge_method=S256"))
            val exchanged = oauth.exchangeCallback("app.omnimail.android:/oauth2redirect?code=auth_code_123456&state=${sess.state}")
            assertEquals("oauth.user@outlook.com", exchanged.emailHint)

            val delivery = oauth.sendViaHttpsApi(
                MailProviderType.OUTLOOK,
                exchanged.bundle.accessToken,
                "oauth.user@outlook.com",
                ComposeDraft("d1", "s1", "a1", to = listOf("dest@example.com"), subject = "Graph HTTPS", body = "Hello"),
                emptyList()
            )
            assertEquals(Delivery.Sent, delivery)

            // 当服务端令牌响应未携带 id_token 时，自动回退使用发起授权时校验过的 loginHint
            server.enqueue(MockResponse().setBody("""{"access_token":"ya29.gmail_token_without_id_token_987654","expires_in":3600}"""))
            server.enqueue(MockResponse().setResponseCode(200).setBody("""{"id":"gmail-msg-1"}"""))
            val gmailSess = oauth.createSession(MailProviderType.GMAIL, "google-client-1234", "fallback.user@gmail.com")
            val gmailExchanged = oauth.exchangeCallback("app.omnimail.android:/oauth2redirect?code=g_code_7890&state=${gmailSess.state}")
            assertEquals("fallback.user@gmail.com", gmailExchanged.emailHint)

            val gmailDelivery = oauth.sendViaHttpsApi(
                MailProviderType.GMAIL,
                gmailExchanged.bundle.accessToken,
                "fallback.user@gmail.com",
                ComposeDraft("d2", "s1", "a2", to = listOf("dest@example.com"), bcc = listOf("bcc@example.com"), subject = "Gmail REST", body = "Hi"),
                emptyList()
            )
            assertEquals(Delivery.Sent, gmailDelivery)
        }
    }
}

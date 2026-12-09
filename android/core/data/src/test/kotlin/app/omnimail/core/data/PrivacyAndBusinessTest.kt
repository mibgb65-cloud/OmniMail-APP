package app.omnimail.core.data

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.contract.seed.OmniExtendedDemoSeed
import app.omnimail.core.data.privacy.OtpExtractor
import app.omnimail.core.data.privacy.PrivacyGuard
import app.omnimail.core.data.service.*
import java.time.LocalDate
import org.junit.Assert.*
import org.junit.Test

class PrivacyAndBusinessTest {
    private val base = OmniDemoSeed.messages.first().copy(otpSignal = null, subject = "", snippet = "",
        bodyPlain = "", folder = SystemFolderKind.INBOX, securityLevel = SecurityBannerLevel.VERIFIED)

    @Test fun blocksPrivateKeyPhishingAndTrashBeforeRedaction() {
        val messages = listOf(base.copy(bodyPlain = "-----BEGIN RSA PRIVATE KEY-----"),
            base.copy(securityLevel = SecurityBannerLevel.PHISHING_RISK),
            base.copy(folder = SystemFolderKind.TRASH), base.copy(folder = SystemFolderKind.SPAM),
            base.copy(subject = "client_secret=syntheticDoNotSend"))
        messages.forEach {
            val audit = PrivacyGuard.audit(it, true)
            assertEquals(PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE, audit.decision)
            assertEquals("", audit.sanitizedText)
        }
    }

    @Test fun otpExpiresAndRequiresExplicitRedaction() {
        val mail = base.copy(subject = "登录验证码 162943", senderName = "示例", timestampEpochMs = 1_000,
            bodyPlain = "5 分钟内有效。备用码 534-866。https://public.example.com/reset?token=fake")
        val signal = OtpExtractor.extract(mail, 61_000)!!
        assertEquals("162943", signal.code)
        assertEquals("示例", signal.issuer)
        assertEquals(240, signal.expiresInSeconds)
        assertTrue(OtpExtractor.extract(mail, 301_000)!!.isExpired)
        assertEquals("", PrivacyGuard.audit(mail).sanitizedText)
        val audit = PrivacyGuard.audit(mail, true)
        assertEquals(PrivacyGuardDecision.SOFT_REDACTED_OTP, audit.decision)
        assertEquals(2, Regex("\\[REDACTED_CODE]").findAll(audit.sanitizedText).count())
        assertFalse(audit.sanitizedText.contains("token="))
    }

    @Test fun stripsChineseEnglishQuotesAndSignatureButKeepsInterleavedAnswer() {
        assertEquals("好的。", QuoteStripper.strip("好的。\n在 林知夏 写道：\n> 原文").text)
        assertEquals("Yes.", QuoteStripper.strip("Yes.\nOn Friday, Alex\n wrote:\nOld").text)
        assertEquals("先回复\n再补充", QuoteStripper.strip("先回复\n> old\n再补充\n-- \n签名").text)
    }

    @Test fun mergesAliasesTransitivelyAndNeverAcrossWorkspace() {
        val first = OmniExtendedDemoSeed.contacts.first()
        val duplicate = first.copy(id = "other", primaryEmail = "zhixia.lin+mobile@design.studio",
            aliases = listOf("extra@design.studio"), isBlocked = true, interactionCount = 2)
        val transitive = first.copy(id = "third", primaryEmail = "extra+notes@design.studio", aliases = emptyList())
        val foreign = first.copy(id = "unrelated", spaceId = "foreign")
        val group = PeopleChatAggregator.duplicates(listOf(first, duplicate, transitive, foreign)).single()
        assertEquals(setOf(first.id, duplicate.id, transitive.id), group.contactIds.toSet())
        val merged = PeopleChatAggregator.merge(listOf(first, duplicate, transitive), group.emails)
        assertTrue(merged.isBlocked)
        assertTrue("extra@design.studio" in merged.aliases)
    }

    @Test fun preSendReportsAttachmentEmptySubjectAndReplyIdentity() {
        val draft = ComposeDraft("d", "s", "other", identityLocked = true,
            body = "见附表 / attached。\n> existing reply", replyToMessageId = "original")
        val guard = PreSendInspector.inspect(draft, "correct")
        assertTrue(guard.mentionsAttachmentWithoutFile)
        assertTrue(guard.emptySubject)
        assertTrue(guard.identityMismatchWarning.isNotBlank())
        assertFalse(PreSendInspector.inspect(draft.copy(attachmentNames = listOf("safe.pdf")), "other")
            .mentionsAttachmentWithoutFile)
    }

    @Test fun parsesFoldedIcsAndRejectsInvalidDate() {
        val ics = "BEGIN:VEVENT\r\nUID:demo\r\nDTSTART:20261204T143000\r\nDTEND:20261204T150000\r\n" +
            "SUMMARY:团队\\, 联\r\n 调\r\nORGANIZER:mailto:team@omnimail.dev\r\nEND:VEVENT"
        val event = IcsParser.parse("s", ics, "m").single()
        assertEquals("团队, 联调", event.title)
        assertEquals("14:30", event.startTimeLabel)
        assertEquals(RsvpStatus.PENDING, event.rsvpStatus)
        assertTrue(IcsParser.parse("s", ics.replace("20261204", "20260230")).isEmpty())
    }

    @Test fun rfc3834RejectsAutoMailListsNullSenderAndRepeatedResponses() {
        val config = OutOfOfficeConfig("s", enabled = true)
        val date = LocalDate.parse("2026-12-06")
        assertTrue(VacationLoopGuard.mayReply(config, mapOf("Auto-Submitted" to "no"), "a@example.com", true, date, false))
        listOf(mapOf("AUTO-SUBMITTED" to "auto-replied"), mapOf("Precedence" to "bulk"),
            mapOf("List-ID" to "list"), mapOf("Return-Path" to "<>")).forEach {
            assertFalse(VacationLoopGuard.mayReply(config, it, "a@example.com", true, date, false))
        }
        assertFalse(VacationLoopGuard.mayReply(config, emptyMap(), "<>", true, date, false))
        assertFalse(VacationLoopGuard.mayReply(config, emptyMap(), "a@example.com", true, date, true))
    }

    @Test fun aggregatesOutgoingSingleLinePreviewAndSubjectFallback() {
        val out = base.copy(id = "m-out", folder = SystemFolderKind.SENT, recipients = listOf("peer@acme.io"),
            subject = "网关评审", bodyPlain = "\n  已附上架构草稿，请查收\n第二行补充  ", timestampEpochMs = 2_000)
        val (thread, bubbles) = PeopleChatAggregator.aggregate(listOf(out), emptyList(), emptyList()).single()
        assertEquals("↑ 已附上架构草稿，请查收", thread.lastMessagePreview)
        assertTrue(bubbles.single().isOutgoing)
    }
}

package app.omnimail.core.data

import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.contract.model.SecurityBannerLevel
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.privacy.PrivacyGuard
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.security.InMemoryEncryptedVault
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

class CacheAndCitationTest {
    private val work = OmniDemoSeed.DEFAULT_SPACE_ID
    private val sample = OmniDemoSeed.messages.first { it.id == "msg-101" }
    private val pr = OmniDemoSeed.messages.first { it.id == "msg-102" }

    @Test fun existingCacheRoundsUpAndClearingReturnsZero() = runTest {
        val store = memoryStore()
        val repo = repositories(store)
        suspend fun cacheOf(id: String) = repo.workspaceAccounts.observeWorkspaces().first()
            .single { it.id == id }.localCacheMegabytes
        assertEquals(1, cacheOf(work))
        val personalBefore = cacheOf(OmniDemoSeed.PERSONAL_SPACE_ID)
        val blank = repo.workspaceAccounts.createWorkspace("空白空间", false)
        assertEquals(0, cacheOf(blank.id))
        repo.settingsSecurity.clearWorkspaceLocalCache(work)
        assertEquals(0, cacheOf(work))
        assertEquals(personalBefore, cacheOf(OmniDemoSeed.PERSONAL_SPACE_ID))
        store.write(work) { putMessage(sample) }
        assertEquals(1, cacheOf(work))
    }

    @Test fun aiQueriesRecallSeparatedChineseAndKeepRegularMailSearchExact() = runTest {
        val repo = repositories(memoryStore())
        assertTrue(repo.mail.searchMessages(MailSearchQuery("设计走查", work)).isEmpty())
        for (question in listOf("设计走查", "设计　走查", "首页走查")) {
            val answer = repo.aiAssistant.askAcrossMailbox(work, question)
            assertTrue(question, sample.subject in answer.citedSubjects)
            assertTrue(answer.answerMarkdown.contains(sample.subject))
            assertTrue(answer.privacyAudit.reason.contains("通过本地安全审计"))
        }
    }

    @Test fun asciiTermsMatchIndependentlyAndSeedPRIsNotMisclassifiedAsOtp() = runTest {
        val store = memoryStore()
        val repo = repositories(store)
        val custom = sample.copy(id = "separated-pr", subject = "PR 等待合入", bodyPlain = "变更编号 #419")
        store.write(work) { putMessage(custom) }
        assertTrue(pr.subject in repo.aiAssistant.askAcrossMailbox(work, "pr #418").citedSubjects)
        assertEquals(listOf(custom.subject), repo.aiAssistant.askAcrossMailbox(work, "PR\t#419").citedSubjects)
        assertTrue(repo.aiAssistant.askAcrossMailbox(work, "PR #999").citedSubjects.isEmpty())
        assertEquals("通过本地安全审计", PrivacyGuard.audit(pr).reason)
    }

    @Test fun citationsExcludeSensitiveAndForeignSpaceMessages() = runTest {
        val store = memoryStore()
        val repo = repositories(store)
        val phishing = sample.copy(id = "phishing", subject = "设计走查仿冒信",
            securityLevel = SecurityBannerLevel.PHISHING_RISK, bodyPlain = "不可显示的内容")
        val otp = sample.copy(id = "otp", subject = "设计走查登录验证码",
            bodyPlain = "登录验证码为 934721，5 分钟内有效")
        val private = sample.copy(id = "foreign", spaceId = OmniDemoSeed.PERSONAL_SPACE_ID, subject = "设计走查私密")
        store.write(work) { putMessage(phishing); putMessage(otp) }
        store.write(private.spaceId) { putMessage(private) }
        val answer = repo.aiAssistant.askAcrossMailbox(work, "设计走查")
        assertEquals(listOf(sample.subject), answer.citedSubjects)
        assertFalse(answer.answerMarkdown.contains("934721"))
        assertFalse(answer.answerMarkdown.contains("不可显示的内容"))
        assertTrue(repo.aiAssistant.askAcrossMailbox(private.spaceId, "设计走查").citedSubjects.isEmpty())
    }

    @Test fun placeholderDocumentationDoesNotBypassRealNumericOtpProtection() {
        val withCode = pr.copy(bodyPlain = "${pr.bodyPlain}\n备用值 438027")
        val audit = PrivacyGuard.audit(withCode)
        assertEquals(PrivacyGuardDecision.SOFT_REDACTED_OTP, audit.decision)
        assertEquals("", audit.sanitizedText)
        assertFalse(PrivacyGuard.audit(withCode, allowSoftOtpRedaction = true).sanitizedText.contains("438027"))
    }

    private fun repositories(store: app.omnimail.core.data.db.RecordStore) =
        DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
}

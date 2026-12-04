package app.omnimail.android

import app.omnimail.android.mock.MockOmniMailRepositoryBundle
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.state.OmniSessionViewModel
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.component.OmniRootTab
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class MockBundleAndViewModelTest {

    private val testDispatcher = StandardTestDispatcher()

    @Before
    fun setUp() {
        Dispatchers.setMain(testDispatcher)
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    @Test
    fun archiveAndUndoRestoresMessageToInbox() = runTest {
        val bundle = MockOmniMailRepositoryBundle()
        val initial = bundle.mail.observeMessages(OmniDemoSeed.DEFAULT_SPACE_ID).first()
        val targetId = initial.first().id

        bundle.mail.archiveMessages(listOf(targetId))
        val afterArchive = bundle.mail.observeMessages(OmniDemoSeed.DEFAULT_SPACE_ID).first()
        assertFalse(afterArchive.any { it.id == targetId })

        bundle.mail.undoLastMailAction(listOf(targetId))
        val afterUndo = bundle.mail.observeMessages(OmniDemoSeed.DEFAULT_SPACE_ID).first()
        assertTrue(afterUndo.any { it.id == targetId })
    }

    @Test
    fun preSendGuardAndOutboxUndoWorkDeterministically() = runTest {
        val bundle = MockOmniMailRepositoryBundle()
        val draftMissingAtt = ComposeDraft(
            id = "d-1",
            spaceId = OmniDemoSeed.DEFAULT_SPACE_ID,
            fromAccountId = "acc-gmail",
            to = listOf("zhixia@design.studio"),
            subject = "设计走查反馈",
            body = "您好，请查收附件中的最新参数清单。"
        )
        val guard = bundle.composeOutbox.inspectPreSendGuard(draftMissingAtt)
        assertTrue(guard.mentionsAttachmentWithoutFile)

        val job = bundle.composeOutbox.enqueueSend(draftMissingAtt)
        assertTrue(bundle.composeOutbox.cancelUndoableOutboxJob(job.id))
    }

    @Test
    fun privacyGuardRedactsOtpAndBlocksPrivateKey() = runTest {
        val bundle = MockOmniMailRepositoryBundle()
        val otpMail = OmniDemoSeed.messages.first { it.otpSignal != null }
        val otpAudit = bundle.aiAssistant.auditMailPrivacy(otpMail, allowSoftOtpRedaction = true)
        assertEquals(PrivacyGuardDecision.SOFT_REDACTED_OTP, otpAudit.decision)
        assertTrue(otpAudit.sanitizedText.contains("[REDACTED_CODE]"))

        val vaultMail = bundle.mail.observeMessages(OmniDemoSeed.PERSONAL_SPACE_ID).first().first()
        val vaultAudit = bundle.aiAssistant.auditMailPrivacy(vaultMail)
        assertEquals(PrivacyGuardDecision.HARD_BLOCKED_SENSITIVE, vaultAudit.decision)
    }

    @Test
    fun searchRsvpAndSessionNavigationFlowWork() = runTest {
        val bundle = MockOmniMailRepositoryBundle()
        val hits = bundle.mail.searchMessages(
            MailSearchQuery(keyword = "Figma", spaceId = OmniDemoSeed.DEFAULT_SPACE_ID, vipOnly = true)
        )
        assertEquals(1, hits.size)

        bundle.calendarRules.respondToInvite("evt-201", RsvpStatus.ACCEPTED)
        val updatedMsg = bundle.mail.observeMessageDetail("msg-101").first()
        assertEquals(RsvpStatus.ACCEPTED, updatedMsg?.inviteCard?.rsvpStatus)

        bundle.settingsSecurity.updateThemeMode(ThemeMode.DARK)
        val vm = OmniSessionViewModel(bundle)
        advanceUntilIdle()
        assertEquals(ThemeMode.DARK, vm.uiState.value.settings.themeMode)

        vm.selectSegment(MailFilterSegment.STARRED)
        advanceUntilIdle()
        assertTrue(vm.uiState.value.inboxMessages.all { it.isStarred })

        vm.selectTab(OmniRootTab.FOLDERS)
        vm.navigateTo(OmniScreenRoute.FolderMessages(SystemFolderKind.ARCHIVE, "已归档"))
        assertTrue(vm.navigateBack())
        assertEquals(OmniScreenRoute.RootTabs, vm.uiState.value.currentRoute)

        assertFalse(bundle.workspaceAccounts.repairAccountCredential("acc-corp", "123"))
        assertTrue(bundle.workspaceAccounts.repairAccountCredential("acc-corp", "valid-secret-6"))
    }
}

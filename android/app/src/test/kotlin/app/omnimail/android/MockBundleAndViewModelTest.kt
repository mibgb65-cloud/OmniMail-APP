package app.omnimail.android

import app.omnimail.android.mock.MockOmniMailRepositoryBundle
import app.omnimail.android.notification.OmniMailNotificationNotifier
import app.omnimail.android.ui.OmniRouteFrame
import app.omnimail.android.ui.display.DisplayModeSpec
import app.omnimail.android.ui.display.selectTargetDisplayMode
import app.omnimail.android.ui.navigation.OmniScreenRoute
import app.omnimail.android.ui.resolveRouteTransition
import app.omnimail.android.ui.state.OmniSessionViewModel
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailFilterSegment
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.PrivacyGuardDecision
import app.omnimail.core.contract.model.RefreshRatePolicy
import app.omnimail.core.contract.model.RsvpStatus
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.designsystem.component.OmniRootTab
import app.omnimail.core.designsystem.theme.parseHexColor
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
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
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

        val gmailDark = parseHexColor("#EA4335", ensureReadableOnDark = true)
        assertTrue(gmailDark.red > gmailDark.blue + 0.15f)
        val outlookDark = parseHexColor("#0078D4", ensureReadableOnDark = true)
        assertTrue(outlookDark.blue > outlookDark.red + 0.15f)

        assertFalse(bundle.workspaceAccounts.repairAccountCredential("acc-corp", "123"))
        assertTrue(bundle.workspaceAccounts.repairAccountCredential("acc-corp", "valid-secret-6"))
    }

    @Test
    fun routeFrameKeysAndTransitionZIndexMaintainSpatialOrder() = runTest {
        val root = OmniRouteFrame(depth = 1, route = OmniScreenRoute.RootTabs)
        val detail = OmniRouteFrame(depth = 2, route = OmniScreenRoute.MailDetail("msg-101"))
        val compose = OmniRouteFrame(depth = 3, route = OmniScreenRoute.Compose(initialTo = "a@b.com"))

        val pushDetail = resolveRouteTransition(root, detail, detail.depth.toFloat())
        val pushCompose = resolveRouteTransition(detail, compose, compose.depth.toFloat())
        val popCompose = resolveRouteTransition(compose, detail, detail.depth.toFloat())
        val popDetail = resolveRouteTransition(detail, root, root.depth.toFloat())

        assertTrue(pushDetail.targetContentZIndex > root.depth.toFloat())
        assertTrue(pushCompose.targetContentZIndex > pushDetail.targetContentZIndex)
        assertEquals(2f, popCompose.targetContentZIndex)
        assertEquals(1f, popDetail.targetContentZIndex)
        assertTrue(detail.stateKey != compose.stateKey)
    }

    @Test
    fun displayModeNegotiatorPicksSameResolutionPeakForLtpoAnd60HzForStandard() {
        val active = DisplayModeSpec(modeId = 1, width = 1440, height = 3200, refreshRate = 60f)
        val modes = listOf(
            active,
            DisplayModeSpec(modeId = 2, width = 1440, height = 3200, refreshRate = 90f),
            DisplayModeSpec(modeId = 3, width = 1440, height = 3200, refreshRate = 120f),
            DisplayModeSpec(modeId = 4, width = 1080, height = 2400, refreshRate = 144f)
        )
        assertEquals(3, selectTargetDisplayMode(active, modes, RefreshRatePolicy.ADAPTIVE_LTPO).modeId)
        assertEquals(3, selectTargetDisplayMode(active, modes, RefreshRatePolicy.HIGH_MAX).modeId)
        assertEquals(1, selectTargetDisplayMode(active, modes, RefreshRatePolicy.STANDARD_60).modeId)
    }

    @Test
    fun externalOAuthCallbackConnectsAccountAndResetsToRoot() = runTest {
        val bundle = MockOmniMailRepositoryBundle()
        val vm = OmniSessionViewModel(bundle)
        advanceUntilIdle()
        vm.navigateTo(OmniScreenRoute.Onboarding)
        vm.completeExternalOAuthCallback("app.omnimail.android:/oauth2redirect?code=mock_code_123&state=mock-state")
        advanceUntilIdle()
        assertEquals(OmniScreenRoute.RootTabs, vm.uiState.value.currentRoute)
        assertTrue(vm.uiState.value.accounts.any { it.email == "oauth.mock@gmail.com" })
    }

    @Test
    fun notificationSpecMasksPrivateVaultAndExposesOtpOnlyWhenUnmasked() = runTest {
        val otpMail = OmniDemoSeed.messages.first { it.otpSignal != null }
        val publicWs = OmniDemoSeed.workspaces.first { !it.isPrivateVault }
        val privateWs = OmniDemoSeed.workspaces.first { it.isPrivateVault }

        val normalSpec = OmniMailNotificationNotifier.buildPreviewSpec(publicWs, AppSettingsSnapshot(maskNotificationPreview = false), otpMail)
        assertEquals("482916", normalSpec.otpActionCode)
        assertTrue(normalSpec.title.contains(otpMail.senderName))

        val maskedSpec = OmniMailNotificationNotifier.buildPreviewSpec(privateWs, AppSettingsSnapshot(maskNotificationPreview = false), otpMail)
        assertNull(maskedSpec.otpActionCode)
        assertFalse(maskedSpec.title.contains(otpMail.senderName))

        val bundle = MockOmniMailRepositoryBundle()
        assertNotNull(bundle.mail.loadCachedAttachment("msg-102", "att-4"))
    }
}

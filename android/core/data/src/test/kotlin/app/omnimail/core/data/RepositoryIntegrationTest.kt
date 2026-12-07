package app.omnimail.core.data

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.repository.accountKey
import app.omnimail.core.data.security.InMemoryEncryptedVault
import app.omnimail.core.data.service.*
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

class RepositoryIntegrationTest {
    @Test fun seedFiltersReadStarArchiveAndUndoDoNotCrossSpaces() = runTest {
        val store = memoryStore()
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
        val firstSpace = repo.workspaceAccounts.observeActiveWorkspaceId().first()
        val message = OmniDemoSeed.messages.first { it.spaceId == firstSpace }.copy(id = "searchable",
            folder = SystemFolderKind.INBOX, subject = "中文全文检索", bodyPlain = "the HEMISPHERE",
            isUnread = true, isStarred = true, isVip = true,
            attachments = listOf(MailAttachment("custom-attachment", "searchable", "季度复盘.pdf", "application/pdf", "1 B")))
        store.write(firstSpace) { putMessage(message) }
        val query = MailSearchQuery("季度复盘", firstSpace, message.accountId, SystemFolderKind.INBOX,
            unreadOnly = true, starredOnly = true, hasAttachmentOnly = true, vipOnly = true)
        assertEquals("searchable", repo.mail.searchMessages(query).single().id)
        assertEquals(message, repo.mail.searchMessages(query.copy(keyword = "hemisphere")).single())
        assertEquals(message, repo.mail.searchMessages(query.copy(keyword = "全文")).single())
        repo.mail.toggleRead(listOf(message.id), false)
        assertTrue(repo.mail.searchMessages(query).isEmpty())
        repo.mail.toggleStar(message.id)
        repo.mail.archiveMessages(listOf(message.id))
        assertEquals(SystemFolderKind.ARCHIVE, repo.mail.observeMessageDetail(message.id).first()!!.folder)
        repo.mail.undoLastMailAction(listOf(message.id))
        val current = repo.mail.observeMessageDetail(message.id).first()!!
        assertEquals(SystemFolderKind.INBOX, current.folder)
        assertFalse(current.isStarred)
        assertFalse(current.isUnread)
        val other = repo.workspaceAccounts.createWorkspace("隔离测试", true)
        repo.workspaceAccounts.switchWorkspace(other.id)
        assertNull(repo.mail.observeMessageDetail(message.id).first())
        assertTrue(repo.mail.searchMessages(query.copy(spaceId = other.id)).isEmpty())
        repo.mail.moveToTrash(listOf(message.id))
        repo.workspaceAccounts.switchWorkspace(firstSpace)
        assertEquals(SystemFolderKind.INBOX, repo.mail.observeMessageDetail(message.id).first()!!.folder)
        assertTrue(repo.mail.observeFolderCounters(firstSpace, message.accountId).first().any { it.totalCount > 0 })
        repo.settingsSecurity.clearWorkspaceLocalCache(firstSpace)
        assertTrue(repo.mail.observeAttachments(firstSpace).first().isEmpty())
        assertTrue(repo.mail.searchMessages(query.copy(keyword = "", folder = null)).isEmpty())
        assertTrue(repo.workspaceAccounts.observeAccounts(firstSpace).first().isNotEmpty())
    }

    @Test fun persistsSettingsAndKeepsCredentialsInTheirWorkspace() = runTest {
        val vault = InMemoryEncryptedVault()
        val store = memoryStore(false)
        val repo = DataRepositories(store, MemorySettings(), vault, ConnectionProbeService(fakeProbe()))
        assertTrue(repo.workspaceAccounts.observeWorkspaces().first().isEmpty())
        val one = repo.workspaceAccounts.createWorkspace("工作", false)
        val two = repo.workspaceAccounts.createWorkspace("个人", false)
        repo.settingsSecurity.updateThemeMode(ThemeMode.DARK)
        assertEquals(ThemeMode.DARK, repo.settingsSecurity.observeSettings().first().themeMode)
        repo.settingsSecurity.putEncryptedSecret("ai.apiKey", "synthetic-ai-key")
        val account = repo.workspaceAccounts.connectAccount(one.id, "Gmail", "a@gmail.com",
            "abcd efgh ijkl mnop", MailProviderType.GMAIL)
        assertEquals("abcdefghijklmnop", vault.get(one.id, accountKey(account.id)))
        assertTrue(repo.workspaceAccounts.repairAccountCredential(account.id, "mnop qrst uvwx yzab"))
        assertEquals("mnopqrstuvwxyzab", vault.get(one.id, accountKey(account.id)))
        repo.workspaceAccounts.switchWorkspace(two.id)
        assertFalse(repo.settingsSecurity.hasEncryptedSecret("ai.apiKey"))
        assertFalse(repo.workspaceAccounts.repairAccountCredential(account.id, "abcdefghijklmnop"))
        repo.workspaceAccounts.switchWorkspace(one.id)
        repo.settingsSecurity.clearWorkspaceLocalCache(one.id)
        assertTrue(repo.settingsSecurity.hasEncryptedSecret("ai.apiKey"))
        repo.workspaceAccounts.removeAccount(account.id)
        assertNull(vault.get(one.id, accountKey(account.id)))
    }

    @Test fun undoWindowMakesNoTransportCallsAndRetryRequiresCredentialRepair() = runTest {
        var now = 10_000L
        var sent = 0
        val store = memoryStore(false)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(),
            ConnectionProbeService(fakeProbe())) { now }
        val space = repo.workspaceAccounts.createWorkspace("发送测试", false)
        val account = repo.workspaceAccounts.connectAccount(space.id, "Gmail", "a@gmail.com",
            "abcdefghijklmnop", MailProviderType.GMAIL)
        val dispatcher = OutboxDispatcher(store, OutboxTransport {
            if (++sent == 1) {
                store.write(space.id) { put(ACCOUNT, account.id, account.copy(syncState = SyncHealthState.AUTH_EXPIRED)) }
                Delivery.Failed("凭据已过期")
            } else Delivery.Sent
        }) { now }
        val draft = ComposeDraft("draft", space.id, account.id, to = listOf("partner@omnimail.dev"), subject = "示例")
        val first = repo.composeOutbox.enqueueSend(draft)
        dispatcher.dispatchDue(space.id)
        assertEquals(0, sent)
        assertTrue(repo.composeOutbox.cancelUndoableOutboxJob(first.id))
        assertNotNull(store.read(space.id) { get<ComposeDraft>(DRAFT, draft.id) })
        val second = repo.composeOutbox.enqueueSend(draft.copy(scheduledEpochMs = now + 40_000))
        assertEquals(OutboxJobState.SCHEDULED, second.state)
        now += 40_000
        assertFalse(repo.composeOutbox.cancelUndoableOutboxJob(second.id))
        dispatcher.dispatchDue(space.id)
        assertEquals(OutboxJobState.FAILED_RETRYABLE, repo.composeOutbox.retryFailedOutboxJob(second.id)!!.state)
        assertTrue(repo.workspaceAccounts.repairAccountCredential(account.id, "abcdefghijklmnop"))
        assertEquals(OutboxJobState.QUEUED_UNDOABLE, repo.composeOutbox.retryFailedOutboxJob(second.id)!!.state)
        now += 1_000
        dispatcher.dispatchDue(space.id)
        dispatcher.dispatchDue(space.id)
        assertEquals(2, sent)
        assertEquals(OutboxJobState.SENT, repo.composeOutbox.observeOutboxJobs(space.id).first().single().state)
    }

    @Test fun interruptedSendingIsNeverAutomaticallyRetried() = runTest {
        val store = memoryStore(false)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
        val space = repo.workspaceAccounts.createWorkspace("恢复测试", false)
        val job = OutboxJob("job", space.id, "account", "", "", OutboxJobState.SENDING, "")
        store.write(space.id) { put(OUTBOX, job.id, PendingSend(job, null, 0)) }
        val dispatcher = OutboxDispatcher(store, OutboxTransport { error("不得重复发送") }) { 100 }
        dispatcher.recover(space.id)
        dispatcher.dispatchDue(space.id)
        assertEquals(OutboxJobState.FAILED_RETRYABLE, repo.composeOutbox.observeOutboxJobs(space.id).first().single().state)
        assertNull(repo.composeOutbox.retryFailedOutboxJob(job.id))
    }

    @Test fun mergesContactsTransactionallyAndPersistsLocalRsvp() = runTest {
        val store = memoryStore()
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(),
            ConnectionProbeService(fakeProbe()))
        val id = repo.workspaceAccounts.observeActiveWorkspaceId().first()
        val contact = repo.peopleContacts.observeContacts(id).first().first()
        val alias = contact.copy(id = "local-dup", primaryEmail = contact.primaryEmail.replace("@", "+test@"))
        store.write(id) { put(CONTACT, alias.id, alias) }
        val group = repo.peopleContacts.observeDuplicateCandidates(id).first().first { alias.id in it.contactIds }
        assertTrue(repo.peopleContacts.mergeDuplicateGroup(group.groupId))
        assertFalse(repo.peopleContacts.observeDuplicateCandidates(id).first().any { alias.id in it.contactIds })
        val event = repo.calendarRules.observeAgendaEvents(id).first().first()
        repo.calendarRules.respondToInvite(event.id, RsvpStatus.TENTATIVE)
        assertEquals(RsvpStatus.TENTATIVE, repo.calendarRules.observeAgendaEvents(id).first()
            .first { it.id == event.id }.rsvpStatus)
    }
}

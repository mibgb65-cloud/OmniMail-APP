package app.omnimail.core.data

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.db.RecordKind.META
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.*
import app.omnimail.core.data.security.InMemoryEncryptedVault
import app.omnimail.core.data.service.BackfillTransport
import app.omnimail.core.data.service.HistoryBackfillCoordinator
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.io.IOException
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

class HistoryBackfillAndPaginationTest {

    @Test
    fun imapBackfillWalksChunksResetsOnUidValidityChangeAndSearchesContacts() {
        val rawMsg = "From: Peer <peer@example.com>\r\nTo: me@163.com\r\nSubject: Hist\r\n\r\nBody\r\n".toByteArray()
        fun serverFor(validity: String, uids: List<Int>, fetchedUids: List<Int>): ByteArray {
            val head = buildString {
                append("* OK Ready\r\na01 OK ID\r\na02 OK LOGIN\r\na02i OK ID\r\n")
                append("* OK [UIDVALIDITY $validity] ok\r\nb01 OK EXAMINE\r\n")
                append("* SEARCH ${uids.joinToString(" ")}\r\nb02 OK SEARCH\r\n")
            }.toByteArray()
            val fetches = fetchedUids.map { u ->
                "* 1 FETCH (UID $u FLAGS (\\Seen) BODY[]<0> {${rawMsg.size}}\r\n".toByteArray() +
                    rawMsg + ")\r\na05 OK FETCH\r\n".toByteArray()
            }.fold(ByteArray(0)) { a, b -> a + b }
            return head + fetches
        }
        val acc = OmniDemoSeed.accounts.first().copy(email = "me@163.com", provider = MailProviderType.NETEASE_163)
        val client = ImapHistoryBackfillClient()

        val c1 = client.fetchChunkSession(
            MailWire(ByteArrayInputStream(serverFor("500", listOf(10, 20, 30, 40), listOf(30, 40))), ByteArrayOutputStream()),
            acc, "mock-secret", BackfillCheckpoint(windowDays = 0), windowDays = 0, chunkSize = 2
        )
        assertEquals(2, c1.messages.size)
        assertEquals(30L, c1.nextCheckpoint.upperBoundUid)
        assertFalse(c1.nextCheckpoint.completed)

        val c2 = client.fetchChunkSession(
            MailWire(ByteArrayInputStream(serverFor("500", listOf(10, 20, 30, 40), listOf(10, 20))), ByteArrayOutputStream()),
            acc, "mock-secret", c1.nextCheckpoint, windowDays = 0, chunkSize = 2
        )
        assertTrue(c2.nextCheckpoint.completed)
        assertEquals(4, c2.nextCheckpoint.fetchedSoFar)

        val rebuilt = client.fetchChunkSession(
            MailWire(ByteArrayInputStream(serverFor("999", listOf(7, 8), listOf(7, 8))), ByteArrayOutputStream()),
            acc, "mock-secret", c2.nextCheckpoint, windowDays = 0, chunkSize = 2
        )
        assertEquals("999", rebuilt.nextCheckpoint.uidValidity)
        assertEquals(2, rebuilt.nextCheckpoint.fetchedSoFar)

        val contactWireBytes = (
            "* OK Ready\r\na01 OK ID\r\na02 OK LOGIN\r\na02i OK ID\r\n* OK [UIDVALIDITY 500]\r\nc01 OK EXAMINE\r\n" +
                "* SEARCH 12\r\ncf0 OK\r\n* SEARCH 15\r\nct0 OK\r\n" +
                "* 1 FETCH (UID 12 FLAGS (\\Seen) BODY[]<0> {${rawMsg.size}}\r\n"
            ).toByteArray() + rawMsg + ")\r\na05 OK\r\n* 2 FETCH (UID 15 FLAGS () BODY[]<0> {${rawMsg.size}}\r\n".toByteArray() +
            rawMsg + ")\r\na05 OK\r\n".toByteArray()
        val contactOut = ByteArrayOutputStream()
        val contactHits = client.fetchByContactSession(
            MailWire(ByteArrayInputStream(contactWireBytes), contactOut), acc, "mock-secret", listOf("peer@example.com"), emptySet()
        )
        assertEquals(2, contactHits.size)
        assertTrue(contactOut.toString().contains("UID SEARCH FROM \"peer@example.com\""))
    }

    @Test
    fun coordinatorResumesAcrossFailureIngestsSilentlyAndKeepsCheckpointDuringContactBackfill() = runTest {
        var notificationsTriggered = 0
        OmniMailDataModule.setSyncIngestionListener { _, _, _, _ -> notificationsTriggered++ }
        try {
            var failOnSecondCall = true
            val fakeTransport = object : BackfillTransport {
                override suspend fun fetchFolderChunk(
                    account: MailAccount, endpoint: MailEndpoints, secret: String,
                    checkpoint: BackfillCheckpoint, windowDays: Int, mailboxName: String, folderKind: SystemFolderKind,
                    route: ResolvedNetworkRoute
                ): BackfillChunkResult {
                    if (checkpoint.fetchedSoFar == 0) {
                        val m1 = syntheticMail(account, "bf-40", "first@peer.org", 4_000L, folderKind)
                        return BackfillChunkResult(listOf(m1), BackfillCheckpoint("v1", 40L, 1, 2, completed = false, windowDays = windowDays))
                    }
                    if (failOnSecondCall) {
                        failOnSecondCall = false
                        throw IOException("transient-drop")
                    }
                    val m2 = syntheticMail(account, "bf-20", "first@peer.org", 2_000L, folderKind)
                    return BackfillChunkResult(listOf(m2), BackfillCheckpoint("v1", 20L, 2, 2, completed = true, windowDays = windowDays))
                }

                override suspend fun listSpamTrashFolders(
                    account: MailAccount, endpoint: MailEndpoints, secret: String, route: ResolvedNetworkRoute
                ) = listOf("Junk" to SystemFolderKind.SPAM)

                override suspend fun fetchContactMessages(
                    account: MailAccount, endpoint: MailEndpoints, secret: String, addresses: List<String>, existingIds: Set<String>,
                    route: ResolvedNetworkRoute
                ) = listOf(syntheticMail(account, "contact-older-1", addresses.first(), 1_000L, SystemFolderKind.INBOX))
            }

            val store = memoryStore(seed = false)
            val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()), backfillTransport = fakeTransport)
            val ws = repo.workspaceAccounts.createWorkspace("回填空间", false)
            val acc = repo.workspaceAccounts.connectAccount(ws.id, "Gmail", "live@gmail.com", "abcd efgh ijkl mnop", MailProviderType.GMAIL)
            repo.settingsSecurity.updateSettings { it.copy(syncWindowDays = 0, backfillIncludeSpamTrash = true) }
            assertEquals("全部历史", formatSyncWindowLabel(repo.settingsSecurity.observeSettings().first().syncWindowDays))

            repo.mail.startHistoryBackfill(ws.id, acc.id)
            assertEquals(HistoryBackfillRunState.ERROR, repo.mail.observeBackfillProgress(ws.id).first().state)

            repo.mail.setHistoryBackfillPaused(ws.id, true)
            assertEquals(HistoryBackfillRunState.PAUSED, repo.mail.observeBackfillProgress(ws.id).first().state)

            repo.mail.setHistoryBackfillPaused(ws.id, false)
            val done = repo.mail.observeBackfillProgress(ws.id).first()
            assertEquals(HistoryBackfillRunState.COMPLETED, done.state)
            assertEquals(0, notificationsTriggered)

            val savedCkpt = store.read(ws.id) { get<BackfillCheckpoint>(META, HistoryBackfillCoordinator.checkpointKey(acc.id, SystemFolderKind.INBOX)) }!!
            val threads = repo.peopleContacts.observePeopleThreads(ws.id).first()
            val targetThread = threads.first { it.primaryEmail == "first@peer.org" }
            val addedByContact = repo.peopleContacts.backfillContactHistory(ws.id, targetThread.id)
            assertEquals(1, addedByContact)
            val ckptAfterContact = store.read(ws.id) { get<BackfillCheckpoint>(META, HistoryBackfillCoordinator.checkpointKey(acc.id, SystemFolderKind.INBOX)) }!!
            assertEquals(savedCkpt, ckptAfterContact)
            assertEquals(0, notificationsTriggered)
        } finally {
            OmniMailDataModule.setSyncIngestionListener(null)
        }
    }

    @Test
    fun paginatesDirectAndDigestChatBubblesWithMonotonicCursor() = runTest {
        val store = memoryStore(seed = false)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
        val ws = repo.workspaceAccounts.createWorkspace("分页空间", false)
        val acc = repo.workspaceAccounts.connectAccount(ws.id, "QQ", "owner@qq.com", "real-auth-secret", MailProviderType.QQ)
        store.write(ws.id) {
            (1..65).forEach { i ->
                putMessage(syntheticMail(acc, "dm-$i", "friend@example.com", i * 1_000L, SystemFolderKind.INBOX, body = "Msg #$i"))
            }
            (1..25).forEach { i ->
                putMessage(syntheticMail(acc, "nt-$i", "noreply@alerts.io", i * 1_000L, SystemFolderKind.NOTIFICATIONS_BOX, body = "Alert #$i"))
            }
        }
        val threads = repo.peopleContacts.observePeopleThreads(ws.id).first()
        val dmThread = threads.first { it.primaryEmail == "friend@example.com" }
        val digestThread = threads.first { it.primaryEmail == "noreply@alerts.io" }

        val p1 = repo.peopleContacts.loadChatBubblesPage(dmThread.id, beforeCursor = null)
        assertEquals(50, p1.items.size)
        assertTrue(p1.hasMoreLocal)
        assertEquals(65, p1.totalLocalCount)
        assertEquals("Msg #65", p1.items.last().strippedText)

        val p2 = repo.peopleContacts.loadChatBubblesPage(dmThread.id, beforeCursor = p1.nextCursor)
        assertEquals(15, p2.items.size)
        assertFalse(p2.hasMoreLocal)
        assertNull(p2.nextCursor)
        assertEquals("Msg #1", p2.items.first().strippedText)
        assertTrue((p2.items.map { it.id }.toSet() intersect p1.items.map { it.id }.toSet()).isEmpty())

        val digestPage = repo.peopleContacts.loadChatBubblesPage(digestThread.id, beforeCursor = null)
        assertEquals(20, digestPage.items.size)
        assertTrue(digestPage.hasMoreLocal)
    }

    private fun syntheticMail(
        acc: MailAccount, id: String, sender: String, ts: Long, folder: SystemFolderKind, body: String = "Hello"
    ) = MailMessage(
        id = id, threadId = "thr-$id", accountId = acc.id, spaceId = acc.spaceId, folder = folder,
        senderName = sender.substringBefore('@'), senderEmail = sender, senderAvatarText = "P", senderAvatarHex = "#2563EB",
        recipients = listOf(acc.email), subject = "Subj $id", snippet = body, bodyPlain = body,
        timestampEpochMs = ts, timeLabel = "12:00", isUnread = true
    )
}

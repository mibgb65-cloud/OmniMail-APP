package app.omnimail.core.data

import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.data.db.RecordKind.OUTBOX
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.protocol.MailEndpoints
import app.omnimail.core.data.protocol.ProbeTransport
import app.omnimail.core.data.repository.MailChannels
import app.omnimail.core.data.repository.accountKey
import app.omnimail.core.data.repository.sandboxAccountKey
import app.omnimail.core.data.security.InMemoryEncryptedVault
import app.omnimail.core.data.security.credentialKeyAllowed
import app.omnimail.core.data.service.Delivery
import app.omnimail.core.data.service.OutboxDispatcher
import app.omnimail.core.data.service.OutboxTransport
import app.omnimail.core.data.service.PendingSend
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

class SandboxCompatibilityTest {
    private val noNetwork = object : ProbeTransport {
        override suspend fun dns(endpoints: MailEndpoints, route: ResolvedNetworkRoute) = error("不应解析 DNS")
        override suspend fun tls(endpoints: MailEndpoints, route: ResolvedNetworkRoute) = error("不应建立 TLS 连接")
        override suspend fun inbound(
            endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType, route: ResolvedNetworkRoute
        ): Boolean = error("不应请求入站服务器")
        override suspend fun outbound(
            endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType, route: ResolvedNetworkRoute
        ) = error("不应请求出站服务器")
    }
    private val probe = ConnectionProbeService(noNetwork)

    @Test fun softwareKeyIsAllowedOnlyByDebuggableApplicationPolicy() {
        assertTrue(credentialKeyAllowed(hardwareBacked = false, debuggable = true))
        assertFalse(credentialKeyAllowed(hardwareBacked = false, debuggable = false))
        assertTrue(credentialKeyAllowed(hardwareBacked = true, debuggable = false))
    }

    @Test fun demoDomainsAndOfflineSettingNeverCallRealTransport() = runTest {
        for (domain in listOf("example.com", "team.example.org", "example.net", "omnimail.dev",
            "CORE.OMNIMAIL.ORG", "mail.test", "mail.local")) {
            val report = probe.probe("dev@$domain", "sandbox-good", MailProviderType.CUSTOM_IMAP)
            assertTrue(domain, report.allPassed)
            assertTrue(report.steps.all { it.detail == "本地沙盒离线核验通过" && it.latencyMs == 0 })
        }
        assertTrue(probe.probe("dev@gmail.com", "sandbox-good", MailProviderType.GMAIL,
            offlineModeSimulated = true).allPassed)
        assertTrue(probe.probe("dev@corporate.net", "sandbox-good", MailProviderType.CUSTOM_IMAP,
            "imap.office.local:993", "smtp.office.local:465").allPassed)
        assertTrue(probe.probe("dev@corporate.net", "sandbox-good", MailProviderType.FASTMAIL_JMAP,
            "https://jmap.office.local/session", "").allPassed)
    }

    @Test fun invalidSandboxSecretStopsAtInboundButInvalidPortStopsBeforeNetwork() = runTest {
        for (value in listOf("", "short", "some-INVALID", "sure-Fail", "a b  c d", "long\rcandidate")) {
            val report = probe.probe("dev@core.omnimail.org", value, MailProviderType.CUSTOM_IMAP)
            assertFalse(report.allPassed)
            assertEquals(listOf(true, true, false, false), report.steps.map { it.passed })
            assertTrue(report.steps[2].detail.contains("凭据被拒绝"))
            assertEquals("未执行", report.steps[3].detail)
        }
        val invalidPort = probe.probe("dev@example.org", "sandbox-good", MailProviderType.CUSTOM_IMAP,
            "imap.example.org:65536", "smtp.example.org")
        assertTrue(invalidPort.steps.none { it.passed })
        assertTrue(invalidPort.failureActionHint.contains("参数"))
    }

    @Test fun offlineGmailOnboardingKeepsSandboxCredentialsOutOfRealTransport() = runTest {
        val vault = InMemoryEncryptedVault()
        val store = memoryStore(seed = false)
        val repo = DataRepositories(store, MemorySettings(), vault, probe)
        val space = repo.workspaceAccounts.createWorkspace("离线接入", false)
        repo.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = true) }
        val email = "dev@gmail.com"
        assertTrue(repo.workspaceAccounts.probeConnection(email, "sandbox-good", MailProviderType.GMAIL).allPassed)
        val account = repo.workspaceAccounts.connectAccount(space.id, "测试账号", email, "sandbox-good",
            MailProviderType.GMAIL)
        assertEquals("本地沙盒离线核验通过", account.statusNote)
        assertEquals("sandbox-good", vault.get(space.id, sandboxAccountKey(account.id)))
        assertNull(vault.get(space.id, accountKey(account.id)))
        repo.settingsSecurity.updateSettings { it.copy(offlineModeSimulated = false) }
        assertEquals(0, repo.mail.refreshSync(space.id, account.id))
        val draft = app.omnimail.core.contract.model.ComposeDraft("d", space.id, account.id, to = listOf("a@example.org"))
        val delivery = MailChannels(store, vault).send(draft)
        assertEquals(Delivery.Failed("本地沙盒账号不进行真实投递"), delivery)
        repo.workspaceAccounts.removeAccount(account.id)
        assertNull(vault.get(space.id, sandboxAccountKey(account.id)))
    }

    @Test fun demoOutboxCompletesLocallyAndRetriesOnlyAfterCredentialRepair() = runTest {
        var now = 10_000L
        val store = memoryStore { now }
        val vault = InMemoryEncryptedVault()
        val repo = DataRepositories(store, MemorySettings(), vault, probe) { now }
        val space = repo.workspaceAccounts.observeActiveWorkspaceId().first()
        val dispatcher = OutboxDispatcher(store, OutboxTransport { error("演示任务不得真实投递") }) { now }
        suspend fun job(id: String) = repo.composeOutbox.observeOutboxJobs(space).first().single { it.id == id }
        assertEquals(OutboxJobState.QUEUED_UNDOABLE, job("job-1").state)
        assertEquals(8, job("job-1").undoRemainingSeconds)
        // 兼容已有数据库中尚未标记为 demo 的旧种子。
        store.write(space) { put(OUTBOX, "job-1", get<PendingSend>(OUTBOX, "job-1")!!.copy(demo = false)) }
        now += 8_000
        dispatcher.dispatchDue(space, offline = true)
        assertEquals(OutboxJobState.SENT, job("job-1").state)
        assertTrue(job("job-1").diagnosticMessage.contains("未投递"))
        assertEquals(OutboxJobState.FAILED_RETRYABLE, job("job-3").state)
        assertTrue(job("job-3").diagnosticMessage.contains("SMTP 535"))
        assertEquals(OutboxJobState.FAILED_RETRYABLE, repo.composeOutbox.retryFailedOutboxJob("job-3")?.state)
        assertFalse(repo.workspaceAccounts.repairAccountCredential("acc-corp", "invalid-test"))
        assertTrue(repo.workspaceAccounts.repairAccountCredential("acc-corp", "new-synthetic"))
        val account = repo.workspaceAccounts.observeAccounts(space).first().single { it.id == "acc-corp" }
        assertEquals(SyncHealthState.HEALTHY, account.syncState)
        assertTrue(account.statusNote.contains("沙盒"))
        assertNull(vault.get(space, accountKey(account.id)))
        assertEquals(OutboxJobState.QUEUED_UNDOABLE, repo.composeOutbox.retryFailedOutboxJob("job-3")?.state)
        now += 1_000
        dispatcher.dispatchDue(space, offline = true)
        assertEquals(OutboxJobState.SENT, job("job-3").state)
        assertEquals(OutboxJobState.SCHEDULED, job("job-2").state)
    }

    @Test fun restartingAnExistingDatabaseRepairsOnlyLegacyDemoFailures() = runTest {
        val now = { 100_000L }
        val store = memoryStore(now = now)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), probe, now)
        val space = repo.workspaceAccounts.observeActiveWorkspaceId().first()
        store.write(space) {
            val old = get<PendingSend>(OUTBOX, "job-1")!!
            put(OUTBOX, "job-1", old.copy(demo = false, job = old.job.copy(
                state = OutboxJobState.FAILED_RETRYABLE, diagnosticMessage = "演示任务不进行真实投递")))
        }
        repo.dispatcher.recover(space)
        val jobs = repo.composeOutbox.observeOutboxJobs(space).first().associateBy { it.id }
        assertEquals(OutboxJobState.SENT, jobs.getValue("job-1").state)
        assertEquals(OutboxJobState.FAILED_RETRYABLE, jobs.getValue("job-3").state)
    }
}

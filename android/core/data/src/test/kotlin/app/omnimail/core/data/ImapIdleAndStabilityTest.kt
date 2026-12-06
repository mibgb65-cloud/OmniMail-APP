package app.omnimail.core.data

import app.omnimail.core.contract.model.AccountAuthKind
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.data.db.RecordKind.ACCOUNT
import app.omnimail.core.data.db.RecordKind.META
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.protocol.IdleCycleOutcome
import app.omnimail.core.data.protocol.ImapIdleSession
import app.omnimail.core.data.protocol.MailWire
import app.omnimail.core.data.repository.EndpointConfig
import app.omnimail.core.data.repository.endpointKey
import app.omnimail.core.data.security.InMemoryEncryptedVault
import app.omnimail.core.data.service.ForegroundImapIdleManager
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.io.IOException
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger
import kotlin.concurrent.thread
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ImapIdleAndStabilityTest {

    @Test
    fun parsesRfc2177IdleNewMailTimeoutRenewAndUnsupportedResponses() {
        val session = ImapIdleSession()

        // 1. EXISTS 实时到达 -> 立即发送 DONE 并返回 NEW_MAIL_ARRIVED
        val outExists = ByteArrayOutputStream()
        val inExists = ByteArrayInputStream("+ idling\r\n* 42 EXISTS\r\ni02 OK IDLE completed\r\n".toByteArray())
        assertEquals(IdleCycleOutcome.NEW_MAIL_ARRIVED, session.runIdleTag(MailWire(inExists, outExists)))
        val sentCommands = outExists.toString(Charsets.UTF_8).lines().filter { it.isNotBlank() }
        assertEquals(listOf("i02 IDLE", "DONE"), sentCommands)

        // 2. 服务端拒绝 IDLE -> 返回 UNSUPPORTED
        val outUnsupported = ByteArrayOutputStream()
        val inUnsupported = ByteArrayInputStream("i02 BAD IDLE not supported\r\n".toByteArray())
        assertEquals(IdleCycleOutcome.UNSUPPORTED, session.runIdleTag(MailWire(inUnsupported, outUnsupported)))

        // 3. Socket 读超时保活续期 -> 自动发送 DONE 并返回 KEEPALIVE_RENEW
        ServerSocket(0, 4, InetAddress.getByName("127.0.0.1")).use { server ->
            val doneReceived = AtomicBoolean(false)
            val peer = thread(isDaemon = true) {
                server.accept().use { sock ->
                    val out = sock.getOutputStream()
                    val inp = sock.getInputStream().bufferedReader()
                    assertEquals("i02 IDLE", inp.readLine())
                    out.write("+ idling\r\n".toByteArray())
                    out.flush()
                    if (inp.readLine() == "DONE") {
                        doneReceived.set(true)
                        out.write("i02 OK IDLE renewed\r\n".toByteArray())
                        out.flush()
                    }
                }
            }
            Socket("127.0.0.1", server.localPort).use { client ->
                client.soTimeout = 80
                assertEquals(IdleCycleOutcome.KEEPALIVE_RENEW, session.runIdleTag(MailWire(client, timeoutSeconds = 5)))
            }
            peer.join(2_000)
            assertTrue(doneReceived.get())
        }
    }

    @Test
    fun managesForegroundIdleLifecycleBackoffAndImmediateBackgroundHandoff() = runBlocking {
        val store = memoryStore(seed = false)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
        val ws = repo.workspaceAccounts.createWorkspace("实时收信空间", false)
        repo.workspaceAccounts.switchWorkspace(ws.id)
        val accId = "acc-idle-live"
        val baseAccount = MailAccount(
            id = accId,
            spaceId = ws.id,
            displayName = "Gmail",
            email = "tester@gmail.com",
            provider = MailProviderType.GMAIL,
            authKind = AccountAuthKind.APP_PASSWORD,
            brandColorHex = "#EA4335",
            syncState = SyncHealthState.AUTH_EXPIRED
        )
        store.write(ws.id) {
            put(ACCOUNT, accId, baseAccount)
            put(META, endpointKey(accId), EndpointConfig(null, null, sandbox = false))
        }

        val syncTriggered = CountDownLatch(1)
        val enteredBlockingIdle = CountDownLatch(1)
        val abortInvoked = CountDownLatch(1)
        val releaseCycle = CountDownLatch(1)
        val cycleCounter = AtomicInteger(0)
        val workerScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

        try {
            val manager = ForegroundImapIdleManager(
                store = store,
                settings = repo.settingsSecurity,
                resolveSecret = { "abcd efgh ijkl mnop" },
                resolveRoute = { _, _ -> ResolvedNetworkRoute.ForceDirect },
                onMailArrivedSync = { s, a ->
                    if (s == ws.id && a == accId) syncTriggered.countDown()
                },
                scope = workerScope,
                transport = { _, _, _, _, registerAbort ->
                    when (cycleCounter.incrementAndGet()) {
                        1 -> IdleCycleOutcome.NEW_MAIL_ARRIVED
                        2 -> throw IOException("transient socket reset")
                        else -> {
                            registerAbort {
                                abortInvoked.countDown()
                                releaseCycle.countDown()
                            }
                            enteredBlockingIdle.countDown()
                            releaseCycle.await(3, TimeUnit.SECONDS)
                            IdleCycleOutcome.KEEPALIVE_RENEW
                        }
                    }
                },
                backoffScheduleMs = listOf(40L, 80L)
            )

            manager.startWatching()
            manager.setForegroundActive(true)
            delay(80L)
            // 鉴权失效账号严禁空转耗电开启 IDLE
            assertEquals(0, manager.activeIdleAccountCount)

            // 恢复为健康账号后自动拉起前台 IDLE 监听
            store.write(ws.id) { put(ACCOUNT, accId, baseAccount.copy(syncState = SyncHealthState.HEALTHY)) }
            assertTrue("EXISTS 到达后应触发增量同步", syncTriggered.await(3, TimeUnit.SECONDS))
            assertTrue("网络瞬断退避后应重连进入第 3 轮 IDLE", enteredBlockingIdle.await(3, TimeUnit.SECONDS))
            assertEquals(1, manager.activeIdleAccountCount)

            // 模拟退后台：立即触发 DONE 中断钩子并清空驻留协程，交接给 WorkManager
            manager.setForegroundActive(false)
            assertTrue("退后台应立即调用底层 Socket 中断钩子", abortInvoked.await(2, TimeUnit.SECONDS))
            assertEquals(0, manager.activeIdleAccountCount)
        } finally {
            workerScope.cancel()
        }
    }
}

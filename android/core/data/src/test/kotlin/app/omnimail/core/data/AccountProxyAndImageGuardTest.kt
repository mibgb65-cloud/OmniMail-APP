package app.omnimail.core.data

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.network.ProxyRouteResolver
import app.omnimail.core.data.network.ProxySocketDialer
import app.omnimail.core.data.network.ProxyUnreachableException
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.network.accountProxyPasswordKey
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.security.InMemoryEncryptedVault
import app.omnimail.core.data.security.InputBoundaryValidator
import java.io.InputStream
import java.net.InetAddress
import java.net.ServerSocket
import java.util.Base64
import java.util.concurrent.atomic.AtomicReference
import kotlin.concurrent.thread
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okio.Buffer
import org.junit.Assert.*
import org.junit.Test

class AccountProxyAndImageGuardTest {

    @Test
    fun dialsHttpConnectTunnelWithBasicAuthAndFailsClosedOn407() {
        val capturedConnect = AtomicReference("")
        val expectedAuth = "Basic " + Base64.getEncoder().encodeToString("alice:px-secret".toByteArray())
        ServerSocket(0, 8, InetAddress.getByName("127.0.0.1")).use { server ->
            val worker = thread(isDaemon = true) {
                repeat(2) {
                    server.accept().use { client ->
                        val lines = mutableListOf<String>()
                        val inp = client.getInputStream()
                        while (true) {
                            val line = readLineAscii(inp)
                            if (line.isEmpty()) break
                            lines += line
                        }
                        capturedConnect.set(lines.firstOrNull().orEmpty())
                        val authed = lines.any { it.equals("Proxy-Authorization: $expectedAuth", ignoreCase = true) }
                        val out = client.getOutputStream()
                        if (!authed) {
                            out.write("HTTP/1.1 407 Proxy Authentication Required\r\n\r\n".toByteArray())
                        } else {
                            out.write("HTTP/1.1 200 Connection Established\r\n\r\n* OK Tunnel Ready\r\n".toByteArray())
                        }
                        out.flush()
                    }
                }
            }
            val ep = InputBoundaryValidator.proxyAddress("http://127.0.0.1:${server.localPort}")
            assertThrows(ProxyUnreachableException::class.java) {
                ProxySocketDialer.dial("imap.gmail.com", 993, ResolvedNetworkRoute.DedicatedProxy(ep, "alice", "wrong"))
            }
            ProxySocketDialer.dial("imap.gmail.com", 993, ResolvedNetworkRoute.DedicatedProxy(ep, "alice", "px-secret")).use { sock ->
                assertEquals("* OK Tunnel Ready", readLineAscii(sock.getInputStream()))
            }
            assertEquals("CONNECT imap.gmail.com:993 HTTP/1.1", capturedConnect.get())
            worker.join(2_000)
        }
    }

    @Test
    fun dialsSocks5TunnelWithRfc1929AuthAndRemoteDomainAtyp03() {
        val capturedDomain = AtomicReference("")
        ServerSocket(0, 8, InetAddress.getByName("127.0.0.1")).use { server ->
            val worker = thread(isDaemon = true) {
                server.accept().use { client ->
                    val inp = client.getInputStream(); val out = client.getOutputStream()
                    val greet = inp.readNBytes(4)
                    assertEquals(0x05, greet[0].toInt())
                    out.write(byteArrayOf(0x05, 0x02)); out.flush()
                    val ver = inp.read()
                    assertEquals(0x01, ver)
                    val uLen = inp.read(); val u = String(inp.readNBytes(uLen))
                    val pLen = inp.read(); val p = String(inp.readNBytes(pLen))
                    val ok = u == "socksUser" && p == "socksPass"
                    out.write(byteArrayOf(0x01, if (ok) 0x00 else 0x01)); out.flush()
                    if (!ok) return@use
                    val cmdHead = inp.readNBytes(4)
                    assertEquals(0x03, cmdHead[3].toInt())
                    val dLen = inp.read()
                    capturedDomain.set(String(inp.readNBytes(dLen)))
                    inp.readNBytes(2)
                    out.write(byteArrayOf(0x05, 0x00, 0x00, 0x01, 127, 0, 0, 1, 0x01, 0xBB.toByte()))
                    out.write("220 smtp.proxied ESMTP\r\n".toByteArray())
                    out.flush()
                }
            }
            val ep = InputBoundaryValidator.proxyAddress("socks5://127.0.0.1:${server.localPort}")
            ProxySocketDialer.dial("smtp.gmail.com", 465, ResolvedNetworkRoute.DedicatedProxy(ep, "socksUser", "socksPass")).use { sock ->
                assertEquals("220 smtp.proxied ESMTP", readLineAscii(sock.getInputStream()))
            }
            assertEquals("smtp.gmail.com", capturedDomain.get())
            worker.join(2_000)
        }
    }

    @Test
    fun enforcesThreeStateProxyBlocksDirectWhenDeadAndGuardsRemoteImages() = runTest {
        val closedPort = ServerSocket(0, 1, InetAddress.getByName("127.0.0.1")).let { val p = it.localPort; it.close(); p }
        val deadProxy = AccountProxySettings(AccountProxyRouteMode.DEDICATED, "socks5://127.0.0.1:$closedPort", "u1", "secret-pass")

        var now = 10_000L
        val store = memoryStore(seed = false, now = { now })
        val vault = InMemoryEncryptedVault()
        val repo = DataRepositories(store, MemorySettings(), vault, ConnectionProbeService(fakeProbe()), { now })
        val ws = repo.workspaceAccounts.createWorkspace("代理隔离空间", false)

        val failedProbe = repo.workspaceAccounts.probeConnectionWithProxy("user@gmail.com", "abcd efgh ijkl mnop", MailProviderType.GMAIL, proxySettings = deadProxy)
        assertFalse(failedProbe.allPassed)
        assertTrue(failedProbe.failureActionHint.contains("代理"))
        assertThrows(ProxyUnreachableException::class.java) {
            kotlinx.coroutines.runBlocking {
                repo.workspaceAccounts.startOAuthSessionWithProxy(MailProviderType.GMAIL, "client-12345678", "user@gmail.com", deadProxy)
            }
        }

        val acc = ServerSocket(0, 4, InetAddress.getByName("127.0.0.1")).use { liveProxy ->
            val listener = thread(isDaemon = true) { repeat(2) { runCatching { liveProxy.accept().close() } } }
            val liveSettings = deadProxy.copy(proxyAddress = "socks5://127.0.0.1:${liveProxy.localPort}")
            repo.workspaceAccounts.connectAccountWithProxy(ws.id, "Gmail", "user@gmail.com", "abcd efgh ijkl mnop", MailProviderType.GMAIL, liveSettings)
                .also { listener.join(500) }
        }
        assertEquals("secret-pass", vault.get(ws.id, accountProxyPasswordKey(acc.id)))
        val readBack = repo.workspaceAccounts.getAccountProxySettings(acc.id)
        assertEquals("", readBack.proxyPassword)
        assertTrue(readBack.hasStoredPassword)

        repo.workspaceAccounts.updateAccountProxySettings(acc.id, deadProxy)
        store.write(ws.id) {
            putMessage(MailMessage("cached-1", "t-1", acc.id, ws.id, senderName = "Alice", senderEmail = "alice@org.io",
                senderAvatarText = "A", senderAvatarHex = "#2563EB", recipients = listOf(acc.email),
                subject = "离线可读邮件", snippet = "代理断开仍可解密查阅", bodyPlain = "代理断开仍可解密查阅",
                timestampEpochMs = now, timeLabel = "10:00", isUnread = true))
        }
        assertEquals("离线可读邮件", repo.mail.observeMessages(ws.id, acc.id).first().single().subject)

        val job = repo.composeOutbox.enqueueSend(ComposeDraft("d-px", ws.id, acc.id, to = listOf("dest@example.com"), subject = "Px", body = "Hi"))
        now += 15_000L
        repo.dispatcher.dispatchDue(ws.id)
        val afterJob = repo.composeOutbox.observeOutboxJobs(ws.id).first().single { it.id == job.id }
        assertEquals(OutboxJobState.FAILED_RETRYABLE, afterJob.state)
        assertTrue(afterJob.diagnosticMessage.contains("代理不可达"))

        repo.settingsSecurity.updateSettings { it.copy(workspaceProxyMode = ProxyMode.CUSTOM) }
        repo.settingsSecurity.putEncryptedSecret("proxy.address", "http://127.0.0.1:$closedPort")
        repo.workspaceAccounts.updateAccountProxySettings(acc.id, AccountProxySettings(AccountProxyRouteMode.FORCE_DIRECT))
        assertEquals(ResolvedNetworkRoute.ForceDirect, repo.routeResolver.resolveForAccount(ws.id, acc.id))

        MockWebServer().use { imgServer ->
            val pngBytes = byteArrayOf(0x89.toByte(), 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A)
            imgServer.enqueue(MockResponse().setHeader("Content-Type", "image/png").setBody(Buffer().write(pngBytes)))
            imgServer.enqueue(MockResponse().setHeader("Content-Type", "image/svg+xml").setBody("<svg onload=alert(1)>"))
            val route = ResolvedNetworkRoute.DedicatedProxy(InputBoundaryValidator.proxyAddress("http://127.0.0.1:${imgServer.port}"))
            val fetched = ProxyRouteResolver.fetchSanitizedImage("https://cdn.example.com/pixel.png?id=1", route, imgServer.url("/pixel.png"))
            assertEquals("image/png", fetched.mimeType)
            assertArrayEquals(pngBytes, fetched.bytes)
            assertThrows(java.io.IOException::class.java) {
                kotlinx.coroutines.runBlocking {
                    ProxyRouteResolver.fetchSanitizedImage("https://cdn.example.com/bad.svg", route, imgServer.url("/bad.svg"))
                }
            }
        }
    }

    private fun readLineAscii(inp: InputStream): String = buildString {
        while (true) {
            val b = inp.read()
            if (b < 0 || b == 10) break
            if (b != 13) append(b.toChar())
        }
    }
}

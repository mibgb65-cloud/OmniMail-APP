package app.omnimail.core.data

import app.omnimail.core.contract.model.HandshakeStage
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.network.ProxySocketDialer
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.*
import app.omnimail.core.data.security.*
import java.net.InetAddress
import javax.crypto.AEADBadTagException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

class SecurityAndProbeTest {
    @Test fun validatesEmailHostPortAndRejectsUnsafeGateway() {
        assertTrue(InputBoundaryValidator.email("a+b@example.com"))
        assertFalse(InputBoundaryValidator.email("a..b@example.com"))
        assertFalse(InputBoundaryValidator.email("a@-test.com"))
        assertFalse(InputBoundaryValidator.email("a@example.com\n"))
        assertFalse(InputBoundaryValidator.port(0))
        assertTrue(InputBoundaryValidator.port(65535))
        assertFalse(InputBoundaryValidator.port(65536))
        assertEquals(8080, InputBoundaryValidator.proxyAddress("http://proxy.example.com:8080").port)
        listOf("https://127.0.0.1", "https://10.1.2.3", "https://169.254.169.254",
            "https://localhost", "https://foo.local", "http://api.example.com",
            "https://user@api.example.com", "https://api.example.com?token=bad").forEach {
            assertThrows(IllegalArgumentException::class.java) { InputBoundaryValidator.httpsEndpoint(it) }
        }
        listOf("100.64.0.1", "192.0.2.1", "::1", "fd00::1", "2002:7f00:1::").forEach {
            assertFalse(InputBoundaryValidator.publicAddress(InetAddress.getByName(it)))
        }
    }

    @Test fun encryptsWithRandomIvAndRejectsTamperingOrSlotSwap() {
        val key = aesKey()
        val cipher = RowCipher { key }
        val one = cipher.seal("s/one", "fake-secret")
        val two = cipher.seal("s/one", "fake-secret")
        assertFalse(one.contentEquals(two))
        assertEquals("fake-secret", cipher.open("s/one", one))
        assertThrows(AEADBadTagException::class.java) { cipher.open("s/two", one) }
        one[one.lastIndex] = (one.last().toInt() xor 1).toByte()
        assertThrows(AEADBadTagException::class.java) { cipher.open("s/one", one) }
        val vault = InMemoryEncryptedVault()
        vault.put("one", "same", "fake-secret")
        vault.put("two", "same", "other-secret")
        vault.clearSpace("one")
        assertNull(vault.get("one", "same"))
        assertEquals("other-secret", vault.get("two", "same"))

        val dek = aesKey()
        val legacyCipher = RowCipher { key }
        val migratedCipher = RowCipher({ dek }, { sc, b -> legacyCipher.open(sc, b) })
        val legacyBlob = legacyCipher.seal("s/migrated", "legacy-row")
        assertEquals("legacy-row", migratedCipher.open("s/migrated", legacyBlob))
        assertThrows(AEADBadTagException::class.java) { migratedCipher.open("s/wrong", legacyBlob) }
    }

    @Test fun handlesHighConcurrencyStoreAndSearchWithoutContentionFailure() = runTest {
        val store = memoryStore(seed = true)
        val repo = DataRepositories(store, MemorySettings(), InMemoryEncryptedVault(), ConnectionProbeService(fakeProbe()))
        val space = OmniDemoSeed.DEFAULT_SPACE_ID
        val count = coroutineScope {
            (1..16).map { idx ->
                async(Dispatchers.Default) {
                    repo.mail.toggleStar("msg-101")
                    repo.mail.searchMessages(app.omnimail.core.contract.model.MailSearchQuery("Figma", space))
                    repo.dispatcher.dispatchDue(space)
                    idx
                }
            }.awaitAll().count { it > 0 }
        }
        assertEquals(16, count)
    }

    @Test fun recognizesProviderAndNormalizesGmailAppPassword() {
        assertTrue(ProviderCatalog.presets.size >= 10)
        assertEquals(MailProviderType.GMAIL, ProviderCatalog.detect("a@GOOGLEMAIL.COM"))
        assertEquals("imap.126.com", ProviderCatalog.preset(MailProviderType.NETEASE_163, "a@126.com").imapHost)
        assertEquals("abcdefghijklmnop", ProviderCatalog.normalizeSecret(MailProviderType.GMAIL, "abcd efgh ijkl mnop"))
    }

    @Test fun reportsEachHandshakeStageAndSkipsUnauthenticatedFollowUps() = runTest {
        val full = ConnectionProbeService(fakeProbe()).probe("a@gmail.com", "abcd efgh ijkl mnop", MailProviderType.GMAIL)
        assertTrue(full.allPassed)
        assertEquals(HandshakeStage.entries, full.steps.map { it.stage })
        val denied = ConnectionProbeService(fakeProbe(rejectAuth = true))
            .probe("a@gmail.com", "abcd efgh ijkl mnop", MailProviderType.GMAIL)
        assertEquals(listOf(true, true, false, false), denied.steps.map { it.passed })
        assertTrue(denied.failureActionHint.contains("拒绝"))
        val invalid = ConnectionProbeService(fakeProbe()).probe("a@gmail.com", "short", MailProviderType.GMAIL)
        assertTrue(invalid.failureActionHint.contains("参数"))
    }
}

internal fun fakeProbe(rejectAuth: Boolean = false) = object : ProbeTransport {
    override suspend fun dns(endpoints: MailEndpoints, route: ResolvedNetworkRoute) {
        if (route is ResolvedNetworkRoute.DedicatedProxy) ProxySocketDialer.preflight(route)
    }
    override suspend fun tls(endpoints: MailEndpoints, route: ResolvedNetworkRoute) = Unit
    override suspend fun inbound(
        endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType, route: ResolvedNetworkRoute
    ): Boolean {
        if (rejectAuth) throw ProbeAuthRejected()
        return true
    }
    override suspend fun outbound(
        endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType, route: ResolvedNetworkRoute
    ) = Unit
}

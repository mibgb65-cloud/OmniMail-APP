package app.omnimail.core.data

import app.omnimail.core.contract.model.SecurityBannerLevel
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.data.network.*
import app.omnimail.core.data.privacy.PrivacyGuard
import kotlinx.coroutines.test.runTest
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.Assert.*
import org.junit.Test
import java.util.concurrent.TimeUnit

class HttpAdaptersTest {
    @Test fun aiSendsBearerAndSanitizedTextWithoutTokenInBody() = runTest {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setBody("""{"choices":[{"message":{"content":"示例归纳"}}]}"""))
            val mail = OmniDemoSeed.messages.first().copy(subject = "登录验证码 987654", otpSignal = null,
                securityLevel = SecurityBannerLevel.VERIFIED, bodyPlain = "请登录 https://api.example.com/reset?key=hidden")
            val audit = PrivacyGuard.audit(mail, true)
            val result = OpenAiGatewayClient(HttpClientFactory.create()).complete(
                server.url("/"), "synthetic-key", "example-model", audit.sanitizedText)
            assertEquals("示例归纳", result)
            val request = server.takeRequest(1, TimeUnit.SECONDS)!!
            assertEquals("POST", request.method)
            assertEquals("/v1/chat/completions", request.path)
            assertEquals("Bearer synthetic-key", request.getHeader("Authorization"))
            val json = request.body.readUtf8()
            assertTrue(json.contains("[REDACTED_CODE]"))
            assertTrue(json.contains("[REDACTED_LINK]"))
            assertFalse(json.contains("987654"))
            assertFalse(json.contains("synthetic-key"))
            assertFalse(json.contains("hidden"))
        }
    }

    @Test fun jmapClassifiesAuthFailureAndNeverRetriesIt() = runTest {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setResponseCode(401).setBody("should not surface"))
            val error = runCatching {
                JmapSessionClient(HttpClientFactory.create()).discover(server.url("/jmap/session"), "synthetic-jmap")
            }.exceptionOrNull() as RemoteServiceException
            assertEquals(RemoteFailure.AUTH, error.failure)
            assertFalse(error.message.orEmpty().contains("should not surface"))
            val request = server.takeRequest(1, TimeUnit.SECONDS)!!
            assertEquals("/jmap/session", request.path)
            assertEquals("application/json", request.getHeader("Accept"))
            assertEquals("Bearer synthetic-jmap", request.getHeader("Authorization"))
            assertEquals(1, server.requestCount)
        }
    }

    @Test fun retriesReadTimeoutThenParsesJmapCapabilities() = runTest {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setHeadersDelay(500, TimeUnit.MILLISECONDS))
            server.enqueue(MockResponse().setBody("""{
                "apiUrl":"${server.url("/api")}",
                "capabilities":{"urn:ietf:params:jmap:mail":{},"urn:ietf:params:jmap:submission":{}},
                "primaryAccounts":{"urn:ietf:params:jmap:mail":"demo"},
                "accounts":{"demo":{"isReadOnly":false,"accountCapabilities":{"urn:ietf:params:jmap:submission":{}}}}
                }""".trimIndent()))
            val client = OkHttpClient.Builder().readTimeout(150, TimeUnit.MILLISECONDS)
                .retryOnConnectionFailure(false).build()
            val jmap = JmapSessionClient(client) { it.toHttpUrl() }.discover(server.url("/"), "synthetic-jmap")
            assertEquals("demo", jmap.mailAccountId)
            assertTrue(jmap.canSubmit)
            assertEquals(2, server.requestCount)
        }
    }

    @Test fun rejectsUnsafeJmapApiEndpointWithoutFollowingIt() = runTest {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setBody(session))
            val failure = runCatching {
                JmapSessionClient(HttpClientFactory.create()).discover(server.url("/"), "synthetic-jmap")
            }.exceptionOrNull() as RemoteServiceException
            assertEquals(RemoteFailure.INVALID_RESPONSE, failure.failure)
            assertEquals(1, server.requestCount)
        }
    }

    @Test fun keylessTranslationDoesNotSendAuthorization() = runTest {
        MockWebServer().use { server ->
            server.enqueue(MockResponse().setBody("""{"translatedText":"您好"}"""))
            val result = KeylessTranslationClient(HttpClientFactory.create())
                .translate(server.url("/translate"), "zh", "Hello")
            assertEquals("您好", result)
            val request = server.takeRequest(1, TimeUnit.SECONDS)!!
            assertNull(request.getHeader("Authorization"))
            assertTrue(request.body.readUtf8().contains("\"target\":\"zh\""))
        }
    }

    private companion object {
        const val session = """{"apiUrl":"https://127.0.0.1/api","capabilities":{},"accounts":{}}"""
    }
}

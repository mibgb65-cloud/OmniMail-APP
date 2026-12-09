package app.omnimail.core.data.network

import app.omnimail.core.contract.model.AccountProxySettings
import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.contract.model.OAuthAuthSession
import app.omnimail.core.data.protocol.MimeMessageComposer
import app.omnimail.core.data.protocol.OutboundAttachmentPayload
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.Delivery
import java.net.URI
import java.net.URLDecoder
import java.net.URLEncoder
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.longOrNull
import okhttp3.FormBody
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody

@Serializable
internal data class StoredOAuthBundle(
    val provider: MailProviderType,
    val clientId: String,
    val accessToken: String,
    val refreshToken: String = "",
    val expiryEpochMs: Long = 0L,
    val graphAccessToken: String = "",
    val graphExpiryEpochMs: Long = 0L
)

/**
 * OAuth2 PKCE S256 授权会话、令牌刷新与 Microsoft Graph / Gmail HTTPS 发信回退通道。
 */
internal class OAuthPkceAndHttpsClient(
    private val client: OkHttpClient,
    private val googleTokenUrl: HttpUrl = "https://oauth2.googleapis.com/token".toHttpUrl(),
    private val outlookTokenUrl: HttpUrl = "https://login.microsoftonline.com/common/oauth2/v2.0/token".toHttpUrl(),
    private val gmailSendUrl: HttpUrl = "https://gmail.googleapis.com/upload/gmail/v1/users/me/messages/send?uploadType=media".toHttpUrl(),
    private val outlookGraphSendUrl: HttpUrl = "https://graph.microsoft.com/v1.0/me/sendMail".toHttpUrl()
) {
    data class PendingPkceFlow(
        val state: String, val verifier: String, val redirectUri: String,
        val clientId: String, val provider: MailProviderType, val loginHint: String = "",
        val proxySettings: AccountProxySettings = AccountProxySettings()
    )
    data class ExchangedOAuthAccount(
        val emailHint: String,
        val bundle: StoredOAuthBundle,
        val proxySettings: AccountProxySettings = AccountProxySettings()
    )

    private val pendingFlow = java.util.concurrent.atomic.AtomicReference<PendingPkceFlow?>()
    private val rng = SecureRandom()

    fun peekPendingProxy(): AccountProxySettings = pendingFlow.get()?.proxySettings ?: AccountProxySettings()

    fun createSession(
        provider: MailProviderType,
        clientId: String,
        loginHint: String = "",
        proxySettings: AccountProxySettings = AccountProxySettings()
    ): OAuthAuthSession {
        val cid = clientId.trim()
        require(cid.length in 8..256 && cid.none(Char::isWhitespace)) { "请先填写有效的 OAuth Client ID" }
        require(provider == MailProviderType.GMAIL || provider == MailProviderType.OUTLOOK) { "仅 Gmail / Outlook 支持 OAuth2 PKCE" }

        val verifier = urlB64(ByteArray(32).also(rng::nextBytes))
        val challenge = urlB64(MessageDigest.getInstance("SHA-256").digest(verifier.toByteArray(Charsets.US_ASCII)))
        val state = urlB64(ByteArray(18).also(rng::nextBytes))
        val redirectUri = "app.omnimail.android:/oauth2redirect"
        val (authEndpoint, scopes) = if (provider == MailProviderType.GMAIL) {
            "https://accounts.google.com/o/oauth2/v2/auth" to "https://mail.google.com/ openid email profile"
        } else {
            "https://login.microsoftonline.com/common/oauth2/v2.0/authorize" to
                "offline_access https://outlook.office.com/IMAP.AccessAsUser.All https://outlook.office.com/SMTP.Send https://graph.microsoft.com/Mail.Send openid email profile"
        }
        val validHint = loginHint.trim().takeIf(InputBoundaryValidator::email).orEmpty()
        val query = buildString {
            append("client_id=").append(enc(cid)).append("&response_type=code&redirect_uri=").append(enc(redirectUri))
            append("&code_challenge=").append(enc(challenge)).append("&code_challenge_method=S256")
            append("&state=").append(enc(state)).append("&scope=").append(enc(scopes))
            if (provider == MailProviderType.GMAIL) append("&access_type=offline&prompt=consent")
            if (validHint.isNotBlank()) append("&login_hint=").append(enc(validHint))
        }
        pendingFlow.set(PendingPkceFlow(state, verifier, redirectUri, cid, provider, validHint, proxySettings))
        return OAuthAuthSession(state = state, authorizeUrl = "$authEndpoint?$query", redirectUri = redirectUri, provider = provider)
    }

    suspend fun exchangeCallback(
        callbackUri: String,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): ExchangedOAuthAccount {
        val flow = pendingFlow.getAndSet(null) ?: throw IllegalArgumentException("OAuth 会话已过期，请重新发起授权")
        val params = URI(callbackUri.trim()).rawQuery.orEmpty().split('&').filter { '=' in it }.associate {
            URLDecoder.decode(it.substringBefore('='), "UTF-8") to URLDecoder.decode(it.substringAfter('='), "UTF-8")
        }
        require(params["error"].isNullOrBlank()) { "浏览器授权未通过：${params["error"]}" }
        require(params["state"] == flow.state) { "OAuth state 校验不匹配，已拒绝回调" }
        val code = params["code"]?.takeIf { it.length in 6..4096 } ?: throw IllegalArgumentException("未获取到授权码 code")

        val tokenUrl = if (flow.provider == MailProviderType.GMAIL) googleTokenUrl else outlookTokenUrl
        val form = FormBody.Builder().add("grant_type", "authorization_code").add("client_id", flow.clientId)
            .add("code", code).add("redirect_uri", flow.redirectUri).add("code_verifier", flow.verifier).build()
        val raw = selectClient(route).exchange(Request.Builder().url(tokenUrl).post(form).build())
        val obj = parseResponse { Json.parseToJsonElement(raw).jsonObject }
        val access = obj["access_token"]?.jsonPrimitive?.content.orEmpty()
        val refresh = obj["refresh_token"]?.jsonPrimitive?.content.orEmpty()
        val expiresIn = obj["expires_in"]?.jsonPrimitive?.longOrNull ?: 3600L
        require(access.length >= 20) { "OAuth 服务商未返回有效访问令牌" }
        val emailHint = extractEmailFromIdToken(obj["id_token"]?.jsonPrimitive?.content.orEmpty())
            .ifBlank { flow.loginHint }
        return ExchangedOAuthAccount(
            emailHint,
            StoredOAuthBundle(flow.provider, flow.clientId, access, refresh, System.currentTimeMillis() + expiresIn * 1000L),
            flow.proxySettings
        )
    }

    suspend fun refreshAccessToken(
        bundle: StoredOAuthBundle,
        forOutlookGraph: Boolean = false,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): StoredOAuthBundle {
        if (bundle.refreshToken.isBlank() || bundle.clientId.isBlank()) return bundle
        val url = if (bundle.provider == MailProviderType.GMAIL) googleTokenUrl else outlookTokenUrl
        val builder = FormBody.Builder().add("grant_type", "refresh_token").add("client_id", bundle.clientId).add("refresh_token", bundle.refreshToken)
        if (bundle.provider == MailProviderType.OUTLOOK) {
            val scope = if (forOutlookGraph) "offline_access https://graph.microsoft.com/Mail.Send"
            else "offline_access https://outlook.office.com/IMAP.AccessAsUser.All https://outlook.office.com/SMTP.Send"
            builder.add("scope", scope)
        }
        val raw = selectClient(route).exchange(Request.Builder().url(url).post(builder.build()).build())
        val obj = parseResponse { Json.parseToJsonElement(raw).jsonObject }
        val token = obj["access_token"]?.jsonPrimitive?.content.orEmpty()
        if (token.isBlank()) return bundle
        val nextRefresh = obj["refresh_token"]?.jsonPrimitive?.content?.takeIf { it.isNotBlank() } ?: bundle.refreshToken
        val exp = System.currentTimeMillis() + (obj["expires_in"]?.jsonPrimitive?.longOrNull ?: 3600L) * 1000L
        return if (forOutlookGraph) bundle.copy(graphAccessToken = token, graphExpiryEpochMs = exp, refreshToken = nextRefresh)
        else bundle.copy(accessToken = token, expiryEpochMs = exp, refreshToken = nextRefresh)
    }

    suspend fun sendViaHttpsApi(
        provider: MailProviderType, bearerToken: String, fromEmail: String, draft: ComposeDraft,
        attachments: List<OutboundAttachmentPayload>,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): Delivery {
        val rawMime = MimeMessageComposer.composeRawRfc822(fromEmail, draft, attachments, includeBccHeader = true)
        val request = when (provider) {
            MailProviderType.GMAIL -> Request.Builder().url(gmailSendUrl).header("Authorization", "Bearer $bearerToken")
                .post(rawMime.toRequestBody("message/rfc822".toMediaType())).build()
            MailProviderType.OUTLOOK -> Request.Builder().url(outlookGraphSendUrl).header("Authorization", "Bearer $bearerToken")
                .post(Base64.getEncoder().encodeToString(rawMime).toRequestBody("text/plain".toMediaType())).build()
            else -> return Delivery.Failed("当前邮箱服务商不支持 HTTPS 发信回退")
        }
        return try {
            selectClient(route).exchange(request)
            Delivery.Sent
        } catch (err: RemoteServiceException) {
            when (err.failure) {
                RemoteFailure.AUTH -> Delivery.Failed("HTTPS 发信授权已过期或缺少发件权限")
                RemoteFailure.NETWORK, RemoteFailure.UNAVAILABLE -> Delivery.Failed("HTTPS 发信网关暂时不可达")
                RemoteFailure.TIMEOUT, RemoteFailure.INVALID_RESPONSE ->
                    Delivery.Failed("投递结果待确认，请先核对服务端已发送", uncertain = true)
            }
        }
    }

    private fun extractEmailFromIdToken(jwt: String): String {
        val parts = jwt.split('.')
        if (parts.size < 2) return ""
        return runCatching {
            val json = Json.parseToJsonElement(String(Base64.getUrlDecoder().decode(parts[1]), Charsets.UTF_8)).jsonObject
            listOf("email", "preferred_username", "upn").firstNotNullOfOrNull { k -> json[k]?.jsonPrimitive?.content?.takeIf(InputBoundaryValidator::email) }.orEmpty()
        }.getOrDefault("")
    }

    private fun selectClient(route: ResolvedNetworkRoute): OkHttpClient =
        if (route == ResolvedNetworkRoute.ForceDirect) client else ProxyRouteResolver.httpClientFor(route)

    private fun urlB64(bytes: ByteArray): String = Base64.getUrlEncoder().withoutPadding().encodeToString(bytes)
    private fun enc(value: String): String = URLEncoder.encode(value, "UTF-8")
}

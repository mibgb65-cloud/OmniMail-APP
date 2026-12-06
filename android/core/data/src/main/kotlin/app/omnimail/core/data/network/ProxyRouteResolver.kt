package app.omnimail.core.data.network

import app.omnimail.core.contract.model.AccountProxyRouteMode
import app.omnimail.core.contract.model.AccountProxySettings
import app.omnimail.core.contract.model.ProxyMode
import app.omnimail.core.contract.model.SanitizedRemoteImageBlob
import app.omnimail.core.data.db.RecordKind.META
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.repository.EndpointConfig
import app.omnimail.core.data.repository.SettingsDataRepository
import app.omnimail.core.data.repository.endpointKey
import app.omnimail.core.data.repository.userSlot
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Proxy
import java.net.Socket
import java.net.SocketAddress
import java.net.UnknownHostException
import java.util.Locale
import java.util.concurrent.TimeUnit
import javax.net.SocketFactory
import okhttp3.Credentials
import okhttp3.Dns
import okhttp3.HttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request

internal fun accountProxyPasswordKey(accountId: String) = "account-proxy-pass:$accountId"

internal class ProxyRouteResolver(
    private val store: RecordStore,
    private val vault: CredentialVault,
    private val settings: SettingsDataRepository
) {
    suspend fun resolveForAccount(spaceId: String, accountId: String): ResolvedNetworkRoute {
        val cfg = if (store.known(spaceId)) {
            store.read(spaceId) { get<EndpointConfig>(META, endpointKey(accountId)) }
        } else null
        if (cfg == null) return resolveWorkspaceDefault(spaceId)
        return when (cfg.proxyRouteMode) {
            AccountProxyRouteMode.FORCE_DIRECT -> ResolvedNetworkRoute.ForceDirect
            AccountProxyRouteMode.FOLLOW_WORKSPACE -> resolveWorkspaceDefault(spaceId)
            AccountProxyRouteMode.DEDICATED -> buildDedicated(
                cfg.proxyAddress, cfg.proxyUsername, vaultReadOrFailClosed(spaceId, accountProxyPasswordKey(accountId))
            )
        }
    }

    suspend fun resolveTransient(spaceId: String, proxy: AccountProxySettings): ResolvedNetworkRoute = when (proxy.mode) {
        AccountProxyRouteMode.FORCE_DIRECT -> ResolvedNetworkRoute.ForceDirect
        AccountProxyRouteMode.FOLLOW_WORKSPACE -> resolveWorkspaceDefault(spaceId)
        AccountProxyRouteMode.DEDICATED -> buildDedicated(proxy.proxyAddress, proxy.proxyUsername, proxy.proxyPassword)
    }

    private suspend fun resolveWorkspaceDefault(spaceId: String): ResolvedNetworkRoute {
        return when (settings.snapshot().workspaceProxyMode) {
            ProxyMode.DIRECT -> ResolvedNetworkRoute.ForceDirect
            ProxyMode.SYSTEM -> ResolvedNetworkRoute.SystemDefault
            ProxyMode.CUSTOM -> {
                val addr = if (store.known(spaceId)) vaultReadOrFailClosed(spaceId, userSlot("proxy.address")) else ""
                val user = if (store.known(spaceId)) vaultReadOrFailClosed(spaceId, userSlot("proxy.user")) else ""
                val pass = if (store.known(spaceId)) vaultReadOrFailClosed(spaceId, userSlot("proxy.pass")) else ""
                buildDedicated(addr, user, pass)
            }
        }
    }

    private fun vaultReadOrFailClosed(spaceId: String, key: String): String =
        runCatching { vault.get(spaceId, key).orEmpty() }.getOrElse {
            throw ProxyUnreachableException("当前环境无法解密代理凭据，已严格阻断直连", it)
        }

    private fun buildDedicated(rawAddress: String, rawUser: String, rawPass: String): ResolvedNetworkRoute.DedicatedProxy {
        val ep = runCatching { InputBoundaryValidator.proxyAddress(rawAddress.trim()) }.getOrElse {
            throw ProxyUnreachableException("专用代理地址无效或未配置，已严格阻断直连", it)
        }
        val user = rawUser.trim()
        if (user.isNotEmpty()) {
            require(user.length in 1..128 && user.none { it.isISOControl() || it == ':' }) { "代理用户名格式无效" }
        }
        return ResolvedNetworkRoute.DedicatedProxy(ep, user, rawPass)
    }

    companion object {
        fun httpClientFor(route: ResolvedNetworkRoute): OkHttpClient {
            val base = OkHttpClient.Builder()
                .connectTimeout(8, TimeUnit.SECONDS).readTimeout(12, TimeUnit.SECONDS)
                .callTimeout(18, TimeUnit.SECONDS).followRedirects(false).followSslRedirects(false)
                .retryOnConnectionFailure(false)
            return when (route) {
                ResolvedNetworkRoute.ForceDirect -> HttpClientFactory.publicGateway()
                ResolvedNetworkRoute.SystemDefault -> base.dns(PublicOnlyDns).build()
                is ResolvedNetworkRoute.DedicatedProxy -> {
                    if (!route.endpoint.socks && !route.endpoint.tlsProxy) {
                        base.proxy(Proxy(Proxy.Type.HTTP, InetSocketAddress.createUnresolved(route.endpoint.host, route.endpoint.port)))
                        if (route.username.isNotEmpty()) {
                            base.proxyAuthenticator { r, resp ->
                                if (r?.proxy?.type() != Proxy.Type.HTTP || resp.code != 407 || resp.request.header("Proxy-Authorization") != null) null
                                else resp.request.newBuilder().header("Proxy-Authorization", Credentials.basic(route.username, route.password)).build()
                            }
                        }
                        base.build()
                    } else {
                        base.proxy(Proxy.NO_PROXY).dns(UnresolvedTunnelDns)
                            .socketFactory(TunnelSocketFactory(route)).build()
                    }
                }
            }
        }

        suspend fun fetchSanitizedImage(
            rawUrl: String,
            route: ResolvedNetworkRoute,
            validatedUrlOverride: HttpUrl? = null
        ): SanitizedRemoteImageBlob {
            val targetUrl = validatedUrlOverride ?: InputBoundaryValidator.publicHttpsResourceUrl(rawUrl)
            val client = httpClientFor(route)
            val req = Request.Builder().url(targetUrl)
                .header("Accept", "image/webp,image/png,image/jpeg,image/gif,*/*;q=0.5")
                .header("User-Agent", "OmniMail-PrivacyImageGuard/1.0")
                .get().build()
            return kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
                client.newCall(req).execute().use { resp ->
                    if (resp.code !in 200..299) throw IOException("外链图片加载未通过 (${resp.code})")
                    val mime = resp.header("Content-Type").orEmpty().substringBefore(';').trim().lowercase(Locale.ROOT)
                    if (!mime.startsWith("image/") || mime.contains("svg")) throw IOException("拒绝非安全位图格式 ($mime)")
                    val source = resp.body?.source() ?: throw IOException("空图片响应")
                    if (source.request(4_194_305L)) throw IOException("外链图片超出 4MB 安全上限")
                    val bytes = source.readByteArray()
                    if (bytes.isEmpty()) throw IOException("空图片数据")
                    SanitizedRemoteImageBlob(mime, bytes)
                }
            }
        }
    }
}

private object PublicOnlyDns : Dns {
    override fun lookup(hostname: String): List<InetAddress> {
        if (!InputBoundaryValidator.publicHost(hostname)) throw UnknownHostException()
        return Dns.SYSTEM.lookup(hostname).applyingPublicPolicy()
    }
}

private object UnresolvedTunnelDns : Dns {
    override fun lookup(hostname: String): List<InetAddress> {
        if (!InputBoundaryValidator.host(hostname)) throw UnknownHostException()
        return listOf(InetAddress.getByAddress(hostname, byteArrayOf(198.toByte(), 18, 0, 1)))
    }
}

private class TunnelSocketFactory(private val route: ResolvedNetworkRoute.DedicatedProxy) : SocketFactory() {
    override fun createSocket(): Socket = DelegatingTunnelSocket(route)
    override fun createSocket(host: String, port: Int): Socket = ProxySocketDialer.dial(host, port, route)
    override fun createSocket(host: String, port: Int, localHost: InetAddress, localPort: Int): Socket = createSocket(host, port)
    override fun createSocket(host: InetAddress, port: Int): Socket = ProxySocketDialer.dial(host.hostName, port, route)
    override fun createSocket(address: InetAddress, port: Int, localAddress: InetAddress, localPort: Int): Socket = createSocket(address, port)
}

private class DelegatingTunnelSocket(private val route: ResolvedNetworkRoute.DedicatedProxy) : Socket() {
    @Volatile private var delegate: Socket? = null
    override fun connect(endpoint: SocketAddress?, timeout: Int) {
        val isa = endpoint as? InetSocketAddress ?: throw IOException("无效代理目标")
        delegate = ProxySocketDialer.dial(isa.hostName, isa.port, route, timeoutMs = timeout.coerceAtLeast(5_000))
    }
    override fun getInputStream(): InputStream = delegate?.getInputStream() ?: throw IOException("隧道未连接")
    override fun getOutputStream(): OutputStream = delegate?.getOutputStream() ?: throw IOException("隧道未连接")
    override fun isConnected(): Boolean = delegate?.isConnected == true
    override fun isClosed(): Boolean = delegate?.isClosed ?: false
    override fun setSoTimeout(timeout: Int) { delegate?.soTimeout = timeout }
    override fun getSoTimeout(): Int = delegate?.soTimeout ?: 0
    override fun close() { delegate?.close(); super.close() }
}

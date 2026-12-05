package app.omnimail.core.data.network

import app.omnimail.core.data.protocol.wrapTls
import app.omnimail.core.data.security.InetSocketEndpoint
import app.omnimail.core.data.security.InputBoundaryValidator
import java.io.EOFException
import java.io.IOException
import java.io.InputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Proxy
import java.net.Socket
import java.util.Base64

internal sealed interface ResolvedNetworkRoute {
    data object SystemDefault : ResolvedNetworkRoute
    data object ForceDirect : ResolvedNetworkRoute
    data class DedicatedProxy(
        val endpoint: InetSocketEndpoint,
        val username: String = "",
        val password: String = ""
    ) : ResolvedNetworkRoute
}

internal class ProxyUnreachableException(
    message: String = "专用代理不可达，已严格阻断直连以防本机 IP 泄漏",
    cause: Throwable? = null
) : IOException(message, cause)

/**
 * 账户级/空间级网络代理拨号器：原生实现 HTTP(S) CONNECT 与 SOCKS5（含账号密码认证与远端 DNS 解析），
 * 专用代理失败时严格阻断（Fail-Closed），绝不回退本机直连。
 */
internal object ProxySocketDialer {

    fun preflight(route: ResolvedNetworkRoute, timeoutMs: Int = 6_000) {
        if (route !is ResolvedNetworkRoute.DedicatedProxy) return
        try {
            openRawToProxy(route.endpoint, timeoutMs).use { }
        } catch (err: Exception) {
            throw ProxyUnreachableException("专用代理预检不可达（${route.endpoint.host}:${route.endpoint.port}），已拦截外部请求", err)
        }
    }

    fun dial(
        targetHost: String,
        targetPort: Int,
        route: ResolvedNetworkRoute,
        allowNonPublicDirectForTest: Boolean = false,
        timeoutMs: Int = 10_000
    ): Socket = when (route) {
        is ResolvedNetworkRoute.DedicatedProxy -> dialDedicatedProxy(targetHost, targetPort, route, timeoutMs)
        ResolvedNetworkRoute.ForceDirect -> dialDirect(targetHost, targetPort, useSystemProxy = false, allowNonPublicDirectForTest, timeoutMs)
        ResolvedNetworkRoute.SystemDefault -> dialDirect(targetHost, targetPort, useSystemProxy = true, allowNonPublicDirectForTest, timeoutMs)
    }

    private fun dialDirect(
        host: String,
        port: Int,
        useSystemProxy: Boolean,
        allowNonPublic: Boolean,
        timeoutMs: Int
    ): Socket {
        val addrs = InetAddress.getAllByName(host).toList().let {
            if (allowNonPublic) it else it.applyingPublicPolicy()
        }
        val socket = if (useSystemProxy) Socket() else Socket(Proxy.NO_PROXY)
        return try {
            socket.soTimeout = timeoutMs
            socket.connect(InetSocketAddress(addrs.first(), port), timeoutMs)
            socket
        } catch (err: Exception) {
            runCatching { socket.close() }
            throw err
        }
    }

    private fun openRawToProxy(endpoint: InetSocketEndpoint, timeoutMs: Int): Socket {
        val raw = Socket(Proxy.NO_PROXY)
        return try {
            raw.soTimeout = timeoutMs
            raw.connect(InetSocketAddress(InetAddress.getByName(endpoint.host), endpoint.port), timeoutMs)
            if (endpoint.tlsProxy) wrapTls(raw, endpoint.host, endpoint.port).apply { soTimeout = timeoutMs } else raw
        } catch (err: Exception) {
            runCatching { raw.close() }
            throw err
        }
    }

    private fun dialDedicatedProxy(
        targetHost: String,
        targetPort: Int,
        proxy: ResolvedNetworkRoute.DedicatedProxy,
        timeoutMs: Int
    ): Socket {
        require(InputBoundaryValidator.host(targetHost) && InputBoundaryValidator.port(targetPort)) { "目标主机或端口无效" }
        val socket = try {
            openRawToProxy(proxy.endpoint, timeoutMs)
        } catch (err: Exception) {
            throw ProxyUnreachableException("无法连接专用代理服务器，已阻断直连", err)
        }
        return try {
            if (proxy.endpoint.socks) handshakeSocks5(socket, targetHost, targetPort, proxy.username, proxy.password)
            else handshakeHttpConnect(socket, targetHost, targetPort, proxy.username, proxy.password)
            socket
        } catch (err: Exception) {
            runCatching { socket.close() }
            if (err is ProxyUnreachableException) throw err
            throw ProxyUnreachableException("专用代理隧道握手失败，已阻断直连", err)
        }
    }

    private fun handshakeHttpConnect(socket: Socket, host: String, port: Int, user: String, pass: String) {
        val out = socket.getOutputStream()
        val req = buildString {
            append("CONNECT $host:$port HTTP/1.1\r\nHost: $host:$port\r\nProxy-Connection: Keep-Alive\r\n")
            if (user.isNotEmpty()) {
                val token = Base64.getEncoder().encodeToString("$user:$pass".toByteArray(Charsets.UTF_8))
                append("Proxy-Authorization: Basic $token\r\n")
            }
            append("\r\n")
        }
        out.write(req.toByteArray(Charsets.UTF_8))
        out.flush()
        val input = socket.getInputStream()
        val statusLine = readAsciiLine(input)
        var headersGuard = 0
        while (readAsciiLine(input).isNotEmpty() && headersGuard++ < 64) { }
        val code = statusLine.substringAfter(' ', "").take(3).toIntOrNull() ?: 0
        if (code == 407) throw ProxyUnreachableException("专用 HTTP 代理拒绝认证凭据（407）")
        if (code !in 200..299) throw ProxyUnreachableException("专用 HTTP 代理隧道建立失败（HTTP $code）")
    }

    private fun handshakeSocks5(socket: Socket, host: String, port: Int, user: String, pass: String) {
        val out = socket.getOutputStream()
        val input = socket.getInputStream()
        val hasAuth = user.isNotEmpty()
        out.write(if (hasAuth) byteArrayOf(0x05, 0x02, 0x00, 0x02) else byteArrayOf(0x05, 0x01, 0x00))
        out.flush()
        val choice = readExact(input, 2)
        if (choice[0].toInt() != 0x05) throw ProxyUnreachableException("SOCKS5 代理协议版本无效")
        when (choice[1].toInt() and 0xFF) {
            0x00 -> Unit
            0x02 -> {
                if (!hasAuth) throw ProxyUnreachableException("SOCKS5 代理要求身份认证")
                val uBytes = user.toByteArray(Charsets.UTF_8); val pBytes = pass.toByteArray(Charsets.UTF_8)
                require(uBytes.size in 1..255 && pBytes.size in 0..255) { "SOCKS5 凭据长度超限" }
                out.write(byteArrayOf(0x01, uBytes.size.toByte()) + uBytes + byteArrayOf(pBytes.size.toByte()) + pBytes)
                out.flush()
                val authResp = readExact(input, 2)
                if (authResp[1].toInt() != 0x00) throw ProxyUnreachableException("SOCKS5 代理账号或密码错误")
            }
            else -> throw ProxyUnreachableException("SOCKS5 代理无可用认证方式")
        }
        val hBytes = host.toByteArray(Charsets.US_ASCII)
        require(hBytes.size in 1..255) { "目标域名超长" }
        val cmd = byteArrayOf(0x05, 0x01, 0x00, 0x03, hBytes.size.toByte()) + hBytes +
            byteArrayOf(((port ushr 8) and 0xFF).toByte(), (port and 0xFF).toByte())
        out.write(cmd); out.flush()
        val head = readExact(input, 4)
        if (head[0].toInt() != 0x05 || head[1].toInt() != 0x00) {
            throw ProxyUnreachableException("SOCKS5 代理无法连接目标主机（code=${head[1].toInt() and 0xFF}）")
        }
        when (head[3].toInt() and 0xFF) {
            0x01 -> readExact(input, 6)
            0x03 -> readExact(input, (readExact(input, 1)[0].toInt() and 0xFF) + 2)
            0x04 -> readExact(input, 18)
            else -> throw ProxyUnreachableException("SOCKS5 地址类型不支持")
        }
    }

    private fun readAsciiLine(input: InputStream): String = buildString {
        repeat(4096) {
            val b = input.read()
            if (b < 0) throw EOFException()
            if (b == 10) return@buildString
            if (b != 13) append(b.toChar())
        }
        throw IOException("代理响应头过长")
    }

    private fun readExact(input: InputStream, count: Int): ByteArray {
        val buf = ByteArray(count)
        var off = 0
        while (off < count) {
            val r = input.read(buf, off, count - off)
            if (r < 0) throw EOFException()
            off += r
        }
        return buf
    }
}

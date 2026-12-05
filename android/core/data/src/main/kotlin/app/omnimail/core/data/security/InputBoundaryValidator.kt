package app.omnimail.core.data.security

import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import java.net.Inet4Address
import java.net.InetAddress
import java.net.URI
import java.util.Locale

object InputBoundaryValidator {
    private val localPart = Regex("[A-Za-z0-9.!#$%&'*+/=?^_`{|}~\\-]{1,64}")
    private val label = Regex("[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?")

    fun email(value: String): Boolean {
        if (value.length !in 3..254 || value.count { it == '@' } != 1) return false
        val local = value.substringBefore('@')
        val domain = value.substringAfter('@')
        return localPart.matches(local) && !local.startsWith('.') && !local.endsWith('.') &&
            ".." !in local && '.' in domain && host(domain)
    }

    fun host(value: String): Boolean = value.length in 1..253 &&
        value.removeSuffix(".").split('.').all(label::matches)

    fun port(value: Int): Boolean = value in 1..65535

    fun requireSecret(value: String) {
        require(value.isNotBlank() && value.length <= 8192 && value.none { it.isISOControl() }) {
            "凭据为空或格式无效"
        }
    }

    fun httpsEndpoint(value: String): HttpUrl {
        require(value.length in 1..2048 && value.none { it.isWhitespace() || it.isISOControl() }) {
            "API 地址格式无效"
        }
        val uri = runCatching { URI(value) }.getOrNull()
        val url = value.toHttpUrlOrNull()
        require(uri?.host != null && uri.rawUserInfo == null && url != null && url.isHttps &&
            url.fragment == null && url.query == null && host(url.host) && publicHost(url.host)) {
            "API 仅允许不含凭据的公网 HTTPS 地址"
        }
        return url
    }

    fun publicHttpsResourceUrl(value: String): HttpUrl {
        require(value.length in 1..2048 && value.none { it.isWhitespace() || it.isISOControl() }) {
            "外链图片地址格式无效"
        }
        val uri = runCatching { URI(value) }.getOrNull()
        val url = value.toHttpUrlOrNull()
        require(uri?.host != null && uri.rawUserInfo == null && url != null && url.isHttps &&
            url.fragment == null && host(url.host) && publicHost(url.host)) {
            "仅允许公网 HTTPS 图片资源"
        }
        return url
    }

    fun proxyAddress(value: String): InetSocketEndpoint {
        require(value.length in 1..300 && value.none { it.isWhitespace() || it.isISOControl() }) {
            "代理地址格式无效"
        }
        val uri = runCatching { URI(value) }.getOrNull()
        require(uri != null && uri.scheme in setOf("http", "https", "socks", "socks5") && uri.rawUserInfo == null &&
            uri.host?.let(::host) == true && port(uri.port) &&
            uri.rawPath.isNullOrEmpty() && uri.rawQuery == null && uri.rawFragment == null) {
            "代理地址须为 http://主机:端口 或 socks5://主机:端口"
        }
        return InetSocketEndpoint(uri.host, uri.port, uri.scheme.startsWith("socks"), uri.scheme == "https")
    }

    internal fun publicHost(host: String): Boolean {
        val name = host.trimEnd('.').lowercase(Locale.ROOT)
        if ('.' !in name || name.endsWith(".localhost") || name.endsWith(".local") ||
            name.endsWith(".internal") || name.endsWith(".onion") || name.endsWith(".home.arpa")) return false
        if (name.all { it.isDigit() || it == '.' }) {
            return runCatching { publicAddress(InetAddress.getByName(name)) }.getOrDefault(false)
        }
        return true
    }

    internal fun publicAddress(address: InetAddress): Boolean {
        if (address.isAnyLocalAddress || address.isLoopbackAddress || address.isLinkLocalAddress ||
            address.isSiteLocalAddress || address.isMulticastAddress) return false
        val bytes = address.address.map { it.toInt() and 255 }
        if (address !is Inet4Address) {
            // 外部网关仅允许原生全局单播，拒绝 ULA、映射和其他特殊用途前缀。
            return bytes[0] in 0x20..0x3f &&
                !(bytes[0] == 0x20 && bytes[1] == 0x01 && (bytes[2] < 2 ||
                    (bytes[2] == 0x0d && bytes[3] == 0xb8))) &&
                !(bytes[0] == 0x20 && bytes[1] == 0x02)
        }
        val (a, b, c) = bytes
        return a in 1..223 && !(a == 100 && b in 64..127) && !(a == 198 && b in 18..19) &&
            !(a == 192 && b == 0 && c in setOf(0, 2)) && !(a == 192 && b == 88 && c == 99) &&
            !(a == 198 && b == 51 && c == 100) && !(a == 203 && b == 0 && c == 113)
    }
}

data class InetSocketEndpoint(val host: String, val port: Int, val socks: Boolean, val tlsProxy: Boolean = false)

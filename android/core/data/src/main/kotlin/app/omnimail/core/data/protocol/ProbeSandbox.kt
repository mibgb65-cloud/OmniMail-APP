package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.data.security.InputBoundaryValidator
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import java.net.URI
import java.util.Locale

private val demoRoots = setOf("example.com", "example.org", "example.net", "omnimail.dev", "omnimail.org")
private val demoTopLevel = setOf("test", "example", "invalid", "local")

internal fun demoAddress(email: String): Boolean =
    InputBoundaryValidator.email(email) && demoHost(email.substringAfter('@'))

internal fun demoHostOverride(value: String?): Boolean {
    if (value.isNullOrEmpty() || value.length > 2048) return false
    val host = if ("://" in value) runCatching { URI(value).host }.getOrNull() else value.substringBefore(':')
    return host != null && demoHost(host)
}

private fun demoHost(value: String): Boolean {
    if (!InputBoundaryValidator.host(value)) return false
    val host = value.trimEnd('.').lowercase(Locale.ROOT)
    return host.substringAfterLast('.') in demoTopLevel || demoRoots.any { host == it || host.endsWith(".$it") }
}

internal fun sandboxSecret(provider: MailProviderType, raw: String): String? {
    if (raw.length > 8192 || raw.any(Char::isISOControl)) return null
    val text = if (provider == MailProviderType.GMAIL) raw.replace(" ", "") else raw.trim()
    return text.takeIf { it.length >= 6 && it.count { char -> !char.isWhitespace() } >= 6 &&
        !it.contains("invalid", ignoreCase = true) && !it.contains("fail", ignoreCase = true) }
}

internal fun sandboxHttps(raw: String): HttpUrl {
    require(raw.length in 1..2048 && raw.none { it.isWhitespace() || it.isISOControl() }) { "API 地址格式无效" }
    val uri = runCatching { URI(raw) }.getOrNull()
    val url = raw.toHttpUrlOrNull()
    require(uri?.host != null && uri.rawUserInfo == null && (uri.port == -1 || InputBoundaryValidator.port(uri.port)) &&
        url != null && url.isHttps && url.fragment == null && url.query == null &&
        InputBoundaryValidator.host(url.host)) { "API 地址格式无效" }
    return url
}

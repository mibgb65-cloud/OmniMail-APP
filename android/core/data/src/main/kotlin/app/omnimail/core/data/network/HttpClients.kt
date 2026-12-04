package app.omnimail.core.data.network

import app.omnimail.core.contract.model.ProxyMode
import app.omnimail.core.data.security.InputBoundaryValidator
import okhttp3.Dns
import okhttp3.Credentials
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.IOException
import java.io.InterruptedIOException
import java.net.InetSocketAddress
import java.net.Proxy
import java.net.UnknownHostException
import java.util.concurrent.TimeUnit
import kotlinx.coroutines.suspendCancellableCoroutine
import okhttp3.Call
import okhttp3.Callback
import okhttp3.Response
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException

object HttpClientFactory {
    fun create(
        mode: ProxyMode = ProxyMode.SYSTEM, customAddress: String? = null,
        proxyUser: String? = null, proxyPassword: String? = null
    ): OkHttpClient =
        builder().apply {
            require(mode == ProxyMode.CUSTOM || proxyUser == null && proxyPassword == null) {
                "只允许为自定义代理配置凭据"
            }
            when (mode) {
                ProxyMode.SYSTEM -> Unit
                ProxyMode.DIRECT -> proxy(Proxy.NO_PROXY)
                ProxyMode.CUSTOM -> {
                    val endpoint = InputBoundaryValidator.proxyAddress(customAddress.orEmpty())
                    proxy(Proxy(if (endpoint.socks) Proxy.Type.SOCKS else Proxy.Type.HTTP,
                        InetSocketAddress.createUnresolved(endpoint.host, endpoint.port)))
                    if (proxyUser != null || proxyPassword != null) {
                        require(!endpoint.socks && proxyUser != null && proxyPassword != null &&
                            proxyUser.length in 1..128 && proxyUser.none { it.isISOControl() || it == ':' }) {
                            "代理认证仅支持已配置用户名和密码的 HTTP 代理"
                        }
                        InputBoundaryValidator.requireSecret(proxyPassword)
                        proxyAuthenticator { route, response ->
                            if (route?.proxy?.type() != Proxy.Type.HTTP || response.code != 407 ||
                                response.request.header("Proxy-Authorization") != null) null
                            else response.request.newBuilder()
                                .header("Proxy-Authorization", Credentials.basic(proxyUser, proxyPassword)).build()
                        }
                    }
                }
            }
        }.build()

    // 外部网关强制直连且在实际连接的 DNS 层校验，避免重绑定和代理代解析。
    internal fun publicGateway(): OkHttpClient = builder().proxy(Proxy.NO_PROXY).dns(object : Dns {
        override fun lookup(hostname: String): List<java.net.InetAddress> {
            if (!InputBoundaryValidator.publicHost(hostname)) throw UnknownHostException()
            return Dns.SYSTEM.lookup(hostname).applyingPublicPolicy()
        }
    }).build()

    private fun builder() = OkHttpClient.Builder()
        .connectTimeout(5, TimeUnit.SECONDS).readTimeout(8, TimeUnit.SECONDS)
        .callTimeout(12, TimeUnit.SECONDS).followRedirects(false).followSslRedirects(false)
        .retryOnConnectionFailure(false)
}

internal fun List<java.net.InetAddress>.applyingPublicPolicy() = also {
    if (it.isEmpty() || !it.all(InputBoundaryValidator::publicAddress)) throw UnknownHostException()
}

enum class RemoteFailure { AUTH, UNAVAILABLE, INVALID_RESPONSE, TIMEOUT, NETWORK }

class RemoteServiceException(val failure: RemoteFailure) : IOException(when (failure) {
    RemoteFailure.AUTH -> "外部服务拒绝凭据"
    RemoteFailure.UNAVAILABLE -> "外部服务暂时不可用"
    RemoteFailure.INVALID_RESPONSE -> "外部服务返回格式无效"
    RemoteFailure.TIMEOUT -> "外部服务连接超时"
    RemoteFailure.NETWORK -> "无法连接外部服务"
})

internal suspend fun OkHttpClient.exchange(request: Request, attempts: Int = 1): String {
    repeat(attempts) { round ->
        try {
            return exchangeOnce(request)
        } catch (failure: RemoteServiceException) {
            if (round == attempts - 1 || failure.failure !in setOf(
                RemoteFailure.TIMEOUT, RemoteFailure.NETWORK, RemoteFailure.UNAVAILABLE
            )) throw failure
        }
    }
    error("请求重试次数无效")
}

private suspend fun OkHttpClient.exchangeOnce(request: Request): String =
    suspendCancellableCoroutine { continuation ->
        val call = newCall(request)
        continuation.invokeOnCancellation { call.cancel() }
        call.enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) {
                continuation.resumeWithException(e.sanitized())
            }

            override fun onResponse(call: Call, response: Response) {
                try {
                    val body = response.use {
                        when (it.code) {
                            401, 403 -> throw RemoteServiceException(RemoteFailure.AUTH)
                            429, in 500..599 -> throw RemoteServiceException(RemoteFailure.UNAVAILABLE)
                            !in 200..299 -> throw RemoteServiceException(RemoteFailure.INVALID_RESPONSE)
                        }
                        val source = it.body?.source() ?: throw RemoteServiceException(RemoteFailure.INVALID_RESPONSE)
                        if (source.request(1_048_577)) throw RemoteServiceException(RemoteFailure.INVALID_RESPONSE)
                        source.readUtf8()
                    }
                    continuation.resume(body)
                } catch (failure: IOException) {
                    continuation.resumeWithException(failure.sanitized())
                }
            }
        })
    }

private fun IOException.sanitized(): RemoteServiceException = when (this) {
    is RemoteServiceException -> this
    is InterruptedIOException -> RemoteServiceException(RemoteFailure.TIMEOUT)
    else -> RemoteServiceException(RemoteFailure.NETWORK)
}

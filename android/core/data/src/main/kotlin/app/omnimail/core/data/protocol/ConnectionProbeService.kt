package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.network.*
import app.omnimail.core.data.security.InputBoundaryValidator
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.net.SocketTimeoutException
import java.net.UnknownHostException
import javax.net.ssl.SSLException

internal data class MailEndpoints(val imap: String, val imapPort: Int, val smtp: String, val smtpPort: Int,
    val jmapUrl: String? = null)

internal data class ProbeAssessment(val report: ConnectionProbeReport, val sandbox: Boolean)

internal interface ProbeTransport {
    suspend fun dns(endpoints: MailEndpoints, route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect)
    suspend fun tls(endpoints: MailEndpoints, route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect)
    suspend fun inbound(endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType, route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect): Boolean
    suspend fun outbound(endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType, route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect)
}

class ConnectionProbeService internal constructor(private val transport: ProbeTransport) {
    constructor() : this(SocketProbeTransport())

    suspend fun probe(
        email: String, credential: String, provider: MailProviderType,
        imapHostOverride: String? = null, smtpHostOverride: String? = null,
        offlineModeSimulated: Boolean = false
    ): ConnectionProbeReport = assess(email, credential, provider, imapHostOverride,
        smtpHostOverride, offlineModeSimulated, ResolvedNetworkRoute.ForceDirect).report

    internal suspend fun assess(
        email: String, credential: String, provider: MailProviderType, imap: String?, smtp: String?,
        offline: Boolean, route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): ProbeAssessment = withContext(Dispatchers.IO) {
        val sandbox = offline || demoAddress(email) || demoHostOverride(imap) || demoHostOverride(smtp)
        val resolved = runCatching {
            endpoints(email, provider, imap, smtp, sandbox)
        }.getOrElse {
            return@withContext ProbeAssessment(report(email, provider, emptyList(),
                "缺少有效参数；请核对邮箱、主机、端口及凭据格式"), sandbox)
        }
        val secret = if (sandbox) sandboxSecret(provider, credential) else runCatching {
            ProviderCatalog.normalizeSecret(provider, credential)
        }.getOrElse {
            return@withContext ProbeAssessment(report(email, provider, emptyList(),
                "缺少有效参数；请核对邮箱、主机、端口及凭据格式"), sandbox)
        }
        val steps = mutableListOf<HandshakeStepResult>()
        var jmapSubmit = false
        for (stage in HandshakeStage.entries) {
            val start = System.nanoTime()
            try {
                if (sandbox) {
                    // 沙盒从不访问 DNS、Socket 或 HTTP；只核验表单与测试凭据。
                    if (stage == HandshakeStage.INBOUND_AUTH && secret == null) throw ProbeAuthRejected()
                } else when (stage) {
                    HandshakeStage.DNS -> transport.dns(resolved, route)
                    HandshakeStage.TLS -> transport.tls(resolved, route)
                    HandshakeStage.INBOUND_AUTH ->
                        jmapSubmit = transport.inbound(resolved, email, checkNotNull(secret), provider, route)
                    HandshakeStage.OUTBOUND_SUBMISSION ->
                        if (resolved.jmapUrl == null) transport.outbound(resolved, email, checkNotNull(secret), provider, route)
                        else if (!jmapSubmit) throw ProbeSubmissionUnavailable()
                }
                steps += HandshakeStepResult(stage, title(stage), true, if (sandbox) 0 else elapsed(start),
                    if (sandbox) "本地沙盒离线核验通过" else "通过")
            } catch (failure: java.io.IOException) {
                val hint = when (failure) {
                    is ProxyUnreachableException -> failure.message ?: "专用代理不可达；已严格阻断直连"
                    is ProbeAuthRejected -> if (sandbox) "本地沙盒凭据被拒绝；请使用至少 6 位有效测试值"
                        else "凭据被拒绝；请更新授权码或令牌"
                    is ProbeSubmissionUnavailable -> "JMAP 未授予邮件投递能力"
                    is UnknownHostException -> "DNS 无法解析到允许的公网地址；请检查域名或网络"
                    is SSLException -> "TLS 证书或协议校验失败；请检查主机名与端口"
                    is SocketTimeoutException -> "连接超时；请检查网络或端口是否被阻断"
                    is RemoteServiceException -> failure.message.orEmpty()
                    else -> "连接或协议握手受阻；请检查端口、服务状态和网络"
                }
                val action = if (stage == HandshakeStage.OUTBOUND_SUBMISSION && provider == MailProviderType.OUTLOOK)
                    "$hint；可检查 Graph 发信授权" else hint
                steps += HandshakeStepResult(stage, title(stage), false, if (sandbox) 0 else elapsed(start), hint, action)
                return@withContext ProbeAssessment(report(email, provider, steps, action), sandbox)
            }
        }
        ProbeAssessment(report(email, provider, steps, ""), sandbox)
    }

    private fun report(email: String, provider: MailProviderType, steps: List<HandshakeStepResult>, hint: String) =
        ConnectionProbeReport(email.takeIf(InputBoundaryValidator::email).orEmpty(), provider, hint.isEmpty(),
            HandshakeStage.entries.map { stage ->
                steps.firstOrNull { it.stage == stage } ?: HandshakeStepResult(
                    stage, title(stage), false, 0, if (steps.isEmpty() && stage == HandshakeStage.DNS) hint else "未执行"
                )
            }, hint)

    private fun title(stage: HandshakeStage) = when (stage) {
        HandshakeStage.DNS -> "DNS 解析"
        HandshakeStage.TLS -> "TLS 连接"
        HandshakeStage.INBOUND_AUTH -> "入站认证"
        HandshakeStage.OUTBOUND_SUBMISSION -> "出站通道"
    }

    private fun elapsed(start: Long) = ((System.nanoTime() - start) / 1_000_000).toInt()
}

internal fun endpoints(
    email: String, provider: MailProviderType, imap: String?, smtp: String?, sandbox: Boolean = false
): MailEndpoints {
    require(InputBoundaryValidator.email(email)) { "邮箱地址无效" }
    val preset = ProviderCatalog.preset(provider, email)
    if (preset.supportsJmap) {
        val raw = imap?.takeUnless(String::isBlank)?.let {
            if ("://" in it) it else "https://$it/jmap/session"
        } ?: "https://api.fastmail.com/jmap/session"
        val url = if (sandbox) sandboxHttps(raw) else InputBoundaryValidator.httpsEndpoint(raw)
        require(smtp.isNullOrBlank()) { "JMAP 不使用 SMTP 覆写" }
        return MailEndpoints(url.host, url.port, "", 0, url.toString())
    }
    require(provider !in setOf(MailProviderType.WORKBUDDY_AGENT, MailProviderType.MUSE_MAIL)) { "请使用独立连接器" }
    val domain = email.substringAfter('@')
    val inbound = parseHost(imap?.takeUnless(String::isBlank)
        ?: preset.imapHost.ifEmpty { if (sandbox) "imap.$domain" else "" }, preset.imapPort, sandbox)
    val outbound = parseHost(smtp?.takeUnless(String::isBlank)
        ?: preset.smtpHost.ifEmpty { if (sandbox) "smtp.$domain" else "" }, preset.smtpPort, sandbox)
    return MailEndpoints(inbound.first, inbound.second, outbound.first, outbound.second)
}

private fun parseHost(value: String, defaultPort: Int, sandbox: Boolean): Pair<String, Int> {
    val host = value.substringBefore(':')
    val port = if (':' in value) value.substringAfter(':').toIntOrNull() else defaultPort
    require(port != null && InputBoundaryValidator.port(port) &&
        InputBoundaryValidator.host(host) && (sandbox || InputBoundaryValidator.publicHost(host))) { "邮箱主机或端口无效" }
    return host to port
}

internal class ProbeAuthRejected : java.io.IOException()
private class ProbeSubmissionUnavailable : java.io.IOException()

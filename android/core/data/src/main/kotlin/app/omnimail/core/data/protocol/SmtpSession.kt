package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.data.network.ProxyUnreachableException
import app.omnimail.core.data.network.ResolvedNetworkRoute
import java.io.EOFException
import java.io.IOException
import java.net.SocketException
import java.net.SocketTimeoutException
import javax.net.ssl.SSLException

/**
 * 打开 SMTP 会话；针对 465 隐式 TLS 端口在部分移动网络被丢包阻断的场景，在未发送任何认证/邮件数据前自动回退 587 STARTTLS。
 */
internal fun openSmtpWithFallback(
    endpoints: MailEndpoints,
    provider: MailProviderType? = null,
    route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect,
    connector: (MailEndpoints) -> SmtpSession = { smtpSession(it, route) }
): SmtpSession {
    return try {
        connector(endpoints)
    } catch (firstError: IOException) {
        if (firstError is ProxyUnreachableException) throw firstError
        val canFallback = endpoints.smtpPort == 465 && firstError !is SSLException &&
            provider != MailProviderType.FASTMAIL_JMAP &&
            (firstError is SocketTimeoutException || firstError is EOFException || firstError is SocketException)
        if (!canFallback) throw firstError
        connector(endpoints.copy(smtpPort = 587))
    }
}

internal fun smtpSession(
    endpoints: MailEndpoints,
    route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
): SmtpSession {
    val startTls = endpoints.smtpPort in setOf(25, 587)
    val socket = if (startTls) plainSocket(endpoints.smtp, endpoints.smtpPort, route)
    else secureSocket(endpoints.smtp, endpoints.smtpPort, route)
    try {
        socket.soTimeout = 15_000
        var session = SmtpSession(MailWire(socket, timeoutSeconds = 45L))
        session.expect(220)
        session.command("EHLO omnimail.local", 250)
        if (startTls) {
            session.command("STARTTLS", 220)
            val tlsSocket = wrapTls(socket, endpoints.smtp, endpoints.smtpPort).apply { soTimeout = 15_000 }
            session = SmtpSession(MailWire(tlsSocket, timeoutSeconds = 45L))
            session.command("EHLO omnimail.local", 250)
        }
        return session
    } catch (failure: Exception) {
        socket.close()
        throw failure
    }
}

internal class SmtpSession(private val channel: MailWire) : AutoCloseable {
    private var capabilities: List<String> = emptyList()

    fun authenticate(email: String, secret: String, provider: MailProviderType) {
        val options = capabilities.filter { it.startsWith("AUTH", ignoreCase = true) }
            .flatMap { it.replace('=', ' ').split(Regex("\\s+")).drop(1) }.map { it.uppercase() }
        val useXOAuth2 = (provider == MailProviderType.OUTLOOK || provider == MailProviderType.GMAIL) &&
            isOAuthBearerLike(secret) && ("XOAUTH2" in options || provider == MailProviderType.OUTLOOK)
        if (useXOAuth2) {
            channel.write("AUTH XOAUTH2 ${oauth(email, secret)}")
            val reply = response()
            val final = if (reply.first == 334) {
                channel.write("")
                response()
            } else reply
            if (final.first != 235) throw ProbeAuthRejected()
            return
        }
        if ("PLAIN" in options || options.isEmpty()) {
            channel.write("AUTH PLAIN ${b64("\u0000$email\u0000$secret")}")
            if (response().first == 235) return
            if ("LOGIN" !in options) throw ProbeAuthRejected()
        }
        if ("LOGIN" in options) {
            if (authLogin(email, secret) == 235) return
            throw ProbeAuthRejected()
        }
        throw IOException("SMTP 服务端未通告可用认证机制")
    }

    private fun authLogin(email: String, secret: String): Int {
        channel.write("AUTH LOGIN")
        if (response().first != 334) return 535
        channel.write(b64(email))
        if (response().first != 334) return 535
        channel.write(b64(secret))
        return response().first
    }

    fun send(email: String, draft: ComposeDraft, attachments: List<OutboundAttachmentPayload> = emptyList()) {
        command("MAIL FROM:<$email>", 250)
        (draft.to + draft.cc + draft.bcc).distinct().forEach { command("RCPT TO:<$it>", 250, 251) }
        command("DATA", 354)
        try {
            val lines = MimeMessageComposer.composeLines(email, draft, attachments, includeBccHeader = false)
            lines.forEach { line -> channel.write(MimeMessageComposer.dotStuff(line)) }
        } catch (_: IOException) {
            throw IOException()
        }
        val final = try {
            channel.write(".")
            response().first
        } catch (_: IOException) {
            throw SmtpDeliveryUncertain()
        }
        if (final != 250) throw IOException()
    }

    fun command(text: String, vararg expected: Int) {
        channel.write(text)
        val lines = expect(*expected)
        if (text.startsWith("EHLO ", ignoreCase = true)) capabilities = lines
    }

    fun expect(vararg expected: Int): List<String> {
        val (code, lines) = response()
        if (code in setOf(530, 534, 535)) throw ProbeAuthRejected()
        if (code !in expected) throw IOException()
        return lines
    }

    private fun response(): Pair<Int, List<String>> {
        val lines = mutableListOf<String>()
        var expectedCode: Int? = null
        repeat(64) {
            val line = channel.read()
            val code = line.take(3).toIntOrNull() ?: throw IOException()
            if (expectedCode != null && expectedCode != code) throw IOException()
            expectedCode = code
            lines += line.drop(4)
            when (line.getOrNull(3)) {
                ' ', null -> return code to lines
                '-' -> Unit
                else -> throw IOException()
            }
        }
        throw IOException()
    }

    override fun close() = channel.close()
}

internal class SmtpDeliveryUncertain : IOException()

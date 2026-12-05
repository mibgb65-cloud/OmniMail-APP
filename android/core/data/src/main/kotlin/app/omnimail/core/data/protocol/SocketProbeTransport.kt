package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.JmapSessionClient
import app.omnimail.core.data.network.applyingPublicPolicy
import app.omnimail.core.data.security.InputBoundaryValidator
import java.io.EOFException
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.Socket
import java.net.SocketTimeoutException
import java.util.Base64
import javax.net.ssl.SSLSocket
import javax.net.ssl.SSLSocketFactory

internal class SocketProbeTransport : ProbeTransport {
    private val jmap = JmapSessionClient(HttpClientFactory.publicGateway())

    override suspend fun dns(endpoints: MailEndpoints) {
        resolve(endpoints.imap)
        if (endpoints.smtp.isNotEmpty()) resolve(endpoints.smtp)
    }

    override suspend fun tls(endpoints: MailEndpoints) {
        secureSocket(endpoints.imap, endpoints.imapPort).use { }
        if (endpoints.smtp.isNotEmpty()) openSmtpWithFallback(endpoints).close()
    }

    override suspend fun inbound(
        endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType
    ): Boolean {
        endpoints.jmapUrl?.let {
            return jmap.discover(InputBoundaryValidator.httpsEndpoint(it), secret).canSubmit
        }
        secureSocket(endpoints.imap, endpoints.imapPort).use { socket ->
            val wire = MailWire(socket, timeoutSeconds = 20L)
            authenticateImap(wire, email, secret, provider, endpoints.imap)
            wire.write("a03 EXAMINE INBOX")
            if (!wire.imapStatus("a03")) throw ProbeAuthRejected()
        }
        return false
    }

    override suspend fun outbound(
        endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType
    ) {
        openSmtpWithFallback(endpoints, provider).use { it.authenticate(email, secret, provider) }
    }
}

internal fun authenticateImap(
    channel: MailWire,
    email: String,
    secret: String,
    provider: MailProviderType,
    host: String = ""
) {
    val greeting = channel.read()
    if (!greeting.startsWith("* OK", ignoreCase = true)) throw IOException()
    val needsId = provider == MailProviderType.NETEASE_163 ||
        listOf(".163.com", ".126.com", ".yeah.net").any { host.endsWith(it, ignoreCase = true) }
    val idCmd = "ID (\"name\" \"OmniMail\" \"version\" \"0.1.0\" \"vendor\" \"OmniMail Android\" \"support-url\" \"https://omnimail.local\")"
    if (needsId) {
        channel.write("a01 $idCmd")
        runCatching { channel.imapStatus("a01") }
    }
    val authed = if ((provider == MailProviderType.OUTLOOK || provider == MailProviderType.GMAIL) && isOAuthBearerLike(secret)) {
        channel.write("a02 AUTHENTICATE XOAUTH2")
        if (!channel.read().startsWith("+")) throw ProbeAuthRejected()
        channel.write(oauth(email, secret))
        channel.imapStatus("a02", cancelContinuation = true)
    } else {
        channel.write("a02 LOGIN ${quoted(email)} ${quoted(secret)}")
        if (channel.imapStatus("a02", cancelContinuation = true)) true else {
            channel.write("a02p AUTHENTICATE PLAIN")
            if (!channel.read().startsWith("+")) false else {
                channel.write(b64("\u0000$email\u0000$secret"))
                channel.imapStatus("a02p", cancelContinuation = true)
            }
        }
    }
    if (!authed) throw ProbeAuthRejected()
    if (needsId || greeting.contains(" ID", ignoreCase = true)) {
        channel.write("a02i $idCmd")
        runCatching { channel.imapStatus("a02i") }
    }
}

internal fun resolve(host: String): List<InetAddress> =
    InetAddress.getAllByName(host).toList().applyingPublicPolicy()

internal fun plainSocket(host: String, port: Int): Socket = Socket(java.net.Proxy.NO_PROXY).also {
    try {
        it.soTimeout = 10_000
        it.connect(InetSocketAddress(resolve(host).first(), port), 10_000)
    } catch (failure: Exception) {
        it.close()
        throw failure
    }
}

internal fun secureSocket(host: String, port: Int): SSLSocket = wrapTls(plainSocket(host, port), host, port)

internal fun wrapTls(socket: Socket, host: String, port: Int): SSLSocket {
    try {
        val factory = SSLSocketFactory.getDefault() as SSLSocketFactory
        return (factory.createSocket(socket, host, port, true) as SSLSocket).apply {
            soTimeout = 10_000
            enabledProtocols = enabledProtocols.filter { it == "TLSv1.2" || it == "TLSv1.3" }.toTypedArray()
            sslParameters = sslParameters.apply { endpointIdentificationAlgorithm = "HTTPS" }
            startHandshake()
        }
    } catch (failure: Exception) {
        socket.close()
        throw failure
    }
}

internal class MailWire(
    rawInput: InputStream,
    private val output: OutputStream,
    private val onClose: () -> Unit = {},
    timeoutSeconds: Long = 20L
) : AutoCloseable {
    constructor(socket: Socket, timeoutSeconds: Long = 20L) : this(
        socket.getInputStream(), socket.getOutputStream(), socket::close, timeoutSeconds
    )

    private val input = rawInput.buffered()
    private val deadline = System.nanoTime() + timeoutSeconds * 1_000_000_000L

    fun read(limit: Int = 8192): String = buildString {
        repeat(limit) {
            if (System.nanoTime() >= deadline) throw SocketTimeoutException()
            val value = input.read()
            if (value < 0) throw EOFException()
            if (value == 10) return@buildString
            if (value != 13) append(value.toChar())
        }
        throw IOException()
    }

    fun readLiteral(size: Int, maxBytes: Int = 262_144): ByteArray = readLiteralCapped(size, maxBytes, maxBytes)

    fun readLiteralCapped(size: Int, keepBytes: Int = 262_144, maxStreamBytes: Int = 16_777_216): ByteArray {
        if (size !in 0..maxStreamBytes) throw IOException()
        val keptLen = size.coerceAtMost(keepBytes)
        val result = ByteArray(keptLen)
        val discard = ByteArray(4096)
        var read = 0
        while (read < size) {
            if (System.nanoTime() >= deadline) throw SocketTimeoutException()
            val count = if (read < keptLen) input.read(result, read, keptLen - read)
            else input.read(discard, 0, (size - read).coerceAtMost(discard.size))
            if (count < 0) throw EOFException()
            read += count
        }
        return result
    }

    fun write(command: String) {
        if (System.nanoTime() >= deadline) throw SocketTimeoutException()
        output.write("$command\r\n".toByteArray(Charsets.UTF_8))
        output.flush()
    }

    fun imapStatus(tag: String, cancelContinuation: Boolean = false, inspect: (String) -> Unit = {}): Boolean {
        repeat(80) {
            val line = read()
            inspect(line)
            if (line.startsWith("$tag ", ignoreCase = true))
                return line.substringAfter(' ').substringBefore(' ').equals("OK", ignoreCase = true)
            if (line.startsWith("+")) {
                if (!cancelContinuation) throw IOException()
                write("")
            }
        }
        throw IOException()
    }

    override fun close() = onClose()
}

private fun quoted(value: String) = "\"" + value.replace("\\", "\\\\").replace("\"", "\\\"") + "\""
internal fun b64(value: String) = Base64.getEncoder().encodeToString(value.toByteArray())
internal fun oauth(email: String, secret: String) = b64("user=$email\u0001auth=Bearer $secret\u0001\u0001")
internal fun isOAuthBearerLike(secret: String): Boolean = secret.length >= 48 && ' ' !in secret && ('.' in secret || secret.startsWith("ya29.", true) || secret.startsWith("Ew", false))

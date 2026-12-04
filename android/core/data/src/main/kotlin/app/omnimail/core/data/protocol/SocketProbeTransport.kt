package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailProviderType
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.JmapSessionClient
import app.omnimail.core.data.network.applyingPublicPolicy
import app.omnimail.core.data.security.InputBoundaryValidator
import java.io.EOFException
import java.io.IOException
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
        if (endpoints.smtp.isNotEmpty()) smtpSession(endpoints).close()
    }

    override suspend fun inbound(
        endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType
    ): Boolean {
        endpoints.jmapUrl?.let {
            return jmap.discover(InputBoundaryValidator.httpsEndpoint(it), secret).canSubmit
        }
        secureSocket(endpoints.imap, endpoints.imapPort).use { socket ->
            authenticateImap(MailWire(socket), email, secret, provider)
        }
        return false
    }

    override suspend fun outbound(
        endpoints: MailEndpoints, email: String, secret: String, provider: MailProviderType
    ) {
        smtpSession(endpoints).use { it.authenticate(email, secret, provider) }
    }
}

internal fun authenticateImap(channel: MailWire, email: String, secret: String, provider: MailProviderType) {
    val greeting = channel.read()
    if (!greeting.startsWith("* OK", ignoreCase = true)) throw IOException()
    if (provider == MailProviderType.NETEASE_163) {
        channel.write("a01 ID (\"name\" \"OmniMail Android\" \"vendor\" \"OmniMail\" \"version\" \"1.0\")")
        channel.imapStatus("a01")
    }
    if (provider == MailProviderType.OUTLOOK) {
        channel.write("a02 AUTHENTICATE XOAUTH2")
        if (!channel.read().startsWith("+")) throw ProbeAuthRejected()
        channel.write(oauth(email, secret))
    } else channel.write("a02 LOGIN ${quoted(email)} ${quoted(secret)}")
    if (!channel.imapStatus("a02", cancelContinuation = true)) throw ProbeAuthRejected()
}

internal fun resolve(host: String): List<InetAddress> =
    InetAddress.getAllByName(host).toList().applyingPublicPolicy()

internal fun plainSocket(host: String, port: Int): Socket = Socket(java.net.Proxy.NO_PROXY).also {
    try {
        it.soTimeout = 5_000
        it.connect(InetSocketAddress(resolve(host).first(), port), 5_000)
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
            soTimeout = 5_000
            enabledProtocols = enabledProtocols.filter { it == "TLSv1.2" || it == "TLSv1.3" }.toTypedArray()
            sslParameters = sslParameters.apply { endpointIdentificationAlgorithm = "HTTPS" }
            startHandshake()
        }
    } catch (failure: Exception) {
        socket.close()
        throw failure
    }
}

internal class MailWire(private val socket: Socket) : AutoCloseable {
    private val input = socket.getInputStream().buffered()
    private val output = socket.getOutputStream()
    private val deadline = System.nanoTime() + 15_000_000_000L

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

    fun readLiteral(size: Int): ByteArray {
        if (size !in 0..32_768) throw IOException()
        val result = ByteArray(size)
        var read = 0
        while (read < size) {
            if (System.nanoTime() >= deadline) throw SocketTimeoutException()
            val count = input.read(result, read, size - read)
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

    override fun close() = socket.close()
}

private fun quoted(value: String) = "\"" + value.replace("\\", "\\\\").replace("\"", "\\\"") + "\""
internal fun b64(value: String) = Base64.getEncoder().encodeToString(value.toByteArray())
internal fun oauth(email: String, secret: String) = b64("user=$email\u0001auth=Bearer $secret\u0001\u0001")

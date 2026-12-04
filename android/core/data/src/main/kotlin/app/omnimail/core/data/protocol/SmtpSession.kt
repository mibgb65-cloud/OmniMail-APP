package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.ComposeDraft
import app.omnimail.core.contract.model.MailProviderType
import java.io.IOException
import java.util.Base64

internal fun smtpSession(endpoints: MailEndpoints): SmtpSession {
    val startTls = endpoints.smtpPort in setOf(25, 587)
    val socket = if (startTls) plainSocket(endpoints.smtp, endpoints.smtpPort)
        else secureSocket(endpoints.smtp, endpoints.smtpPort)
    try {
        var session = SmtpSession(MailWire(socket))
        session.expect(220)
        session.command("EHLO localhost", 250)
        if (startTls) {
            session.command("STARTTLS", 220)
            session = SmtpSession(MailWire(wrapTls(socket, endpoints.smtp, endpoints.smtpPort)))
            session.command("EHLO localhost", 250)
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
            .flatMap { it.replace('=', ' ').split(' ').drop(1) }.map { it.uppercase() }
        val (code, _) = when {
            provider == MailProviderType.OUTLOOK -> {
                channel.write("AUTH XOAUTH2 ${oauth(email, secret)}")
                val reply = response()
                if (reply.first == 334) { channel.write(""); response() } else reply
            }
            "PLAIN" in options -> {
                channel.write("AUTH PLAIN ${b64("\u0000$email\u0000$secret")}")
                response()
            }
            "LOGIN" in options -> {
                command("AUTH LOGIN", 334)
                command(b64(email), 334)
                channel.write(b64(secret))
                response()
            }
            else -> throw IOException()
        }
        if (code != 235) throw ProbeAuthRejected()
    }

    fun send(email: String, draft: ComposeDraft) {
        command("MAIL FROM:<$email>", 250)
        (draft.to + draft.cc + draft.bcc).distinct().forEach { command("RCPT TO:<$it>", 250, 251) }
        command("DATA", 354)
        try {
            channel.write("From: <$email>")
            addressHeader("To", draft.to)
            addressHeader("Cc", draft.cc)
            draft.subject.codePoints().toArray().toList().chunked(10).forEachIndexed { index, points ->
                val part = String(points.toIntArray(), 0, points.size)
                channel.write((if (index == 0) "Subject: " else " ") + "=?UTF-8?B?${b64(part)}?=")
            }
            channel.write("Date: " + java.time.ZonedDateTime.now(java.time.ZoneOffset.UTC)
                .format(java.time.format.DateTimeFormatter.RFC_1123_DATE_TIME))
            channel.write("MIME-Version: 1.0")
            channel.write("Content-Type: text/plain; charset=UTF-8")
            channel.write("Content-Transfer-Encoding: base64")
            channel.write("")
            Base64.getMimeEncoder().encodeToString(draft.body.toByteArray()).split("\r\n").forEach(channel::write)
        } catch (_: IOException) {
            // 没有发送终止符，服务器不能接收这封邮件。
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

    private fun addressHeader(name: String, addresses: List<String>) {
        addresses.forEachIndexed { index, address ->
            channel.write((if (index == 0) "$name: " else " ") + "<$address>" +
                if (index == addresses.lastIndex) "" else ",")
        }
    }

    fun command(text: String, vararg expected: Int) {
        channel.write(text)
        val lines = expect(*expected)
        if (text.startsWith("EHLO ")) capabilities = lines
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
                ' ' , null -> return code to lines
                '-' -> Unit
                else -> throw IOException()
            }
        }
        throw IOException()
    }

    override fun close() = channel.close()
}

internal class SmtpDeliveryUncertain : IOException()

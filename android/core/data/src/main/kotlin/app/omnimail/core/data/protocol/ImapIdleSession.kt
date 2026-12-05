package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.data.network.ResolvedNetworkRoute
import java.io.IOException
import java.net.SocketTimeoutException

internal enum class IdleCycleOutcome {
    NEW_MAIL_ARRIVED,
    KEEPALIVE_RENEW,
    UNSUPPORTED,
    SERVER_BYE
}

/**
 * 轻量级 RFC 2177 IMAP IDLE 单周期会话（只读 `EXAMINE INBOX` + 24 分钟保活心跳 + 即时 `DONE` 收尾）。
 */
internal class ImapIdleSession(
    private val inboxClient: ImapInboxClient = ImapInboxClient()
) {
    fun listenOnce(
        endpoint: MailEndpoints,
        account: MailAccount,
        secret: String,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect,
        idleWindowSeconds: Int = DEFAULT_IDLE_SECONDS,
        registerAbortHandle: (() -> Unit) -> Unit = {}
    ): IdleCycleOutcome {
        secureSocket(endpoint.imap, endpoint.imapPort, route).use { socket ->
            socket.soTimeout = 15_000
            val wire = MailWire(socket, timeoutSeconds = (idleWindowSeconds + 45).toLong())
            registerAbortHandle {
                runCatching { wire.write("DONE") }
                runCatching { socket.close() }
            }
            authenticateImap(wire, account.email, secret, account.provider, endpoint.imap)
            inboxClient.examineMailbox(wire, "INBOX", "i01")
            socket.soTimeout = idleWindowSeconds.coerceIn(5, 1_740) * 1_000
            return runIdleTag(wire)
        }
    }

    internal fun runIdleTag(wire: MailWire): IdleCycleOutcome {
        wire.write("i02 IDLE")
        var enteredIdle = false
        var guard = 0
        while (!enteredIdle && guard++ < 24) {
            val line = wire.read()
            when {
                line.startsWith("+") -> enteredIdle = true
                line.startsWith("i02 ", ignoreCase = true) -> return IdleCycleOutcome.UNSUPPORTED
                line.startsWith("* BYE", ignoreCase = true) -> return IdleCycleOutcome.SERVER_BYE
            }
        }
        if (!enteredIdle) return IdleCycleOutcome.UNSUPPORTED

        return try {
            repeat(256) {
                val line = wire.read()
                if (line.startsWith("* BYE", ignoreCase = true)) return IdleCycleOutcome.SERVER_BYE
                if (existsOrRecent.containsMatchIn(line)) {
                    finishIdle(wire)
                    return IdleCycleOutcome.NEW_MAIL_ARRIVED
                }
            }
            finishIdle(wire)
            IdleCycleOutcome.KEEPALIVE_RENEW
        } catch (_: SocketTimeoutException) {
            runCatching { finishIdle(wire) }
            IdleCycleOutcome.KEEPALIVE_RENEW
        }
    }

    private fun finishIdle(wire: MailWire) {
        wire.write("DONE")
        repeat(24) {
            val line = wire.read()
            if (line.startsWith("i02 ", ignoreCase = true)) return
            if (line.startsWith("* BYE", ignoreCase = true)) throw IOException("IDLE closed by server")
        }
    }

    companion object {
        const val DEFAULT_IDLE_SECONDS = 1_440 // 24 分钟保活（低于 RFC 2177 29 分钟服务端超时上限）
        private val existsOrRecent = Regex("""^\*\s+\d+\s+(?:EXISTS|RECENT)\b""", RegexOption.IGNORE_CASE)
    }
}

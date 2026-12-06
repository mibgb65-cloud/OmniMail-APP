package app.omnimail.core.data.protocol

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.security.diskId
import java.time.Instant
import kotlinx.serialization.Serializable

@Serializable
internal data class BackfillCheckpoint(
    val uidValidity: String = "",
    val upperBoundUid: Long = Long.MAX_VALUE,
    val fetchedSoFar: Int = 0,
    val totalEstimated: Int = 0,
    val jmapPosition: Int = 0,
    val completed: Boolean = false,
    val windowDays: Int = 90
)

internal data class BackfillChunkResult(
    val messages: List<MailMessage>,
    val nextCheckpoint: BackfillCheckpoint
)

/**
 * 分段断点历史拉取与联系人定向补齐 IMAP 客户端（低优先级批处理，不阻塞前台增量同步）。
 */
internal class ImapHistoryBackfillClient(
    private val inboxClient: ImapInboxClient = ImapInboxClient()
) {
    fun fetchChunk(
        endpoint: MailEndpoints,
        account: MailAccount,
        secret: String,
        checkpoint: BackfillCheckpoint,
        windowDays: Int,
        mailboxName: String = "INBOX",
        folderKind: SystemFolderKind = SystemFolderKind.INBOX,
        chunkSize: Int = 20,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): BackfillChunkResult {
        secureSocket(endpoint.imap, endpoint.imapPort, route).use { socket ->
            socket.soTimeout = 20_000
            val wire = MailWire(socket, timeoutSeconds = 75L)
            return fetchChunkSession(wire, account, secret, checkpoint, windowDays, mailboxName, folderKind, chunkSize, endpoint.imap)
        }
    }

    internal fun fetchChunkSession(
        wire: MailWire,
        account: MailAccount,
        secret: String,
        checkpoint: BackfillCheckpoint,
        windowDays: Int,
        mailboxName: String = "INBOX",
        folderKind: SystemFolderKind = SystemFolderKind.INBOX,
        chunkSize: Int = 20,
        imapHost: String = ""
    ): BackfillChunkResult {
        authenticateImap(wire, account.email, secret, account.provider, imapHost)
        val validity = inboxClient.examineMailbox(wire, mailboxName, "b01")
        val sameValidity = checkpoint.uidValidity == validity && checkpoint.windowDays == windowDays
        val upper = if (sameValidity) checkpoint.upperBoundUid else Long.MAX_VALUE
        val baseCount = if (sameValidity) checkpoint.fetchedSoFar else 0

        if (windowDays > 0) {
            val since = ImapInboxClient.day.format(Instant.now().minusSeconds(windowDays * 86_400L))
            wire.write("b02 UID SEARCH SINCE $since")
        } else {
            wire.write("b02 UID SEARCH ALL")
        }
        val allUids = inboxClient.readSearch(wire, "b02")
            .mapNotNull { it.toLongOrNull()?.let { n -> n to it } }
            .sortedBy { it.first }
        val total = allUids.size
        val candidates = allUids.filter { it.first < upper }
        if (candidates.isEmpty()) {
            return BackfillChunkResult(
                messages = emptyList(),
                nextCheckpoint = BackfillCheckpoint(validity, 0L, baseCount, total, completed = true, windowDays = windowDays)
            )
        }
        val batch = candidates.takeLast(chunkSize.coerceIn(1, 30))
        val minUid = batch.first().first
        val done = candidates.size <= batch.size
        val fetched = batch.mapNotNull { (_, uidStr) -> inboxClient.fetchMail(wire, uidStr, validity, account, folderKind) }
        return BackfillChunkResult(
            messages = fetched,
            nextCheckpoint = BackfillCheckpoint(
                uidValidity = validity,
                upperBoundUid = minUid,
                fetchedSoFar = baseCount + batch.size,
                totalEstimated = total,
                completed = done,
                windowDays = windowDays
            )
        )
    }

    fun fetchByContactAddresses(
        endpoint: MailEndpoints,
        account: MailAccount,
        secret: String,
        addresses: List<String>,
        existingIds: Set<String>,
        maxCount: Int = 25,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): List<MailMessage> {
        val cleanAddrs = addresses.map { it.trim().lowercase() }.filter(InputBoundaryValidator::email).distinct().take(6)
        if (cleanAddrs.isEmpty()) return emptyList()
        secureSocket(endpoint.imap, endpoint.imapPort, route).use { socket ->
            socket.soTimeout = 20_000
            val wire = MailWire(socket, timeoutSeconds = 60L)
            return fetchByContactSession(wire, account, secret, cleanAddrs, existingIds, maxCount, endpoint.imap)
        }
    }

    internal fun fetchByContactSession(
        wire: MailWire,
        account: MailAccount,
        secret: String,
        cleanAddrs: List<String>,
        existingIds: Set<String>,
        maxCount: Int = 25,
        imapHost: String = ""
    ): List<MailMessage> {
        authenticateImap(wire, account.email, secret, account.provider, imapHost)
        val validity = inboxClient.examineMailbox(wire, "INBOX", "c01")
        val matchedUids = linkedSetOf<String>()
        cleanAddrs.forEachIndexed { idx, addr ->
            wire.write("cf$idx UID SEARCH FROM \"$addr\"")
            matchedUids += inboxClient.readSearch(wire, "cf$idx")
            wire.write("ct$idx UID SEARCH TO \"$addr\"")
            matchedUids += inboxClient.readSearch(wire, "ct$idx")
        }
        val unseenUids = matchedUids.filter { uid ->
            "imap-${diskId("${account.id}:$validity:$uid")}" !in existingIds
        }.takeLast(maxCount.coerceIn(1, 30))
        return unseenUids.mapNotNull { uid -> inboxClient.fetchMail(wire, uid, validity, account) }
    }

    fun discoverSpamTrashMailboxes(
        endpoint: MailEndpoints,
        account: MailAccount,
        secret: String,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): List<Pair<String, SystemFolderKind>> {
        secureSocket(endpoint.imap, endpoint.imapPort, route).use { socket ->
            socket.soTimeout = 15_000
            val wire = MailWire(socket, timeoutSeconds = 25L)
            authenticateImap(wire, account.email, secret, account.provider, endpoint.imap)
            wire.write("l01 LIST \"\" \"*\"")
            val found = mutableListOf<Pair<String, SystemFolderKind>>()
            wire.imapStatus("l01") { line ->
                if (!line.startsWith("* LIST ", true)) return@imapStatus
                val box = listNameRegex.find(line)?.let { it.groupValues[1].ifBlank { it.groupValues[2] } } ?: return@imapStatus
                when {
                    line.contains("\\Junk", true) || line.contains("\\Spam", true) || box.equals("Junk", true) || box.equals("Spam", true) ->
                        if (found.none { it.second == SystemFolderKind.SPAM }) found += box to SystemFolderKind.SPAM
                    line.contains("\\Trash", true) || box.equals("Trash", true) || box.equals("Deleted Messages", true) ->
                        if (found.none { it.second == SystemFolderKind.TRASH }) found += box to SystemFolderKind.TRASH
                }
            }
            return found
        }
    }

    private companion object {
        val listNameRegex = Regex("""\s(?:"([^"]+)"|([^\s"]+))\s*$""")
    }
}

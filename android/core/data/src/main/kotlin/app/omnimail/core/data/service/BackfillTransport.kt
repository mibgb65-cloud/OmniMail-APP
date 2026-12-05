package app.omnimail.core.data.service

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.JmapInboxClient
import app.omnimail.core.data.protocol.BackfillCheckpoint
import app.omnimail.core.data.protocol.BackfillChunkResult
import app.omnimail.core.data.protocol.ImapHistoryBackfillClient
import app.omnimail.core.data.protocol.MailEndpoints
import app.omnimail.core.data.security.InputBoundaryValidator

internal interface BackfillTransport {
    suspend fun fetchFolderChunk(
        account: MailAccount, endpoint: MailEndpoints, secret: String,
        checkpoint: BackfillCheckpoint, windowDays: Int, mailboxName: String, folderKind: SystemFolderKind
    ): BackfillChunkResult

    suspend fun listSpamTrashFolders(account: MailAccount, endpoint: MailEndpoints, secret: String): List<Pair<String, SystemFolderKind>> = emptyList()

    suspend fun fetchContactMessages(
        account: MailAccount, endpoint: MailEndpoints, secret: String, addresses: List<String>, existingIds: Set<String>
    ): List<MailMessage> = emptyList()
}

internal class LiveBackfillTransport(
    private val imap: ImapHistoryBackfillClient = ImapHistoryBackfillClient(),
    private val jmap: JmapInboxClient = JmapInboxClient(HttpClientFactory.publicGateway())
) : BackfillTransport {
    override suspend fun fetchFolderChunk(
        account: MailAccount, endpoint: MailEndpoints, secret: String,
        checkpoint: BackfillCheckpoint, windowDays: Int, mailboxName: String, folderKind: SystemFolderKind
    ): BackfillChunkResult = if (endpoint.jmapUrl == null) {
        imap.fetchChunk(endpoint, account, secret, checkpoint, windowDays, mailboxName, folderKind)
    } else {
        val sameWindow = checkpoint.windowDays == windowDays && checkpoint.uidValidity == "jmap"
        val pos = if (sameWindow) checkpoint.jmapPosition else 0
        val (items, total) = jmap.fetchPage(InputBoundaryValidator.httpsEndpoint(endpoint.jmapUrl), account, secret, windowDays, pos, 20)
        val nextPos = pos + items.size
        BackfillChunkResult(items, BackfillCheckpoint("jmap", 0L, nextPos, total, nextPos, items.isEmpty() || nextPos >= total, windowDays))
    }

    override suspend fun listSpamTrashFolders(account: MailAccount, endpoint: MailEndpoints, secret: String) =
        if (endpoint.jmapUrl == null) runCatching { imap.discoverSpamTrashMailboxes(endpoint, account, secret) }.getOrDefault(emptyList()) else emptyList()

    override suspend fun fetchContactMessages(
        account: MailAccount, endpoint: MailEndpoints, secret: String, addresses: List<String>, existingIds: Set<String>
    ): List<MailMessage> =
        if (endpoint.jmapUrl == null) imap.fetchByContactAddresses(endpoint, account, secret, addresses, existingIds)
        else jmap.fetchPage(InputBoundaryValidator.httpsEndpoint(endpoint.jmapUrl), account, secret, 0, 0, 25, addresses).first.filter { it.id !in existingIds }
}

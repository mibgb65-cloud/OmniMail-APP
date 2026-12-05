package app.omnimail.core.data.service

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.SystemFolderKind
import app.omnimail.core.data.network.JmapInboxClient
import app.omnimail.core.data.network.ProxyRouteResolver
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.BackfillCheckpoint
import app.omnimail.core.data.protocol.BackfillChunkResult
import app.omnimail.core.data.protocol.ImapHistoryBackfillClient
import app.omnimail.core.data.protocol.MailEndpoints
import app.omnimail.core.data.security.InputBoundaryValidator

internal interface BackfillTransport {
    suspend fun fetchFolderChunk(
        account: MailAccount, endpoint: MailEndpoints, secret: String,
        checkpoint: BackfillCheckpoint, windowDays: Int, mailboxName: String, folderKind: SystemFolderKind,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): BackfillChunkResult

    suspend fun listSpamTrashFolders(
        account: MailAccount, endpoint: MailEndpoints, secret: String,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): List<Pair<String, SystemFolderKind>> = emptyList()

    suspend fun fetchContactMessages(
        account: MailAccount, endpoint: MailEndpoints, secret: String, addresses: List<String>, existingIds: Set<String>,
        route: ResolvedNetworkRoute = ResolvedNetworkRoute.ForceDirect
    ): List<MailMessage> = emptyList()
}

internal class LiveBackfillTransport(
    private val imap: ImapHistoryBackfillClient = ImapHistoryBackfillClient()
) : BackfillTransport {
    override suspend fun fetchFolderChunk(
        account: MailAccount, endpoint: MailEndpoints, secret: String,
        checkpoint: BackfillCheckpoint, windowDays: Int, mailboxName: String, folderKind: SystemFolderKind,
        route: ResolvedNetworkRoute
    ): BackfillChunkResult = if (endpoint.jmapUrl == null) {
        imap.fetchChunk(endpoint, account, secret, checkpoint, windowDays, mailboxName, folderKind, route = route)
    } else {
        val sameWindow = checkpoint.windowDays == windowDays && checkpoint.uidValidity == "jmap"
        val pos = if (sameWindow) checkpoint.jmapPosition else 0
        val jmap = JmapInboxClient(ProxyRouteResolver.httpClientFor(route))
        val (items, total) = jmap.fetchPage(InputBoundaryValidator.httpsEndpoint(endpoint.jmapUrl), account, secret, windowDays, pos, 20)
        val nextPos = pos + items.size
        BackfillChunkResult(items, BackfillCheckpoint("jmap", 0L, nextPos, total, nextPos, items.isEmpty() || nextPos >= total, windowDays))
    }

    override suspend fun listSpamTrashFolders(account: MailAccount, endpoint: MailEndpoints, secret: String, route: ResolvedNetworkRoute) =
        if (endpoint.jmapUrl == null) runCatching { imap.discoverSpamTrashMailboxes(endpoint, account, secret, route) }.getOrDefault(emptyList()) else emptyList()

    override suspend fun fetchContactMessages(
        account: MailAccount, endpoint: MailEndpoints, secret: String, addresses: List<String>, existingIds: Set<String>,
        route: ResolvedNetworkRoute
    ): List<MailMessage> =
        if (endpoint.jmapUrl == null) imap.fetchByContactAddresses(endpoint, account, secret, addresses, existingIds, route = route)
        else JmapInboxClient(ProxyRouteResolver.httpClientFor(route))
            .fetchPage(InputBoundaryValidator.httpsEndpoint(endpoint.jmapUrl), account, secret, 0, 0, 25, addresses).first.filter { it.id !in existingIds }
}

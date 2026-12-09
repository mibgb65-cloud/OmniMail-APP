package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.PeopleContactsRepository
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.db.Records
import app.omnimail.core.data.service.PeopleChatAggregator
import java.util.UUID

internal class PeopleDataRepository(
    private val store: RecordStore, private val compose: ComposeOutboxDataRepository,
    private val settings: SettingsDataRepository,
    private val contactBackfiller: suspend (String, List<String>) -> Int = { _, _ -> 0 }
) : PeopleContactsRepository {
    override fun observePeopleThreads(spaceId: String) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) {
            val chats = chats()
            chats.map { (thread, bubbles) ->
                bubbles.lastOrNull()?.takeIf { it.subjectTag == queuedTag }?.let { thread.copy(lastMessagePreview = it.strippedText.take(100),
                    timeLabel = it.timeLabel) } ?: thread
            }
        }
    }

    override fun observeChatBubbles(chatThreadId: String) = store.observe {
        val space = store.active()
        if (!store.known(space)) emptyList() else store.read(space) { orderedBubbles(chatThreadId).second }
    }

    override suspend fun loadChatBubblesPage(
        chatThreadId: String,
        beforeCursor: String?,
        limit: Int?
    ): ChatBubblePage {
        val space = store.active()
        if (!store.known(space)) return ChatBubblePage()
        return store.read(space) {
            val (thread, full) = orderedBubbles(chatThreadId)
            val defaultLimit = if (thread?.kind == ChatConversationKind.SUBSCRIPTION_DIGEST) 20 else 50
            val pageSize = (limit ?: defaultLimit).coerceIn(1, 200)
            val candidates = if (beforeCursor.isNullOrBlank()) full else {
                val cursorId = beforeCursor.substringAfter(':', beforeCursor)
                val idx = full.indexOfFirst { it.id == cursorId }
                if (idx >= 0) full.subList(0, idx) else {
                    val cursorTs = beforeCursor.substringBefore(':').toLongOrNull() ?: Long.MAX_VALUE
                    full.filter { it.sortEpochMs < cursorTs || (it.sortEpochMs == cursorTs && it.id < cursorId) }
                }
            }
            val items = candidates.takeLast(pageSize)
            val hasMore = candidates.size > items.size
            val liveAvailable = all<MailAccount>(ACCOUNT).any { acc ->
                val cfg = get<EndpointConfig>(META, endpointKey(acc.id)) ?: EndpointConfig(null, null)
                !cfg.blocksLiveTransport(acc.email)
            }
            ChatBubblePage(
                items = items,
                nextCursor = if (hasMore && items.isNotEmpty()) "${items.first().sortEpochMs}:${items.first().id}" else null,
                hasMoreLocal = hasMore,
                totalLocalCount = full.size,
                canBackfillRemote = liveAvailable && thread != null
            )
        }
    }

    override suspend fun backfillContactHistory(spaceId: String, chatThreadId: String): Int {
        if (!store.known(spaceId)) return 0
        val addresses = store.read(spaceId) {
            val thread = chats().firstOrNull { it.first.id == chatThreadId }?.first ?: return@read emptyList()
            (listOf(thread.primaryEmail) + thread.mergedAliases).distinct()
        }
        return if (addresses.isEmpty()) 0 else contactBackfiller(spaceId, addresses)
    }

    override fun observeContacts(spaceId: String) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) { all<ContactProfile>(CONTACT) }
    }

    override fun observeDuplicateCandidates(spaceId: String) = store.observe {
        if (!store.known(spaceId)) emptyList() else store.read(spaceId) { duplicates() }
    }

    override suspend fun sendChatReply(chatThreadId: String, fromAccountId: String, text: String): ChatBubbleMessage {
        require(text.isNotBlank() && text.length <= 50_000) { "回复内容无效" }
        val undo = settings.snapshot().undoSendWindowSeconds
        return store.activeWrite {
            val (thread, bubbles) = chats().firstOrNull { it.first.id == chatThreadId } ?: error("联系人会话不存在")
            require(thread.kind == ChatConversationKind.DIRECT) { "此会话请使用完整写信流程" }
            val account = get<MailAccount>(ACCOUNT, fromAccountId) ?: error("发件账户不存在")
            val original = bubbles.lastOrNull { !it.isOutgoing }?.let { get<MailMessage>(MESSAGE, it.id) }
            require(thread.mergedAliases.none { it.equals(account.email, true) } &&
                !thread.primaryEmail.equals(account.email, true)) { "不能把对话回复发送给自己" }
            val draft = ComposeDraft(UUID.randomUUID().toString(), space, fromAccountId,
                identityLocked = original != null, to = listOf(original?.senderEmail ?: thread.primaryEmail),
                subject = original?.subject?.let { if (it.startsWith("Re:", true)) it else "Re: $it" }.orEmpty(),
                body = text, replyToMessageId = original?.id)
            val job = with(compose) { enqueue(draft, undo) }
            ChatBubbleMessage(
                job.id, thread.id, account.displayName, true, text, queuedTag, "待发送",
                sortEpochMs = System.currentTimeMillis()
            ).also {
                put(CHAT_SEND, job.id, PendingChat(job.id, thread.id, it))
            }
        }
    }

    override suspend fun toggleVip(contactId: String) = update(contactId) { it.copy(isVip = !it.isVip) }
    override suspend fun toggleBlocked(contactId: String) = update(contactId) { it.copy(isBlocked = !it.isBlocked) }

    override suspend fun mergeDuplicateGroup(groupId: String): Boolean = store.activeWrite {
        val match = duplicates().firstOrNull { it.groupId == groupId } ?: return@activeWrite false
        val group = match.contactIds.mapNotNull { get<ContactProfile>(CONTACT, it) }
        if (group.isEmpty()) return@activeWrite false
        val merged = PeopleChatAggregator.merge(group, match.emails)
        put(CONTACT, merged.id, merged)
        group.drop(1).forEach { delete(CONTACT, it.id) }
        (group.flatMap { listOf(it.primaryEmail) + it.aliases } + match.emails)
            .map(PeopleChatAggregator::canonical).toSet().let { aliases ->
                messages(MailSearchQuery(spaceId = space)).filter { PeopleChatAggregator.canonical(it.senderEmail) in aliases }
                    .forEach { putMessage(it.copy(isVip = merged.isVip), reindex = false) }
            }
        delete(DUPLICATE, groupId)
        true
    }

    private suspend fun update(id: String, transform: (ContactProfile) -> ContactProfile) = store.activeWrite {
        val next = get<ContactProfile>(CONTACT, id)?.let(transform) ?: return@activeWrite
        put(CONTACT, id, next)
        val aliases = (listOf(next.primaryEmail) + next.aliases).map(PeopleChatAggregator::canonical).toSet()
        messages(MailSearchQuery(spaceId = space)).filter { PeopleChatAggregator.canonical(it.senderEmail) in aliases }
            .forEach { putMessage(it.copy(isVip = next.isVip), reindex = false) }
    }

    private suspend fun Records.duplicates() =
        PeopleChatAggregator.duplicates(all<ContactProfile>(CONTACT)) + all<DuplicateContactCandidate>(DUPLICATE)

    private suspend fun Records.chats(): List<Pair<PeopleChatThread, List<ChatBubbleMessage>>> {
        val presets = all<PeopleChatThread>(THREAD)
        val aggregated = PeopleChatAggregator.aggregate(messages(MailSearchQuery(spaceId = space)),
            all<ContactProfile>(CONTACT), presets)
        val queued = all<PendingChat>(CHAT_SEND).associateBy { it.id }
        val drafts = all<app.omnimail.core.data.service.PendingSend>(OUTBOX)
        val withSeed = aggregated + presets.filter { preset -> aggregated.none { it.first.id == preset.id } }
            .map { it to emptyList() }
        return withSeed.map { (thread, bubbles) ->
            thread to (bubbles + drafts.filter { queued[it.job.id]?.threadId == thread.id }
                .mapNotNull { task -> queued[task.job.id]?.bubble?.copy(timeLabel = when (task.job.state) {
                    OutboxJobState.SENT -> "已发送"
                    OutboxJobState.FAILED_RETRYABLE -> "发送失败"
                    else -> "待发送"
                }) })
        }
    }

    private suspend fun Records.orderedBubbles(chatThreadId: String): Pair<PeopleChatThread?, List<ChatBubbleMessage>> {
        val pair = chats().firstOrNull { it.first.id == chatThreadId }
        val mailBubbles = pair?.second.orEmpty()
        val presetBubbles = all<ChatBubbleMessage>(BUBBLE).filter { it.chatThreadId == chatThreadId }
            .mapIndexed { idx, b -> if (b.sortEpochMs == 0L) b.copy(sortEpochMs = (idx + 1).toLong()) else b }
        val combined = (presetBubbles + mailBubbles).distinctBy { it.id }
            .sortedWith(compareBy<ChatBubbleMessage> { it.sortEpochMs }.thenBy { it.id })
        return pair?.first to combined
    }

    private companion object { const val queuedTag = "对话回复" }
}

@kotlinx.serialization.Serializable
private data class PendingChat(val id: String, val threadId: String, val bubble: ChatBubbleMessage)

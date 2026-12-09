package app.omnimail.core.data.service

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.security.diskId
import java.util.Locale

object QuoteStripper {
    data class Result(val text: String, val removedHistory: Boolean)

    private val marker = Regex(
        """^\s*(?:on\s+.{1,400}\s+wrote:|(?:在\s*)?.{1,300}(?:写道|说道)[：:]|[- ]{2,}original message[- ]*|[- ]{2,}原始邮件[- ]*|[- ]{2,}forwarded message[- ]*)\s*$""",
        RegexOption.IGNORE_CASE
    )

    fun strip(body: String): Result {
        val result = mutableListOf<String>()
        var changed = false
        val lines = body.lineSequence().toList()
        for ((index, line) in lines.withIndex()) {
            val trimmed = line.trim()
            val folded = (trimmed.startsWith("On ", true) || trimmed.startsWith("在")) && (1..2).any { extra ->
                val end = index + extra + 1
                end <= lines.size && marker.matches(lines.subList(index, end).joinToString(" ") { it.trim() })
            }
            if (trimmed == "--" || marker.matches(line) || folded) {
                changed = true
                break
            }
            if (trimmed.startsWith('>') || trimmed.startsWith('＞')) changed = true else result += line
        }
        return Result(result.joinToString("\n").trim(), changed)
    }
}

object PeopleChatAggregator {
    fun canonical(email: String): String {
        val value = email.trim().lowercase(Locale.ROOT)
        return value.substringBefore('@').substringBefore('+') + "@" + value.substringAfter('@', "").trimEnd('.')
    }

    fun duplicates(contacts: List<ContactProfile>): List<DuplicateContactCandidate> {
        val remaining = contacts.sortedBy { it.id }.toMutableList()
        val groups = mutableListOf<DuplicateContactCandidate>()
        fun keys(contact: ContactProfile) = (listOf(contact.primaryEmail) + contact.aliases).map(::canonical)
        while (remaining.isNotEmpty()) {
            val group = mutableListOf(remaining.removeAt(0))
            val aliases = keys(group.first()).toMutableSet()
            while (true) {
                val matches = remaining.filter { it.spaceId == group.first().spaceId && keys(it).any(aliases::contains) }
                if (matches.isEmpty()) break
                remaining.removeAll(matches.toSet())
                group += matches
                matches.forEach { aliases += keys(it) }
            }
            if (group.size > 1) groups += DuplicateContactCandidate(
                "dup-${diskId(group.map { it.id }.sorted().joinToString("\u0000"))}", group.first().displayName,
                group.flatMap { listOf(it.primaryEmail) + it.aliases }.distinct(), "地址或 +alias 重复", group.map { it.id }
            )
        }
        return groups
    }

    fun merge(group: List<ContactProfile>, emails: List<String>): ContactProfile {
        require(group.isNotEmpty() && group.all { it.spaceId == group.first().spaceId }) { "无法跨空间合并联系人" }
        val first = group.first()
        return first.copy(aliases = (emails + group.flatMap { listOf(it.primaryEmail) + it.aliases })
            .distinct().filterNot { it.equals(first.primaryEmail, true) },
            isVip = group.any { it.isVip }, isBlocked = group.any { it.isBlocked },
            interactionCount = group.sumOf { it.interactionCount.toLong() }.coerceAtMost(Int.MAX_VALUE.toLong()).toInt())
    }

    internal fun aggregate(
        messages: List<MailMessage>, contacts: List<ContactProfile>, presets: List<PeopleChatThread>
    ): List<Pair<PeopleChatThread, List<ChatBubbleMessage>>> {
        val byAddress = contacts.flatMap { contact ->
            (listOf(contact.primaryEmail) + contact.aliases).map { canonical(it) to contact }
        }.toMap()
        val byPreset = presets.flatMap { thread ->
            (listOf(thread.primaryEmail) + thread.mergedAliases).map { canonical(it) to thread }
        }.toMap()
        val grouped = messages.filterNot { it.folder in setOf(SystemFolderKind.SPAM, SystemFolderKind.TRASH) }
            .mapNotNull { mail ->
                val address = if (mail.folder == SystemFolderKind.SENT) mail.recipients.firstOrNull()
                    else mail.senderEmail
                address?.let { mail to canonical(it) }
            }.groupBy { (mail, address) ->
                byPreset[address]?.id ?: "chat-${diskId("${mail.spaceId}\u0000${byAddress[address]?.id ?: address}")}"
            }
        return grouped.map { (id, items) ->
            val (recent, address) = items.maxBy { it.first.timestampEpochMs }
            val bubbles = items.sortedBy { it.first.timestampEpochMs }.map { (mail, _) ->
                val clean = QuoteStripper.strip(mail.bodyPlain)
                ChatBubbleMessage(mail.id, id, mail.senderName, mail.folder == SystemFolderKind.SENT,
                    clean.text, mail.subject, mail.timeLabel, clean.removedHistory,
                    mail.attachments.map { it.fileName }, sortEpochMs = mail.timestampEpochMs)
            }
            val contact = byAddress[address]
            val inferredKind = inferConversationKind(address, items.map { it.first })
            val thread = byPreset[address] ?: PeopleChatThread(id, recent.spaceId,
                contact?.displayName ?: if (recent.folder == SystemFolderKind.SENT) address else recent.senderName,
                contact?.primaryEmail ?: address, contact?.avatarText ?: recent.senderAvatarText,
                contact?.avatarHex ?: recent.senderAvatarHex, kind = inferredKind, lastMessagePreview = "", timeLabel = "")
            val lastBubble = bubbles.last()
            val singleLine = lastBubble.strippedText.lineSequence().firstOrNull { it.isNotBlank() }?.trim()
                .orEmpty().ifBlank { recent.subject }.take(100)
            val previewText = if (lastBubble.isOutgoing && !singleLine.startsWith("↑")) "↑ $singleLine" else singleLine
            thread.copy(lastMessagePreview = previewText, timeLabel = recent.timeLabel,
                unreadCount = items.count { it.first.isUnread }, isVip = contact?.isVip ?: recent.isVip,
                mergedAliases = (thread.mergedAliases + contact?.aliases.orEmpty()).distinct()) to bubbles
        }
    }

    private fun inferConversationKind(canonicalAddr: String, mails: List<MailMessage>): ChatConversationKind {
        val local = canonicalAddr.substringBefore('@')
        if (local in setOf("noreply", "no-reply", "notifications", "notify", "donotreply", "mailer-daemon") ||
            mails.all { it.folder == SystemFolderKind.NOTIFICATIONS_BOX }
        ) return ChatConversationKind.SUBSCRIPTION_DIGEST
        val participantCount = mails.flatMap { listOf(it.senderEmail) + it.recipients + it.cc }
            .map(::canonical).filter { '@' in it }.distinct().size
        return if (participantCount >= 3) ChatConversationKind.GROUP_DISCUSSION else ChatConversationKind.DIRECT
    }
}

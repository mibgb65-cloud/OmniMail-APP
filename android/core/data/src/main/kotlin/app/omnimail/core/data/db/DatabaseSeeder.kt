package app.omnimail.core.data.db

import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.seed.OmniDemoSeed
import app.omnimail.core.contract.seed.OmniExtendedDemoSeed
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.service.PendingSend

internal object DatabaseSeeder {
    suspend fun initialize(seed: Boolean, now: () -> Long, raw: suspend (String, suspend Records.() -> Unit) -> Unit) {
        var installDemo = false
        raw(CATALOG) {
            if (get<Boolean>(META, "initialized") == true) return@raw
            installDemo = seed && all<WorkspaceProfile>(WORKSPACE).isEmpty()
            if (!installDemo) put(META, "initialized", true)
        }
        if (!installDemo) return

        val sample = OmniExtendedDemoSeed
        val seededAt = now()
        for (profile in OmniDemoSeed.workspaces) raw(profile.id) {
            if (get<Boolean>(META, "demoInstalled") == true) return@raw
            OmniDemoSeed.accounts.filter { it.spaceId == space }.forEach { put(ACCOUNT, it.id, it) }
            OmniDemoSeed.messages.filter { it.spaceId == space }.forEach { putMessage(it) }
            sample.contacts.filter { it.spaceId == space }.forEach { put(CONTACT, it.id, it) }
            sample.agendaEvents.filter { it.spaceId == space }.forEach { put(EVENT, it.id, it) }
            sample.automationRules.filter { it.spaceId == space }.forEach { put(RULE, it.id, it) }
            if (space == OmniDemoSeed.DEFAULT_SPACE_ID) {
                sample.peopleThreads.forEach { put(THREAD, it.id, it) }
                sample.chatBubbles.forEach { put(BUBBLE, it.id, it) }
                sample.duplicateCandidates.forEach { put(DUPLICATE, it.groupId, it) }
                sample.subscriptions.forEach { put(SUBSCRIPTION, it.id, it) }
                sample.agentMailEndpoints.forEach { put(AGENT, it.id, it) }
                sample.outboxJobs.forEach {
                    val due = when (it.state) {
                        OutboxJobState.SCHEDULED -> seededAt + 86_400_000
                        else -> seededAt + it.undoRemainingSeconds * 1000L
                    }
                    put(OUTBOX, it.id, PendingSend(it, null, due, demo = true))
                }
            }
            put(META, "demoInstalled", true)
        }
        // 最后发布目录；中断时只会重跑尚未写完的空间，不会部分展示。
        raw(CATALOG) {
            OmniDemoSeed.workspaces.forEach { put(WORKSPACE, it.id, it) }
            put(META, "active", OmniDemoSeed.DEFAULT_SPACE_ID)
            put(META, "initialized", true)
        }
    }
}

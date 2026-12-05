package app.omnimail.core.data.service

import app.omnimail.core.contract.model.*
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.privacy.OtpExtractor
import app.omnimail.core.data.protocol.BackfillCheckpoint
import app.omnimail.core.data.protocol.endpoints
import app.omnimail.core.data.repository.EndpointConfig
import app.omnimail.core.data.repository.SettingsDataRepository
import app.omnimail.core.data.repository.endpointKey
import java.io.IOException
import java.util.concurrent.ConcurrentHashMap
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.yield

/**
 * 后台低优先级全量历史分段回填与联系人定向补齐协调器（跨重启断点续传，全程静默入库不弹通知）。
 */
internal class HistoryBackfillCoordinator(
    private val store: RecordStore,
    private val settings: SettingsDataRepository,
    private val resolveSecret: suspend (MailAccount) -> String?,
    private val transport: BackfillTransport = LiveBackfillTransport(),
    private val bgScope: CoroutineScope? = null,
    private val interChunkDelayMs: Long = 120L,
    private val resolveRoute: suspend (String, String) -> ResolvedNetworkRoute = { _, _ -> ResolvedNetworkRoute.ForceDirect }
) {
    private val activeJobs = ConcurrentHashMap<String, Job>()

    fun observeProgress(spaceId: String): Flow<HistoryBackfillProgress> = store.observe {
        if (!store.known(spaceId)) HistoryBackfillProgress(spaceId)
        else store.read(spaceId) { get<HistoryBackfillProgress>(META, PROGRESS_KEY) ?: HistoryBackfillProgress(spaceId) }
    }

    suspend fun startOrResume(spaceId: String, accountId: String? = null) {
        if (!store.known(spaceId)) return
        store.write(spaceId) { put(META, PAUSED_KEY, false) }
        if (bgScope != null) {
            if (activeJobs[spaceId]?.isActive == true) return
            activeJobs[spaceId] = bgScope.launch(Dispatchers.IO) { runLoop(spaceId, accountId) }
        } else runLoop(spaceId, accountId)
    }

    suspend fun setPaused(spaceId: String, paused: Boolean) {
        if (!store.known(spaceId)) return
        if (paused) {
            activeJobs.remove(spaceId)?.cancel()
            store.write(spaceId) {
                put(META, PAUSED_KEY, true)
                val cur = get<HistoryBackfillProgress>(META, PROGRESS_KEY) ?: HistoryBackfillProgress(spaceId)
                put(META, PROGRESS_KEY, cur.copy(state = HistoryBackfillRunState.PAUSED, statusSummary = "历史分段回填已暂停（保留本地断点）"))
            }
        } else startOrResume(spaceId, null)
    }

    suspend fun runLoop(spaceId: String, filterAccountId: String? = null) = withContext(Dispatchers.IO) {
        val snap = settings.snapshot()
        if (snap.offlineModeSimulated) return@withContext
        val accounts = store.read(spaceId) { all<MailAccount>(ACCOUNT).filter { filterAccountId == null || it.id == filterAccountId } }
        val liveTargets = accounts.mapNotNull { acc ->
            val cfg = store.read(spaceId) { get<EndpointConfig>(META, endpointKey(acc.id)) ?: EndpointConfig(null, null) }
            if (cfg.blocksLiveTransport(acc.email)) null else acc to cfg
        }
        if (liveTargets.isEmpty()) {
            saveProgress(HistoryBackfillProgress(spaceId, HistoryBackfillRunState.COMPLETED, statusSummary = "当前无待回填的在线邮箱账户"))
            return@withContext
        }
        var completedAccs = 0; var totalFetched = 0; var totalDiscovered = 0
        for ((acc, cfg) in liveTargets) {
            if (isPaused(spaceId)) return@withContext
            val secret = resolveSecret(acc) ?: continue
            val endpoint = runCatching { endpoints(acc.email, acc.provider, cfg.imapOverride, cfg.smtpOverride) }.getOrNull() ?: continue
            try {
                val route = resolveRoute(spaceId, acc.id)
                val folders = buildList {
                    add("INBOX" to SystemFolderKind.INBOX)
                    if (snap.backfillIncludeSpamTrash) addAll(transport.listSpamTrashFolders(acc, endpoint, secret, route))
                }
                for ((boxName, folderKind) in folders) {
                    val ckptKey = checkpointKey(acc.id, folderKind)
                    var ckpt = store.read(spaceId) { get<BackfillCheckpoint>(META, ckptKey) } ?: BackfillCheckpoint(windowDays = snap.syncWindowDays)
                    if (ckpt.completed && ckpt.windowDays == snap.syncWindowDays) {
                        totalFetched += ckpt.fetchedSoFar; totalDiscovered += ckpt.totalEstimated; continue
                    }
                    while (!isPaused(spaceId)) {
                        val res = transport.fetchFolderChunk(acc, endpoint, secret, ckpt, snap.syncWindowDays, boxName, folderKind, route)
                        ingestSilently(spaceId, acc.id, res.messages)
                        val sameRun = ckpt.uidValidity == res.nextCheckpoint.uidValidity && ckpt.windowDays == snap.syncWindowDays
                        val prevFetched = if (sameRun) ckpt.fetchedSoFar else 0
                        val prevEst = if (sameRun && prevFetched > 0) ckpt.totalEstimated else 0
                        ckpt = res.nextCheckpoint
                        totalFetched += (ckpt.fetchedSoFar - prevFetched).coerceAtLeast(0)
                        totalDiscovered += (ckpt.totalEstimated - prevEst)
                        val prog = HistoryBackfillProgress(
                            spaceId, HistoryBackfillRunState.RUNNING, acc.email, completedAccs, liveTargets.size,
                            totalFetched, totalDiscovered.coerceAtLeast(totalFetched),
                            "正在静默回填 ${acc.displayName} · 已扫描 $totalFetched / ${totalDiscovered.coerceAtLeast(totalFetched)} 封"
                        )
                        store.write(spaceId) { put(META, ckptKey, ckpt); put(META, PROGRESS_KEY, prog) }
                        if (ckpt.completed) break
                        yield()
                        if (interChunkDelayMs > 0) delay(interChunkDelayMs)
                    }
                }
                completedAccs++
            } catch (c: CancellationException) {
                throw c
            } catch (_: IOException) {
                saveProgress(HistoryBackfillProgress(spaceId, HistoryBackfillRunState.ERROR, acc.email, completedAccs, liveTargets.size, totalFetched, totalDiscovered, "回填连接中断，已保存断点可随时继续"))
                return@withContext
            }
        }
        if (!isPaused(spaceId)) {
            val winLabel = formatSyncWindowLabel(snap.syncWindowDays)
            saveProgress(HistoryBackfillProgress(spaceId, HistoryBackfillRunState.COMPLETED, "", completedAccs, liveTargets.size, totalFetched, totalDiscovered.coerceAtLeast(totalFetched), "已完成（$winLabel）静默回填 · 共扫描 $totalFetched 封"))
        }
    }

    suspend fun backfillContact(spaceId: String, addresses: List<String>): Int = withContext(Dispatchers.IO) {
        if (!store.known(spaceId) || settings.snapshot().offlineModeSimulated) return@withContext 0
        val (accounts, existingIds) = store.read(spaceId) {
            all<MailAccount>(ACCOUNT) to access.records(MESSAGE, null).map { it.id }.toSet()
        }
        var added = 0
        for (acc in accounts) {
            val cfg = store.read(spaceId) { get<EndpointConfig>(META, endpointKey(acc.id)) ?: EndpointConfig(null, null) }
            if (cfg.blocksLiveTransport(acc.email)) continue
            val secret = resolveSecret(acc) ?: continue
            val endpoint = runCatching { endpoints(acc.email, acc.provider, cfg.imapOverride, cfg.smtpOverride) }.getOrNull() ?: continue
            val pulled = runCatching {
                val route = resolveRoute(spaceId, acc.id)
                transport.fetchContactMessages(acc, endpoint, secret, addresses, existingIds, route)
            }.getOrDefault(emptyList())
            added += ingestSilently(spaceId, acc.id, pulled)
        }
        added
    }

    private suspend fun ingestSilently(spaceId: String, accountId: String, messages: List<MailMessage>): Int {
        if (messages.isEmpty()) return 0
        return store.write(spaceId) {
            if (get<MailAccount>(ACCOUNT, accountId) == null) return@write 0
            val rules = all<AutomationRule>(RULE).filter { it.enabled }.sortedBy { it.priority }
            val contacts = all<ContactProfile>(CONTACT).filter { it.isVip || it.isBlocked }.flatMap { c ->
                (listOf(c.primaryEmail) + c.aliases).map { PeopleChatAggregator.canonical(it) to c }
            }.toMap()
            messages.count { message ->
                if (get<MailMessage>(MESSAGE, message.id) != null) false else {
                    val contact = contacts[PeopleChatAggregator.canonical(message.senderEmail)]
                    val next = message.copy(
                        isVip = contact?.isVip == true,
                        folder = if (contact?.isBlocked == true) SystemFolderKind.SPAM else message.folder,
                        otpSignal = OtpExtractor.extract(message)
                    )
                    val routed = if (next.folder in setOf(SystemFolderKind.SPAM, SystemFolderKind.TRASH)) next
                    else rules.fold(next) { mail, rule -> LocalAutomation.apply(rule.id, mail) }
                    putMessage(routed)
                    true
                }
            }
        }
    }

    private suspend fun isPaused(spaceId: String): Boolean = store.read(spaceId) { get<Boolean>(META, PAUSED_KEY) == true }
    private suspend fun saveProgress(prog: HistoryBackfillProgress) = store.write(prog.spaceId) { put(META, PROGRESS_KEY, prog) }

    internal companion object {
        const val PAUSED_KEY = "backfill:paused"
        const val PROGRESS_KEY = "backfill:progress"
        fun checkpointKey(accountId: String, folder: SystemFolderKind) = "backfill:ckpt:$accountId:${folder.name}"
    }
}

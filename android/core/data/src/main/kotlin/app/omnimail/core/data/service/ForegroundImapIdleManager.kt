package app.omnimail.core.data.service

import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.data.db.RecordKind.ACCOUNT
import app.omnimail.core.data.db.RecordKind.META
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.IdleCycleOutcome
import app.omnimail.core.data.protocol.ImapIdleSession
import app.omnimail.core.data.protocol.MailEndpoints
import app.omnimail.core.data.protocol.ProbeAuthRejected
import app.omnimail.core.data.protocol.endpoints
import app.omnimail.core.data.repository.EndpointConfig
import app.omnimail.core.data.repository.SettingsDataRepository
import app.omnimail.core.data.repository.endpointKey
import java.io.IOException
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicBoolean
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged

internal fun interface IdleTransport {
    fun listenOnce(
        endpoint: MailEndpoints,
        account: MailAccount,
        secret: String,
        route: ResolvedNetworkRoute,
        registerAbort: (() -> Unit) -> Unit
    ): IdleCycleOutcome
}

/**
 * 前台活跃邮箱轻量 IMAP IDLE 实时推送调度器：
 * - 仅在前台（`ON_START`..`ON_STOP`）且非模拟离线时驻留（最多并发保活 3 个主收件箱）；
 * - 退后台立即发送 `DONE` 关闭连接，零后台唤醒锁，平滑交接给 `WorkManager` 周期增量同步；
 * - 严格遵守账户三态代理与指数退避（5s → 15s → 45s → 120s）。
 */
internal class ForegroundImapIdleManager(
    private val store: RecordStore,
    private val settings: SettingsDataRepository,
    private val resolveSecret: suspend (MailAccount) -> String?,
    private val resolveRoute: suspend (String, String) -> ResolvedNetworkRoute,
    private val onMailArrivedSync: suspend (String, String) -> Unit,
    private val scope: CoroutineScope,
    private val transport: IdleTransport = IdleTransport { ep, acc, sec, rt, abort ->
        ImapIdleSession().listenOnce(ep, acc, sec, rt, registerAbortHandle = abort)
    },
    private val backoffScheduleMs: List<Long> = listOf(5_000L, 15_000L, 45_000L, 120_000L)
) {
    private val foregroundFlow = MutableStateFlow(false)
    private val workers = ConcurrentHashMap<String, WorkerEntry>()
    private val unsupportedAccounts = ConcurrentHashMap.newKeySet<String>()
    private var supervisorJob: Job? = null

    private class AbortBox(@Volatile var fn: () -> Unit = {})
    private class WorkerEntry(val job: Job, val abort: AbortBox)

    val activeIdleAccountCount: Int get() = workers.count { it.value.job.isActive }

    fun startWatching() {
        if (supervisorJob?.isActive == true) return
        supervisorJob = scope.launch(Dispatchers.IO) {
            combine(
                foregroundFlow,
                store.observe { store.active() },
                settings.observeSettings(),
                store.observe {
                    val s = store.active()
                    if (!store.known(s)) emptyList() else store.read(s) { all<MailAccount>(ACCOUNT) }
                }
            ) { fg, space, snap, accounts ->
                if (!fg || snap.offlineModeSimulated || !store.known(space)) emptyList()
                else selectEligibleAccounts(space, accounts)
            }.distinctUntilChanged().collect { eligible ->
                reconcileWorkers(eligible)
            }
        }
    }

    fun setForegroundActive(active: Boolean) {
        foregroundFlow.value = active
        if (!active) stopAllWorkers()
    }

    fun stopAllWorkers() {
        val snapshot = workers.keys.toList()
        for (id in snapshot) {
            workers.remove(id)?.let { entry ->
                runCatching { entry.abort.fn() }
                entry.job.cancel()
            }
        }
    }

    private suspend fun selectEligibleAccounts(spaceId: String, accounts: List<MailAccount>): List<MailAccount> =
        accounts.filter { acc ->
            acc.id !in unsupportedAccounts &&
                acc.syncState != SyncHealthState.AUTH_EXPIRED &&
                store.read(spaceId) {
                    val cfg = get<EndpointConfig>(META, endpointKey(acc.id)) ?: EndpointConfig(null, null)
                    !cfg.blocksLiveTransport(acc.email) &&
                        runCatching { endpoints(acc.email, acc.provider, cfg.imapOverride, cfg.smtpOverride).jmapUrl == null }.getOrDefault(false)
                }
        }.take(MAX_CONCURRENT_IDLE)

    private fun reconcileWorkers(eligible: List<MailAccount>) {
        val wantedIds = eligible.map { it.id }.toSet()
        workers.keys.filter { it !in wantedIds }.forEach { staleId ->
            workers.remove(staleId)?.let {
                runCatching { it.abort.fn() }
                it.job.cancel()
            }
        }
        eligible.forEach { acc ->
            if (workers[acc.id]?.job?.isActive == true) return@forEach
            val abortBox = AbortBox()
            val job = scope.launch(Dispatchers.IO) { runAccountLoop(acc) { abortBox.fn = it } }
            workers[acc.id] = WorkerEntry(job, abortBox)
        }
    }

    private suspend fun CoroutineScope.runAccountLoop(account: MailAccount, onRegisterAbort: ((() -> Unit) -> Unit)) {
        var failures = 0
        while (isActive && foregroundFlow.value) {
            val cfg = store.read(account.spaceId) { get<EndpointConfig>(META, endpointKey(account.id)) ?: EndpointConfig(null, null) }
            val secret = runCatching { resolveSecret(account) }.getOrNull() ?: break
            val ep = runCatching { endpoints(account.email, account.provider, cfg.imapOverride, cfg.smtpOverride) }.getOrNull() ?: break
            try {
                val route = resolveRoute(account.spaceId, account.id)
                val aborted = AtomicBoolean(false)
                val outcome = transport.listenOnce(ep, account, secret, route) { closer ->
                    onRegisterAbort { if (aborted.compareAndSet(false, true)) closer() }
                }
                when (outcome) {
                    IdleCycleOutcome.NEW_MAIL_ARRIVED -> {
                        failures = 0
                        delay(300L)
                        runCatching { onMailArrivedSync(account.spaceId, account.id) }
                    }
                    IdleCycleOutcome.KEEPALIVE_RENEW -> failures = 0
                    IdleCycleOutcome.UNSUPPORTED -> { unsupportedAccounts += account.id; break }
                    IdleCycleOutcome.SERVER_BYE -> {
                        val waitMs = backoffScheduleMs.getOrElse(failures.coerceAtMost(backoffScheduleMs.lastIndex)) { 60_000L }
                        failures++
                        delay(waitMs)
                    }
                }
            } catch (c: CancellationException) {
                throw c
            } catch (_: ProbeAuthRejected) {
                unsupportedAccounts += account.id
                break
            } catch (_: IOException) {
                if (!isActive || !foregroundFlow.value) break
                val waitMs = backoffScheduleMs.getOrElse(failures.coerceAtMost(backoffScheduleMs.lastIndex)) { 120_000L }
                failures++
                delay(waitMs)
            }
        }
    }

    companion object {
        private const val MAX_CONCURRENT_IDLE = 3
    }
}

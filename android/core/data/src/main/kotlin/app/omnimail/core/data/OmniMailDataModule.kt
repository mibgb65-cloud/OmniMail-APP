package app.omnimail.core.data

import android.content.Context
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.emptyPreferences
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.data.db.CATALOG
import app.omnimail.core.data.db.OmniMailDatabase
import app.omnimail.core.data.db.PrivateSearchIndex
import app.omnimail.core.data.db.RecordKind.WORKSPACE
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.db.RoomDataEngine
import app.omnimail.core.data.db.searchKey
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.KeylessTranslationClient
import app.omnimail.core.data.network.OAuthPkceAndHttpsClient
import app.omnimail.core.data.network.OpenAiGatewayClient
import app.omnimail.core.data.network.ProxyRouteResolver
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.repository.*
import app.omnimail.core.data.security.AndroidKeystoreCredentialVault
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.RowCipher
import app.omnimail.core.data.security.envelopeKey
import app.omnimail.core.data.security.legacyKeystoreDecrypt
import app.omnimail.core.data.service.AttachmentBlobStorage
import app.omnimail.core.data.service.BackfillTransport
import app.omnimail.core.data.service.EncryptedFileAttachmentStore
import app.omnimail.core.data.service.HistoryBackfillCoordinator
import app.omnimail.core.data.service.InMemoryAttachmentStore
import app.omnimail.core.data.service.InboundAttachmentService
import app.omnimail.core.data.service.LiveBackfillTransport
import app.omnimail.core.data.service.OmniMailSyncWorker
import app.omnimail.core.data.service.OutboxDispatcher
import java.io.File
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

fun interface SyncIngestionListener {
    suspend fun onNewInboxMessages(
        spaceId: String,
        workspace: WorkspaceProfile?,
        settings: AppSettingsSnapshot,
        messages: List<MailMessage>
    )
}

object OmniMailDataModule {
    private var bundle: OmniMailRepositoryBundle? = null
    @Volatile private var ingestionListener: SyncIngestionListener? = null

    fun setSyncIngestionListener(listener: SyncIngestionListener?) {
        ingestionListener = listener
    }

    internal suspend fun notifyIngested(
        spaceId: String,
        workspace: WorkspaceProfile?,
        settings: AppSettingsSnapshot,
        messages: List<MailMessage>
    ) {
        ingestionListener?.onNewInboxMessages(spaceId, workspace, settings, messages)
    }

    /** 本进程只打开一个目录与一组数据库；是否种子化由首次创建决定。 */
    @Synchronized
    fun createRepositoryBundle(context: Context, seedDemoDataIfEmpty: Boolean = true): OmniMailRepositoryBundle {
        bundle?.let { return it }
        val app = context.applicationContext
        val errorGuard = CoroutineExceptionHandler { _, _ -> }
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO + errorGuard)
        val engine = RoomDataEngine { OmniMailDatabase.open(app, it) }
        val dek by lazy { envelopeKey(app, "omnimail.cache.dek.v1", "AES") }
        val ftsKey by lazy { runCatching { searchKey() }.getOrElse { envelopeKey(app, "omnimail.search.dek.v1", "HmacSHA256") } }
        val rowCipher = RowCipher({ dek }, { scopeStr, raw -> legacyKeystoreDecrypt("omnimail.cache.v1", scopeStr, raw) })
        val attachmentStore = EncryptedFileAttachmentStore(File(app.noBackupFilesDir, "attachments"), rowCipher)
        val store = RecordStore(engine, rowCipher, PrivateSearchIndex { ftsKey }, seedDemoDataIfEmpty, ioContext = Dispatchers.IO)
        val vault = AndroidKeystoreCredentialVault(app)
        val prefs = PreferenceDataStoreFactory.create(
            corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
            scope = scope
        ) { File(app.noBackupFilesDir, "omnimail.preferences_pb") }
        val backend = DataRepositories(
            store, PreferencesSettings(prefs), vault, ConnectionProbeService(),
            attachmentStore = attachmentStore, bgScope = scope
        )

        scope.launch {
            backend.settingsSecurity.observeSettings()
                .map { it.backgroundSyncMinutes }
                .distinctUntilChanged()
                .collect { minutes -> OmniMailSyncWorker.applySchedule(app, minutes) }
        }
        scope.launch {
            var firstEmit = true
            backend.settingsSecurity.observeSettings()
                .map { it.syncWindowDays to it.backfillIncludeSpamTrash }
                .distinctUntilChanged()
                .collect {
                    if (firstEmit) { firstEmit = false; return@collect }
                    val active = store.active()
                    if (store.known(active)) backend.mail.startHistoryBackfill(active, null)
                }
        }
        scope.launch {
            val recovered = mutableSetOf<String>()
            var lastSyncTick = 0L
            while (isActive) {
                try {
                    val active = store.active()
                    val snap = backend.settingsSecurity.snapshot()
                    if (store.known(active)) {
                        if (active !in recovered) {
                            backend.dispatcher.recover(active)
                            recovered += active
                        }
                        backend.dispatcher.dispatchDue(active, offline = snap.offlineModeSimulated)
                        val nowMs = System.currentTimeMillis()
                        if (!snap.offlineModeSimulated && nowMs - lastSyncTick >= 180_000L) {
                            lastSyncTick = nowMs
                            backend.mail.refreshSync(active, null)
                        }
                    }
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (_: Throwable) {
                }
                delay(1_500)
            }
        }
        return backend.also { bundle = it }
    }
}

internal class DataRepositories(
    store: RecordStore,
    settings: SettingsStorage,
    vault: CredentialVault,
    probe: ConnectionProbeService,
    now: () -> Long = System::currentTimeMillis,
    attachmentStore: AttachmentBlobStorage = InMemoryAttachmentStore(),
    bgScope: CoroutineScope? = null,
    backfillTransport: BackfillTransport = LiveBackfillTransport()
) : OmniMailRepositoryBundle {
    constructor(
        store: RecordStore,
        settings: SettingsStorage,
        vault: CredentialVault,
        probe: ConnectionProbeService,
        now: () -> Long
    ) : this(store, settings, vault, probe, now, InMemoryAttachmentStore())
    private val identity = ReplyIdentity()
    private val network = HttpClientFactory.publicGateway()
    private val oauth = OAuthPkceAndHttpsClient(network)
    override val settingsSecurity = SettingsDataRepository(store, settings, vault, identity, attachmentStore)
    internal val routeResolver = ProxyRouteResolver(store, vault, settingsSecurity)
    private val channels = MailChannels(store, vault, attachmentStore, oauth, routeResolver::resolveForAccount) { space, newMessages ->
        val ws = store.read(CATALOG) { get<WorkspaceProfile>(WORKSPACE, space) }
        OmniMailDataModule.notifyIngested(space, ws, settingsSecurity.snapshot(), newMessages)
    }
    private val inboundAttachments = InboundAttachmentService(
        store, attachmentStore, channels::resolveActiveSecret, resolveRoute = routeResolver::resolveForAccount
    )
    internal val backfillCoordinator = HistoryBackfillCoordinator(
        store, settingsSecurity, channels::resolveActiveSecret, backfillTransport, bgScope,
        resolveRoute = routeResolver::resolveForAccount
    )
    override val workspaceAccounts = WorkspaceRepository(store, vault, probe, identity, settingsSecurity, oauth, routeResolver) { space, accountId ->
        val syncDays = settingsSecurity.snapshot().syncWindowDays
        if (bgScope != null) bgScope.launch { channels.refresh(space, accountId, syncDays) }
        else channels.refresh(space, accountId, syncDays)
    }
    override val mail = MailDataRepository(
        store, settingsSecurity, identity, inboundAttachments, backfillCoordinator, routeResolver::resolveForAccount
    ) { space, account ->
        channels.refresh(space, account, settingsSecurity.snapshot().syncWindowDays)
    }
    override val composeOutbox = ComposeOutboxDataRepository(store, settingsSecurity, identity, now, attachmentStore)
    override val peopleContacts = PeopleDataRepository(store, composeOutbox, settingsSecurity, backfillCoordinator::backfillContact)
    override val calendarRules = CalendarDataRepository(store)
    override val aiAssistant = AiDataRepository(store, vault, settingsSecurity,
        OpenAiGatewayClient(network), KeylessTranslationClient(network))
    val dispatcher = OutboxDispatcher(store, channels, now)
}

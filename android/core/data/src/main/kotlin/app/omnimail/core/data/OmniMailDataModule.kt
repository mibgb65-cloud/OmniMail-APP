package app.omnimail.core.data

import android.content.Context
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.emptyPreferences
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.data.db.OmniMailDatabase
import app.omnimail.core.data.db.PrivateSearchIndex
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.db.RoomDataEngine
import app.omnimail.core.data.db.searchKey
import app.omnimail.core.data.network.HttpClientFactory
import app.omnimail.core.data.network.KeylessTranslationClient
import app.omnimail.core.data.network.OpenAiGatewayClient
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.repository.*
import app.omnimail.core.data.security.AndroidKeystoreCredentialVault
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.RowCipher
import app.omnimail.core.data.security.envelopeKey
import app.omnimail.core.data.security.legacyKeystoreDecrypt
import app.omnimail.core.data.service.OutboxDispatcher
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineExceptionHandler
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import java.io.File

object OmniMailDataModule {
    private var bundle: OmniMailRepositoryBundle? = null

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
        val store = RecordStore(engine, rowCipher, PrivateSearchIndex { ftsKey }, seedDemoDataIfEmpty, ioContext = Dispatchers.IO)
        val vault = AndroidKeystoreCredentialVault(app)
        val prefs = PreferenceDataStoreFactory.create(
            corruptionHandler = ReplaceFileCorruptionHandler { emptyPreferences() },
            scope = scope
        ) { File(app.noBackupFilesDir, "omnimail.preferences_pb") }
        val backend = DataRepositories(store, PreferencesSettings(prefs), vault, ConnectionProbeService())
        scope.launch {
            val recovered = mutableSetOf<String>()
            while (isActive) {
                try {
                    val active = store.active()
                    if (store.known(active)) {
                        if (active !in recovered) {
                            backend.dispatcher.recover(active)
                            recovered += active
                        }
                        backend.dispatcher.dispatchDue(active, offline = backend.settingsSecurity.snapshot().offlineModeSimulated)
                    }
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (_: Throwable) {
                    // 隔离后台派发瞬态异常，防止单次 I/O 或硬件密钥抖动导致宿主闪退
                }
                delay(1_500)
            }
        }
        return backend.also { bundle = it }
    }
}

internal class DataRepositories(
    store: RecordStore, settings: SettingsStorage, vault: CredentialVault,
    probe: ConnectionProbeService, now: () -> Long = System::currentTimeMillis
) : OmniMailRepositoryBundle {
    private val identity = ReplyIdentity()
    private val network = HttpClientFactory.publicGateway()
    private val channels = MailChannels(store, vault)
    override val settingsSecurity = SettingsDataRepository(store, settings, vault, identity)
    override val workspaceAccounts = WorkspaceRepository(store, vault, probe, identity, settingsSecurity)
    override val mail = MailDataRepository(store, settingsSecurity, identity) { space, account ->
        channels.refresh(space, account, settingsSecurity.snapshot().syncWindowDays)
    }
    override val composeOutbox = ComposeOutboxDataRepository(store, settingsSecurity, identity, now)
    override val peopleContacts = PeopleDataRepository(store, composeOutbox, settingsSecurity)
    override val calendarRules = CalendarDataRepository(store)
    override val aiAssistant = AiDataRepository(store, vault, settingsSecurity,
        OpenAiGatewayClient(network), KeylessTranslationClient(network))
    val dispatcher = OutboxDispatcher(store, channels, now)
}

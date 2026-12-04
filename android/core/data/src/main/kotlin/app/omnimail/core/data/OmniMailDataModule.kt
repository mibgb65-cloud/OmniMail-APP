package app.omnimail.core.data

import android.content.Context
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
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
import app.omnimail.core.data.security.androidKey
import app.omnimail.core.data.service.OutboxDispatcher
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
        val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
        val engine = RoomDataEngine { OmniMailDatabase.open(app, it) }
        val key by lazy { androidKey("omnimail.cache.v1") }
        val ftsKey by lazy { searchKey() }
        val store = RecordStore(engine, RowCipher { key }, PrivateSearchIndex { ftsKey }, seedDemoDataIfEmpty)
        val vault = AndroidKeystoreCredentialVault(app)
        val prefs = PreferenceDataStoreFactory.create(scope = scope) {
            File(app.noBackupFilesDir, "omnimail.preferences_pb")
        }
        val backend = DataRepositories(store, PreferencesSettings(prefs), vault, ConnectionProbeService())
        scope.launch {
            val recovered = mutableSetOf<String>()
            while (isActive) {
                val active = store.active()
                if (store.known(active)) {
                    if (active !in recovered) {
                        backend.dispatcher.recover(active)
                        recovered += active
                    }
                    backend.dispatcher.dispatchDue(active, offline = backend.settingsSecurity.snapshot().offlineModeSimulated)
                }
                // 进程关闭后任务仍保留，下次启动恢复；不承诺后台定时精度。
                delay(1_000)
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

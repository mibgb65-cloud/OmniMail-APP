package app.omnimail.core.data

import android.content.Context
import androidx.datastore.core.handlers.ReplaceFileCorruptionHandler
import androidx.datastore.preferences.core.PreferenceDataStoreFactory
import androidx.datastore.preferences.core.emptyPreferences
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.data.db.OmniMailDatabase
import app.omnimail.core.data.db.PrivateSearchIndex
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.db.RoomDataEngine
import app.omnimail.core.data.db.searchKey
import app.omnimail.core.data.protocol.ConnectionProbeService
import app.omnimail.core.data.repository.PreferencesSettings
import app.omnimail.core.data.security.AndroidKeystoreCredentialVault
import app.omnimail.core.data.security.RowCipher
import app.omnimail.core.data.security.envelopeKey
import app.omnimail.core.data.security.legacyKeystoreDecrypt
import app.omnimail.core.data.service.EncryptedFileAttachmentStore
import app.omnimail.core.data.service.OmniMailSyncWorker
import java.io.File
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map

fun interface SyncIngestionListener {
    suspend fun onNewInboxMessages(
        spaceId: String,
        workspace: WorkspaceProfile?,
        settings: AppSettingsSnapshot,
        messages: List<MailMessage>
    )
}

object OmniMailDataModule {
    private var bundle: DataRepositories? = null
    @Volatile private var foregroundDesired: Boolean = false
    @Volatile private var ingestionListener: SyncIngestionListener? = null

    fun setSyncIngestionListener(listener: SyncIngestionListener?) {
        ingestionListener = listener
    }

    fun setForegroundActive(active: Boolean) {
        foregroundDesired = active
        bundle?.mail?.setForegroundPushActive(active)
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
        backend.mail.setForegroundPushActive(foregroundDesired)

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
                        if (foregroundDesired && !snap.offlineModeSimulated && nowMs - lastSyncTick >= 180_000L) {
                            lastSyncTick = nowMs
                            backend.mail.refreshSync(active, null)
                        }
                    }
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (_: Throwable) {
                }
                delay(if (foregroundDesired) 1_500L else 10_000L)
            }
        }
        return backend.also { bundle = it }
    }
}

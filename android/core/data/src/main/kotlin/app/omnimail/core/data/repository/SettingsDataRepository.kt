package app.omnimail.core.data.repository

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailSearchQuery
import app.omnimail.core.contract.model.SyncHealthState
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.model.WorkspaceProfile
import app.omnimail.core.contract.repository.SettingsSecurityRepository
import app.omnimail.core.data.db.CATALOG
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.accountProxyPasswordKey
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json

internal interface SettingsStorage {
    val values: Flow<AppSettingsSnapshot>
    suspend fun update(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot)
}

internal class PreferencesSettings(private val data: DataStore<Preferences>) : SettingsStorage {
    private val settings = stringPreferencesKey("settings_v1")
    override val values = data.data.map { decode(it[settings]) }

    override suspend fun update(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot) {
        data.edit { it[settings] = Json.encodeToString(AppSettingsSnapshot.serializer(), transform(decode(it[settings]))) }
    }

    private fun decode(value: String?) =
        value?.let { Json.decodeFromString(AppSettingsSnapshot.serializer(), it) } ?: AppSettingsSnapshot()
}

internal class SettingsDataRepository(
    private val store: RecordStore, private val storage: SettingsStorage,
    private val vault: CredentialVault, private val identity: ReplyIdentity,
    private val attachmentStore: app.omnimail.core.data.service.AttachmentBlobStorage? = null
) : SettingsSecurityRepository {
    override fun observeSettings() = storage.values
    suspend fun snapshot() = storage.values.first()
    override suspend fun updateThemeMode(mode: ThemeMode) = updateSettings { it.copy(themeMode = mode) }

    override suspend fun updateSettings(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot) {
        storage.update { old ->
            transform(old).also { next ->
                require(next.undoSendWindowSeconds in 0..120 && next.syncWindowDays in 0..3660 &&
                    next.backgroundSyncMinutes in setOf(0, 15, 30, 60) &&
                    next.mailSignature.length <= 240 &&
                    next.mailSignature.none { it.code < 32 && it != '\n' && it != '\r' && it != '\t' } &&
                    listOf(next.swipeLeftActionLabel, next.swipeRightActionLabel, next.aiGatewayProvider,
                        next.translationEngineLabel).all { it.length <= 120 && it.none(Char::isISOControl) }) {
                    "设置超出允许范围"
                }
            }
        }
        identity.clear()
    }

    override suspend fun putEncryptedSecret(key: String, plainValue: String) = withContext(Dispatchers.IO) {
        val space = store.active()
        require(store.known(space)) { "请先选择工作空间" }
        val slot = userSlot(key)
        if (plainValue.isEmpty()) {
            vault.remove(space, slot)
            return@withContext
        }
        when (key) {
            "ai.baseUrl", "translation.url" -> InputBoundaryValidator.httpsEndpoint(plainValue)
            "ai.model" -> require(plainValue.matches(Regex("[A-Za-z0-9._:/-]{1,128}"))) { "AI 模型无效" }
            "oauth.google.clientId", "oauth.outlook.clientId" ->
                require(plainValue.length in 8..256 && plainValue.none(Char::isWhitespace)) { "OAuth Client ID 格式无效" }
            "proxy.address" -> InputBoundaryValidator.proxyAddress(plainValue)
            "proxy.user" -> require(plainValue.length in 1..128 &&
                plainValue.none { it.isISOControl() || it == ':' }) { "代理用户名无效" }
            else -> Unit
        }
        vault.put(space, slot, plainValue)
        if (key == "ai.byok.key") vault.put(space, userSlot("ai.apiKey"), plainValue)
    }

    override suspend fun hasEncryptedSecret(key: String) = withContext(Dispatchers.IO) {
        val space = store.active()
        store.known(space) && vault.get(space, userSlot(key)) != null
    }

    override suspend fun readConfigValue(key: String): String = withContext(Dispatchers.IO) {
        val allowedNonSecretKeys = setOf(
            "ai.baseUrl", "ai.model", "translation.url",
            "oauth.google.clientId", "oauth.outlook.clientId",
            "proxy.address", "proxy.user"
        )
        if (key !in allowedNonSecretKeys) return@withContext ""
        val space = store.active()
        if (!store.known(space)) "" else vault.get(space, userSlot(key)).orEmpty()
    }

    override suspend fun clearWorkspaceLocalCache(spaceId: String) {
        require(store.known(spaceId) && store.active() == spaceId) { "请先切换到要清理的工作空间" }
        store.write(spaceId) {
            access.records(MESSAGE, null).forEach {
                delete(UNDO, it.id)
                delete(META, "snooze:${it.id}")
            }
            listOf(THREAD, BUBBLE).forEach { kind -> access.records(kind, null).forEach { delete(kind, it.id) } }
            access.records(META, null).filter { it.id.startsWith("backfill:") }.forEach { delete(META, it.id) }
            // 仅清理可重新同步的邮件缓存，草稿、凭据与待发任务不是缓存。
            access.clearMail()
        }
        attachmentStore?.clearSpace(spaceId)
        identity.clear()
    }

    override suspend fun clearDemoSeedData(): Int = withContext(Dispatchers.IO) {
        val space = store.active()
        require(store.known(space)) { "请先选择工作空间" }
        val demoAccountIds = app.omnimail.core.contract.seed.OmniDemoSeed.accounts.map { it.id }.toSet()
        store.write(space) {
            var removed = 0
            all<app.omnimail.core.contract.model.MailAccount>(ACCOUNT)
                .filter { it.id in demoAccountIds || app.omnimail.core.data.protocol.demoAddress(it.email) }
                .forEach { acc ->
                    vault.remove(space, accountKey(acc.id))
                    vault.remove(space, sandboxAccountKey(acc.id))
                    vault.remove(space, accountProxyPasswordKey(acc.id))
                    delete(ACCOUNT, acc.id)
                    delete(META, endpointKey(acc.id))
                    access.search(app.omnimail.core.contract.model.MailSearchQuery(spaceId = space, accountId = acc.id), null)
                        .forEach { delete(MESSAGE, it.id); delete(UNDO, it.id) }
                    removed++
                }
            all<app.omnimail.core.data.service.PendingSend>(OUTBOX).filter { it.isDemo }.forEach { delete(OUTBOX, it.job.id) }
            listOf(THREAD, BUBBLE, DUPLICATE).forEach { kind -> access.records(kind, null).forEach { delete(kind, it.id) } }
            removed
        }.also { identity.clear() }
    }

    override suspend fun buildSanitizedDiagnosticReport(versionName: String): String = withContext(Dispatchers.IO) {
        val snap = snapshot()
        val spaces = store.read(CATALOG) { all<WorkspaceProfile>(WORKSPACE) }
        val active = store.active()
        val (accTotal, accHealthy, accAttention, msgCount, attCached, outboxPending) = if (store.known(active)) {
            store.read(active) {
                val accs = all<MailAccount>(ACCOUNT)
                val msgs = access.search(MailSearchQuery(spaceId = active), null).size
                val atts = all<MailAttachment>(ATTACHMENT).count { it.isCachedLocally }
                val outbox = access.records(OUTBOX, null).size
                Stats6(
                    accs.size,
                    accs.count { it.syncState == SyncHealthState.HEALTHY },
                    accs.count { it.syncState != SyncHealthState.HEALTHY },
                    msgs,
                    atts,
                    outbox
                )
            }
        } else Stats6(0, 0, 0, 0, 0, 0)
        val hasByok = store.known(active) && (vault.get(active, userSlot("ai.apiKey")) != null || vault.get(active, userSlot("ai.byok.key")) != null)
        buildString {
            appendLine("=== OmniMail Android Sanitized Diagnostics ===")
            appendLine("version: ${versionName.take(40)} (Android SDK ${android.os.Build.VERSION.SDK_INT})")
            appendLine("workspaces: total=${spaces.size}, privateVaults=${spaces.count { it.isPrivateVault }}")
            appendLine("activeSpaceAccounts: total=$accTotal, healthy=$accHealthy, needsAttention=$accAttention")
            appendLine("encryptedLocalStore: messages=$msgCount, cachedAttachments=$attCached, outboxRecords=$outboxPending")
            appendLine("syncPolicy: intervalMin=${snap.backgroundSyncMinutes}, windowDays=${snap.syncWindowDays}, offlineSim=${snap.offlineModeSimulated}")
            appendLine("displayAndTheme: theme=${snap.themeMode}, refreshPolicy=${snap.refreshRatePolicy}")
            appendLine("securityPosture: envelopeEncryption=AES-256-GCM, fts4=HMAC-SHA256-BlindIndex, biometric=${snap.biometricLockEnabled}, maskNotif=${snap.maskNotificationPreview}, byokConfigured=$hasByok")
            append("piiAudit: 0 emails, 0 tokens, 0 message subjects/bodies included")
        }
    }

    private data class Stats6(val a: Int, val b: Int, val c: Int, val d: Int, val e: Int, val f: Int)
}

internal fun userSlot(key: String): String {
    require(key.matches(Regex("[A-Za-z0-9._-]{1,100}"))) { "凭据槽名称无效" }
    // UI 自定义键与账号、数据加密密钥等内部用途完全分开。
    return "user:$key"
}

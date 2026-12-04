package app.omnimail.core.data.repository

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import app.omnimail.core.contract.model.AppSettingsSnapshot
import app.omnimail.core.contract.model.ThemeMode
import app.omnimail.core.contract.repository.SettingsSecurityRepository
import app.omnimail.core.data.db.RecordKind.*
import app.omnimail.core.data.db.RecordStore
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
    private val vault: CredentialVault, private val identity: ReplyIdentity
) : SettingsSecurityRepository {
    override fun observeSettings() = storage.values
    suspend fun snapshot() = storage.values.first()
    override suspend fun updateThemeMode(mode: ThemeMode) = updateSettings { it.copy(themeMode = mode) }

    override suspend fun updateSettings(transform: (AppSettingsSnapshot) -> AppSettingsSnapshot) {
        storage.update { old ->
            transform(old).also { next ->
                require(next.undoSendWindowSeconds in 0..120 && next.syncWindowDays in 1..3660 &&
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
            "proxy.address" -> InputBoundaryValidator.proxyAddress(plainValue)
            "proxy.user" -> require(plainValue.length in 1..128 &&
                plainValue.none { it.isISOControl() || it == ':' }) { "代理用户名无效" }
            else -> Unit
        }
        vault.put(space, slot, plainValue)
    }

    override suspend fun hasEncryptedSecret(key: String) = withContext(Dispatchers.IO) {
        val space = store.active()
        store.known(space) && vault.get(space, userSlot(key)) != null
    }

    override suspend fun clearWorkspaceLocalCache(spaceId: String) {
        require(store.known(spaceId) && store.active() == spaceId) { "请先切换到要清理的工作空间" }
        store.write(spaceId) {
            access.records(MESSAGE, null).forEach {
                delete(UNDO, it.id)
                delete(META, "snooze:${it.id}")
            }
            listOf(THREAD, BUBBLE).forEach { kind -> access.records(kind, null).forEach { delete(kind, it.id) } }
            // 仅清理可重新同步的邮件缓存，草稿、凭据与待发任务不是缓存。
            access.clearMail()
        }
        identity.clear()
    }
}

internal fun userSlot(key: String): String {
    require(key.matches(Regex("[A-Za-z0-9._-]{1,100}"))) { "凭据槽名称无效" }
    // UI 自定义键与账号、数据加密密钥等内部用途完全分开。
    return "user:$key"
}

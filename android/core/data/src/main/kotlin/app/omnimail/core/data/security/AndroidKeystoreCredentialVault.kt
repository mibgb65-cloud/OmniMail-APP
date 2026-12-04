package app.omnimail.core.data.security

import android.content.Context
import android.content.pm.ApplicationInfo
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyInfo
import android.security.keystore.KeyProperties
import android.security.keystore.StrongBoxUnavailableException
import android.util.AtomicFile
import java.io.File
import java.security.GeneralSecurityException
import java.security.KeyStore
import java.security.MessageDigest
import java.util.Base64
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.SecretKeyFactory

class AndroidKeystoreCredentialVault(context: Context) : CredentialVault {
    private val root = File(context.noBackupFilesDir, "omni-vault")
    private val debuggable = context.applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE != 0
    private val credentialKey by lazy { androidKeyStatus(androidKey("omnimail.credentials.v1")) }
    val isHardwareBacked: Boolean get() = credentialKey.hardwareBacked

    private val cipher = RowCipher {
        val key = credentialKey
        if (!credentialKeyAllowed(key.hardwareBacked, debuggable))
            throw GeneralSecurityException("此发布版本要求硬件凭据保护")
        key.secretKey
    }

    @Synchronized
    override fun put(spaceId: String, key: String, value: String) {
        InputBoundaryValidator.requireSecret(value)
        val scope = vaultScope(spaceId, key)
        val encrypted = cipher.seal(scope, value)
        val file = file(spaceId, key)
        check(file.baseFile.parentFile?.let { it.isDirectory || it.mkdirs() } == true) { "无法创建凭据存储" }
        val stream = file.startWrite()
        try {
            stream.write(encrypted)
            file.finishWrite(stream)
        } catch (failure: Exception) {
            file.failWrite(stream)
            throw failure
        }
    }

    @Synchronized
    override fun get(spaceId: String, key: String): String? {
        val scope = vaultScope(spaceId, key)
        val bytes = try {
            file(spaceId, key).readFully()
        } catch (_: java.io.FileNotFoundException) {
            return null
        }
        return cipher.open(scope, bytes)
    }

    @Synchronized
    override fun remove(spaceId: String, key: String) {
        vaultScope(spaceId, key)
        file(spaceId, key).delete()
    }

    @Synchronized
    override fun clearSpace(spaceId: String) {
        vaultScope(spaceId, "_")
        val directory = File(root, diskId(spaceId))
        directory.listFiles().orEmpty().forEach { check(it.delete()) { "无法清理凭据" } }
        if (directory.exists()) check(directory.delete()) { "无法清理凭据目录" }
    }

    private fun file(spaceId: String, key: String) =
        AtomicFile(File(File(root, diskId(spaceId)), diskId(key)))
}

internal fun diskId(text: String): String = Base64.getUrlEncoder().withoutPadding().encodeToString(
    MessageDigest.getInstance("SHA-256").digest(text.toByteArray())
)

private val keyLock = Any()

internal fun androidKey(alias: String): SecretKey = synchronized(keyLock) {
    val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
    (store.getKey(alias, null) as? SecretKey) ?: try {
        newAndroidKey(alias, strongBox = true)
    } catch (_: StrongBoxUnavailableException) {
        newAndroidKey(alias, strongBox = false)
    }
}

private data class AndroidKeyStatus(val secretKey: SecretKey, val hardwareBacked: Boolean)

@Suppress("DEPRECATION")
private fun androidKeyStatus(key: SecretKey): AndroidKeyStatus {
    val factory = SecretKeyFactory.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
    val info = factory.getKeySpec(key, KeyInfo::class.java) as KeyInfo
    return AndroidKeyStatus(key, info.isInsideSecureHardware)
}

// 只按应用调试标志放行软件 Keystore，不以可伪装的设备型号放宽发布包策略。
internal fun credentialKeyAllowed(hardwareBacked: Boolean, debuggable: Boolean) = hardwareBacked || debuggable

private fun newAndroidKey(alias: String, strongBox: Boolean): SecretKey =
    KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").apply {
        init(KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256)
            .setIsStrongBoxBacked(strongBox)
            .build())
    }.generateKey()

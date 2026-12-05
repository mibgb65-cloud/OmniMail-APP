package app.omnimail.core.data.security

import java.nio.ByteBuffer
import java.security.SecureRandom
import javax.crypto.AEADBadTagException
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

interface CredentialVault {
    fun put(spaceId: String, key: String, value: String)
    fun get(spaceId: String, key: String): String?
    fun remove(spaceId: String, key: String)
    fun clearSpace(spaceId: String)
}

internal class RowCipher(
    private val key: () -> SecretKey,
    private val legacyFallbackDecrypt: ((String, ByteArray) -> String?)?
) {
    constructor(key: () -> SecretKey) : this(key, null)

    fun seal(scope: String, text: String): ByteArray {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, key())
        cipher.updateAAD(scope.toByteArray())
        return ByteBuffer.allocate(1 + cipher.iv.size + text.toByteArray().size + 16)
            .put(cipher.iv.size.toByte()).put(cipher.iv).put(cipher.doFinal(text.toByteArray())).array()
    }

    fun open(scope: String, bytes: ByteArray): String {
        require(bytes.size >= 29 && bytes[0].toInt() == 12) { "密文格式无效" }
        return try {
            decryptWith(key(), scope, bytes)
        } catch (mismatch: AEADBadTagException) {
            legacyFallbackDecrypt?.invoke(scope, bytes) ?: throw mismatch
        }
    }

    private fun decryptWith(secret: SecretKey, scope: String, bytes: ByteArray): String {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, secret, GCMParameterSpec(128, bytes, 1, 12))
        cipher.updateAAD(scope.toByteArray())
        return cipher.doFinal(bytes, 13, bytes.size - 13).toString(Charsets.UTF_8)
    }
}

internal fun aesKey(): SecretKey = KeyGenerator.getInstance("AES").apply {
    init(256, SecureRandom())
}.generateKey()

internal fun vaultScope(spaceId: String, key: String): String {
    require(spaceId.length in 1..128 && key.length in 1..160 &&
        '\u0000' !in spaceId && '\u0000' !in key) { "凭据槽无效" }
    return "$spaceId\u0000$key"
}

class InMemoryEncryptedVault : CredentialVault {
    private val key = aesKey()
    private val cipher = RowCipher({ key })
    private val entries = mutableMapOf<String, ByteArray>()

    @Synchronized
    override fun put(spaceId: String, key: String, value: String) {
        InputBoundaryValidator.requireSecret(value)
        val scope = vaultScope(spaceId, key)
        entries[scope] = cipher.seal(scope, value)
    }

    @Synchronized
    override fun get(spaceId: String, key: String): String? {
        val scope = vaultScope(spaceId, key)
        return entries[scope]?.let { cipher.open(scope, it) }
    }

    @Synchronized
    override fun remove(spaceId: String, key: String) {
        entries.remove(vaultScope(spaceId, key))
    }

    @Synchronized
    override fun clearSpace(spaceId: String) {
        val prefix = vaultScope(spaceId, "_").dropLast(1)
        entries.keys.removeAll { it.startsWith(prefix) }
    }
}

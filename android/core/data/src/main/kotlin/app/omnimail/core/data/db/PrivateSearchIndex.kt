package app.omnimail.core.data.db

import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import app.omnimail.core.contract.model.MailMessage
import java.security.KeyStore
import java.text.Normalizer
import java.util.Locale
import java.util.concurrent.ConcurrentHashMap
import javax.crypto.KeyGenerator
import javax.crypto.Mac
import javax.crypto.SecretKey
import javax.crypto.spec.SecretKeySpec

internal class PrivateSearchIndex(private val key: () -> SecretKey) {
    private val derivedSpaceKeys = ConcurrentHashMap<String, SecretKeySpec>()

    fun index(space: String, message: MailMessage): String =
        searchFields(message).asSequence().flatMap { field ->
            val text = normalize(field)
            (text.asSequence().map(Char::toString) + text.asSequence().windowed(2).map { it.joinToString("") })
        }.distinct().let { tokens(space, it) }

    fun match(space: String, keywords: List<String>): String? {
        val words = keywords.map(::normalize).filter(String::isNotEmpty)
        if (words.isEmpty()) return null
        val terms = words.asSequence().flatMap { word ->
            if (word.length == 1) sequenceOf(word) else word.windowedSequence(2)
        }.distinct()
        return tokens(space, terms)
    }

    fun verifies(message: MailMessage, keywords: List<String>): Boolean {
        val terms = keywords.map(::normalize).filter(String::isNotEmpty)
        if (terms.isEmpty()) return true
        val fields = searchFields(message).map(::normalize).toList()
        return terms.all { term -> fields.any { it.contains(term) } }
    }

    private fun spaceMacKey(space: String): SecretKeySpec = derivedSpaceKeys.getOrPut(space) {
        val kdf = synchronized(searchLock) {
            Mac.getInstance("HmacSHA256").apply { init(key()) }
                .doFinal("omnimail.fts.v1\u0000$space".toByteArray())
        }
        SecretKeySpec(kdf, "HmacSHA256")
    }

    private fun tokens(space: String, terms: Sequence<String>): String {
        // 使用独立纯软件 Mac 实例处理派生 SecretKeySpec，避免复用已绑定 AndroidKeyStore Provider 的 Mac 实例触发 InvalidKeyException
        val mac = Mac.getInstance("HmacSHA256").apply { init(spaceMacKey(space)) }
        return terms.joinToString(" ") { term ->
            val digest = mac.doFinal(term.toByteArray(Charsets.UTF_16LE))
            // FTS 分词器只接收 ASCII 字母与数字；索引不保留原文。
            buildString(25) {
                append('x')
                repeat(12) {
                    val byte = digest[it].toInt()
                    append(hex[(byte ushr 4) and 15]).append(hex[byte and 15])
                }
            }
        }
    }

    private fun searchFields(message: MailMessage) = sequenceOf(
        message.subject, message.senderName, message.senderEmail, message.bodyPlain
    ) + message.attachments.asSequence().map { it.fileName } +
        message.labels.asSequence() + message.labels.asSequence().map { "#$it" }

    private fun normalize(text: String): String =
        Normalizer.normalize(text, Normalizer.Form.NFKC).lowercase(Locale.ROOT).trim()

    private companion object {
        const val hex = "0123456789abcdef"
        val searchLock = Any()
    }
}

@Synchronized
internal fun searchKey(): SecretKey {
    val alias = "omnimail.search.v1"
    val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
    return (store.getKey(alias, null) as? SecretKey)
        ?: KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_HMAC_SHA256, "AndroidKeyStore").apply {
            init(KeyGenParameterSpec.Builder(alias, KeyProperties.PURPOSE_SIGN).setKeySize(256).build())
        }.generateKey()
}

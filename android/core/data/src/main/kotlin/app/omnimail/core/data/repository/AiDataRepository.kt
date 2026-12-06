package app.omnimail.core.data.repository

import app.omnimail.core.contract.model.*
import app.omnimail.core.contract.repository.AiAssistantRepository
import app.omnimail.core.data.db.RecordKind.MESSAGE
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.db.Records
import app.omnimail.core.data.network.KeylessTranslationClient
import app.omnimail.core.data.network.OpenAiGatewayClient
import app.omnimail.core.data.network.RemoteServiceException
import app.omnimail.core.data.privacy.PrivacyGuard
import app.omnimail.core.data.security.CredentialVault
import app.omnimail.core.data.security.InputBoundaryValidator
import app.omnimail.core.data.service.QuoteStripper
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal class AiDataRepository(
    private val store: RecordStore, private val vault: CredentialVault, private val settings: SettingsDataRepository,
    private val gateway: OpenAiGatewayClient, private val translator: KeylessTranslationClient
) : AiAssistantRepository {
    override fun auditMailPrivacy(message: MailMessage, allowSoftOtpRedaction: Boolean) =
        PrivacyGuard.audit(message, allowSoftOtpRedaction)

    override suspend fun summarizeMessage(message: MailMessage, allowSoftOtpRedaction: Boolean): List<String> {
        val mail = current(message) ?: return emptyList()
        val audit = auditMailPrivacy(mail, allowSoftOtpRedaction)
        if (audit.sanitizedText.isBlank()) return listOf(audit.reason)
        val answer = configured(mail.spaceId) {
            val endpoint = value(mail.spaceId, "ai.baseUrl") ?: "https://api.deepseek.com"
            val key = value(mail.spaceId, "ai.apiKey") ?: value(mail.spaceId, "ai.byok.key") ?: return@configured null
            val model = value(mail.spaceId, "ai.model") ?: "deepseek-chat"
            gateway.complete(InputBoundaryValidator.httpsEndpoint(endpoint), key, model,
                "请用要点归纳以下邮件：\n${audit.sanitizedText.take(30_000)}")
        }
        if (answer != null) return points(answer)
        if (mail.aiSummaryBullets.isNotEmpty()) return mail.aiSummaryBullets
        return points(QuoteStripper.strip(mail.bodyPlain).text).take(3)
    }

    override suspend fun translateMessage(message: MailMessage, targetLanguage: String): List<String> {
        require(targetLanguage.length in 2..32 &&
            targetLanguage.matches(Regex("[A-Za-z]{2,8}(?:-[A-Za-z0-9]{2,8})*"))) { "目标语言无效" }
        val mail = current(message) ?: return emptyList()
        val audit = auditMailPrivacy(mail)
        if (audit.sanitizedText.isBlank()) return listOf(audit.reason)
        val translation = configured(mail.spaceId) {
            val endpoint = value(mail.spaceId, "translation.url") ?: return@configured null
            translator.translate(InputBoundaryValidator.httpsEndpoint(endpoint), targetLanguage, audit.sanitizedText.take(30_000))
        }
        return translation?.lines()?.filter { it.isNotBlank() } ?: offlineTranslation(mail, audit.sanitizedText, targetLanguage)
    }

    override suspend fun askAcrossMailbox(spaceId: String, question: String): AiCitationAnswer {
        require(question.isNotBlank() && question.length <= 256) { "查询长度超出允许范围" }
        val matches = if (store.active() == spaceId && store.known(spaceId)) store.read(spaceId) {
            findAuditedCitations(question.trim())
        } else emptyList()
        val localSummary = matches.flatMap { (_, audit) -> points(audit.sanitizedText).take(2) }
            .joinToString("\n") { "- $it" }
        val remoteAnswer = if (matches.isNotEmpty()) configured(spaceId) {
            val endpoint = value(spaceId, "ai.baseUrl") ?: "https://api.deepseek.com"
            val key = value(spaceId, "ai.apiKey") ?: value(spaceId, "ai.byok.key") ?: return@configured null
            val model = value(spaceId, "ai.model") ?: "deepseek-chat"
            gateway.complete(InputBoundaryValidator.httpsEndpoint(endpoint), key, model,
                "基于以下通过隐私脱敏的邮件摘要回答「$question」：\n$localSummary")
        } else null
        val answer = (remoteAnswer ?: localSummary).ifBlank { "没有找到允许用于回答的本地邮件，请尝试更短的关键词。" }
        val reason = when {
            matches.isEmpty() -> "未找到可引用的邮件；未向外部服务发送内容"
            remoteAnswer != null -> "引用邮件已通过 5 步安全脱敏并由自配 BYOK 网关生成回答"
            else -> "引用邮件已通过本地安全审计；未向外部服务发送内容"
        }
        return AiCitationAnswer(question, answer, matches.map { (mail, _) -> mail.subject },
            AiPrivacyAuditResult(PrivacyGuardDecision.ALLOWED, "", reason))
    }

    private suspend fun Records.findAuditedCitations(question: String): List<Pair<MailMessage, AiPrivacyAuditResult>> {
        val words = question.split(whitespace).filter(String::isNotBlank)
        val segmented = words.flatMap(::splitHanPhrase)
        val query = MailSearchQuery(spaceId = space)
        // 优先引用完整短语，再尝试独立词；每次仍由 FTS 缩小解密范围。
        for (terms in listOf(listOf(question), words, segmented).distinct()) {
            if (terms.isEmpty()) continue
            val candidates = messages(query, terms).asSequence().map { it to auditMailPrivacy(it) }
                .filter { it.second.decision == PrivacyGuardDecision.ALLOWED }.take(5).toList()
            if (candidates.isNotEmpty()) return candidates
        }
        return emptyList()
    }

    private fun splitHanPhrase(word: String): List<String> {
        val chars = word.codePoints().toArray()
        if (chars.size < 4 || chars.any { Character.UnicodeScript.of(it) != Character.UnicodeScript.HAN })
            return listOf(word)
        return chars.toList().chunked(2).map { String(it.toIntArray(), 0, it.size) }
    }

    override suspend fun refineDraftBody(originalDraft: String, tone: DraftTonePreset): String {
        require(originalDraft.length <= 50_000) { "草稿过长" }
        val body = originalDraft.lines().joinToString("\n") { it.trimEnd() }.trim()
        if (body.isEmpty()) return body
        return when (tone) {
            DraftTonePreset.CONCISE -> body.replace(Regex("\n{3,}"), "\n\n")
            DraftTonePreset.POLITE -> "您好，\n\n$body\n\n谢谢！"
            DraftTonePreset.FORMAL -> "您好：\n\n$body\n\n此致\n敬礼"
            DraftTonePreset.BILINGUAL -> "您好 / Hello,\n\n$body\n\n谢谢 / Thank you."
        }
    }

    private suspend fun current(message: MailMessage): MailMessage? =
        if (store.active() != message.spaceId || !store.known(message.spaceId)) null
        else store.read(message.spaceId) { get<MailMessage>(MESSAGE, message.id) }

    private suspend fun configured(space: String, block: suspend () -> String?): String? = withContext(Dispatchers.IO) {
        if (settings.snapshot().offlineModeSimulated || store.active() != space) return@withContext null
        try {
            block()
        } catch (_: RemoteServiceException) {
            null
        }
    }

    private fun value(space: String, key: String): String? = vault.get(space, userSlot(key))

    private companion object {
        val whitespace = Regex("""[\p{Z}\s]+""")
    }

    private fun points(text: String) = QuoteStripper.strip(text).text
        .replace(Regex("<https?://[^>]+>|https?://\\S+"), "")
        .split(Regex("\n+|(?<=[。！？!?])\\s*"))
        .map { it.trim().removePrefix("- ").replace(Regex("^[\\s*#_=\\-|•·]+|[\\s*#_=\\-]+$"), "").take(160) }
        .filter { line ->
            line.length >= 2 &&
                line.any { Character.isLetterOrDigit(it) } &&
                !(line.length <= 12 && (line.endsWith("：") || line.endsWith(":"))) &&
                !line.matches(Regex("[A-Za-z0-9+/=_\\-&?.]{28,}"))
        }
        .distinct().take(5)

    private fun offlineTranslation(mail: MailMessage, sanitized: String, target: String): List<String> {
        if (!target.startsWith("zh", true)) return listOf("目标语言未配置离线翻译服务，以下为原文。") + points(sanitized)
        if (mail.translatedParagraphs.isNotEmpty()) return mail.translatedParagraphs
        val paragraphs = points(sanitized)
        val dictionary = mapOf("thank you" to "谢谢", "best regards" to "顺颂商祺",
            "please see the attachment" to "请查看附件", "meeting reminder" to "会议提醒", "hello" to "您好")
        return listOf("离线仅翻译常见短语，其他句子保留原文。") + paragraphs.map {
            dictionary[it.trimEnd('.', '!', ',').lowercase(java.util.Locale.ROOT)] ?: it
        }
    }
}

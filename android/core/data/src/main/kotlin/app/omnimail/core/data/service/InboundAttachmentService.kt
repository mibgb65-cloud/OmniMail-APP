package app.omnimail.core.data.service

import app.omnimail.core.contract.model.DecryptedAttachmentPayload
import app.omnimail.core.contract.model.MailAccount
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.model.MailMessage
import app.omnimail.core.data.db.RecordKind.ACCOUNT
import app.omnimail.core.data.db.RecordKind.MESSAGE
import app.omnimail.core.data.db.RecordKind.META
import app.omnimail.core.data.db.RecordStore
import app.omnimail.core.data.network.ResolvedNetworkRoute
import app.omnimail.core.data.protocol.ImapInboxClient
import app.omnimail.core.data.protocol.endpoints
import app.omnimail.core.data.repository.EndpointConfig
import app.omnimail.core.data.repository.endpointKey
import java.nio.charset.StandardCharsets
import java.util.Locale
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * 入站邮件附件按需拉取、AES-256-GCM 密封缓存与只读解密服务。
 */
internal class InboundAttachmentService(
    private val store: RecordStore,
    private val attachmentStore: AttachmentBlobStorage,
    private val resolveSecret: suspend (MailAccount) -> String?,
    private val imapClient: ImapInboxClient = ImapInboxClient(),
    private val resolveRoute: suspend (String, String) -> ResolvedNetworkRoute = { _, _ -> ResolvedNetworkRoute.ForceDirect }
) {
    suspend fun ensureCached(spaceId: String, messageId: String, attachmentId: String): MailAttachment? =
        withContext(Dispatchers.IO) {
            require(messageId.length in 1..128 && attachmentId.length in 1..128) { "附件标识无效" }
            if (!store.known(spaceId)) return@withContext null
            val snapshot = store.read(spaceId) {
                val msg = get<MailMessage>(MESSAGE, messageId) ?: return@read null
                val att = msg.attachments.firstOrNull { it.id == attachmentId } ?: return@read null
                val acc = get<MailAccount>(ACCOUNT, msg.accountId)
                val cfg = acc?.let { get<EndpointConfig>(META, endpointKey(it.id)) } ?: EndpointConfig(null, null)
                Quad(msg, att, acc, cfg)
            } ?: return@withContext null

            val (msg, att, account, config) = snapshot
            attachmentStore.readInbound(spaceId, att.id)?.let { existingBytes ->
                return@withContext if (att.isCachedLocally) att else markCached(spaceId, msg.id, att.id, existingBytes)
            }

            val fetchedBytes = when {
                att.isCachedLocally || att.remoteFetchLocator.startsWith("sandbox:") ||
                    (account != null && config.blocksLiveTransport(account.email)) -> {
                    synthesizeSandboxBytes(msg, att)
                }
                account != null && att.remoteFetchLocator.isNotBlank() -> {
                    val secret = resolveSecret(account) ?: throw IllegalStateException("缺少有效账户授权凭据")
                    val ep = endpoints(account.email, account.provider, config.imapOverride, config.smtpOverride)
                    val route = resolveRoute(spaceId, account.id)
                    imapClient.fetchAttachment(ep, account, secret, att.remoteFetchLocator, route)?.bytes
                        ?: throw IllegalStateException("远端未找到附件实体或超过 15 MB 上限")
                }
                else -> null
            } ?: return@withContext null

            attachmentStore.saveInbound(spaceId, att.id, fetchedBytes)
            markCached(spaceId, msg.id, att.id, fetchedBytes)
        }

    suspend fun loadDecrypted(spaceId: String, messageId: String, attachmentId: String): DecryptedAttachmentPayload? =
        withContext(Dispatchers.IO) {
            val cached = ensureCached(spaceId, messageId, attachmentId) ?: return@withContext null
            val bytes = attachmentStore.readInbound(spaceId, cached.id) ?: return@withContext null
            DecryptedAttachmentPayload(cached.id, cached.fileName, cached.mimeType, bytes)
        }

    private suspend fun markCached(spaceId: String, messageId: String, attachmentId: String, bytes: ByteArray): MailAttachment? =
        store.write(spaceId) {
            val current = get<MailMessage>(MESSAGE, messageId) ?: return@write null
            var updatedTarget: MailAttachment? = null
            val nextAttachments = current.attachments.map { item ->
                if (item.id != attachmentId) item else item.copy(
                    isCachedLocally = true,
                    sizeLabel = if (item.remoteFetchLocator.isNotBlank() && !item.remoteFetchLocator.startsWith("sandbox:")) {
                        AttachmentBlobStorage.formatBytes(bytes.size.toLong())
                    } else item.sizeLabel,
                    safePreviewSummary = buildSafeSummary(item.fileName, item.mimeType, bytes, item.safePreviewSummary)
                ).also { updatedTarget = it }
            }
            if (updatedTarget != null) {
                putMessage(current.copy(attachments = nextAttachments), reindex = true)
            }
            updatedTarget
        }

    private fun buildSafeSummary(fileName: String, mimeType: String, bytes: ByteArray, existing: String): String {
        val lower = mimeType.lowercase(Locale.ROOT)
        return when {
            lower.startsWith("text/") || lower.contains("json") || lower.contains("xml") || fileName.endsWith(".md", true) -> {
                val preview = bytes.toString(StandardCharsets.UTF_8).replace("\u0000", "").trim().take(240)
                preview.ifBlank { "纯文本已解密缓存（${AttachmentBlobStorage.formatBytes(bytes.size.toLong())}）" }
            }
            lower.startsWith("image/") -> "位图资源已解密就绪（${AttachmentBlobStorage.formatBytes(bytes.size.toLong())}）"
            existing.isNotBlank() && !existing.startsWith("点击按需拉取") -> existing
            else -> "已通过 AES-256-GCM 密封缓存（${AttachmentBlobStorage.formatBytes(bytes.size.toLong())}）"
        }
    }

    private fun synthesizeSandboxBytes(msg: MailMessage, att: MailAttachment): ByteArray {
        val lowerName = att.fileName.lowercase(Locale.ROOT)
        return when {
            lowerName.endsWith(".json") -> """{"project":"OmniMail","tokens":44,"modes":["Light","Dark"],"localFirst":true}"""
                .toByteArray(StandardCharsets.UTF_8)
            lowerName.endsWith(".pdf") -> buildMinimalPdf("${msg.subject} - ${att.fileName}")
            else -> buildString {
                appendLine("OmniMail Local-First Sandbox Attachment")
                appendLine("File: ${att.fileName}")
                appendLine("Subject: ${msg.subject}")
                appendLine("Summary: ${att.safePreviewSummary}")
                appendLine("PrivacyGuard: 5-stage audit passed (0 PII leaked).")
            }.toByteArray(StandardCharsets.UTF_8)
        }
    }

    private fun buildMinimalPdf(title: String): ByteArray {
        val safeAscii = title.filter { it.code in 32..126 && it !in "()\\" }.take(64).ifBlank { "OmniMail Document" }
        val pdf = "%PDF-1.4\n1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj\n" +
            "2 0 obj<</Type/Pages/Count 1/Kids[3 0 R]>>endobj\n" +
            "3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj\n" +
            "4 0 obj<</Length ${safeAscii.length + 34}>>stream\nBT /F1 14 Tf 48 780 Td ($safeAscii) Tj ET\nendstream\nendobj\n" +
            "5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj\n" +
            "xref\n0 6\n0000000000 65535 f \ntrailer<</Size 6/Root 1 0 R>>\nstartxref\n0\n%%EOF"
        return pdf.toByteArray(StandardCharsets.US_ASCII)
    }

    private data class Quad<A, B, C, D>(val a: A, val b: B, val c: C, val d: D)
}

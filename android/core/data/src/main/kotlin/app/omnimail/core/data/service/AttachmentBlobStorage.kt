package app.omnimail.core.data.service

import app.omnimail.core.contract.model.StagedAttachmentRef
import app.omnimail.core.data.protocol.OutboundAttachmentPayload
import app.omnimail.core.data.security.RowCipher
import java.io.File
import java.util.Base64
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap

internal interface AttachmentBlobStorage {
    fun stage(spaceId: String, fileName: String, mimeType: String, bytes: ByteArray): StagedAttachmentRef
    fun load(spaceId: String, ref: StagedAttachmentRef): OutboundAttachmentPayload?
    fun saveInbound(spaceId: String, attachmentId: String, bytes: ByteArray)
    fun readInbound(spaceId: String, attachmentId: String): ByteArray?
    fun clearSpace(spaceId: String)

    companion object {
        const val MAX_ATTACHMENT_BYTES = 15 * 1024 * 1024

        fun sanitizeName(raw: String): String =
            raw.substringAfterLast('/').substringAfterLast('\\')
                .filterNot { it.isISOControl() || it in "/\\:*?\"<>|" }
                .trim().take(180).ifBlank { "attachment.bin" }

        fun formatBytes(size: Long): String = when {
            size >= 1_048_576 -> String.format(java.util.Locale.US, "%.1f MB", size / 1_048_576.0)
            size >= 1024 -> "${(size + 1023) / 1024} KB"
            else -> "$size B"
        }
    }
}

/**
 * 生产环境本地加密附件仓：将用户通过系统文件选择器挂载的附件使用信封 AES-256-GCM 密封存入 `noBackupFilesDir/attachments/`。
 */
internal class EncryptedFileAttachmentStore(
    private val rootDir: File,
    private val cipher: RowCipher
) : AttachmentBlobStorage {

    override fun stage(spaceId: String, fileName: String, mimeType: String, bytes: ByteArray): StagedAttachmentRef {
        require(spaceId.matches(Regex("[A-Za-z0-9._-]{1,80}"))) { "空间标识无效" }
        require(bytes.isNotEmpty() && bytes.size <= AttachmentBlobStorage.MAX_ATTACHMENT_BYTES) {
            "单个附件须大于 0 且不超过 15 MB"
        }
        val cleanName = AttachmentBlobStorage.sanitizeName(fileName)
        val cleanMime = mimeType.trim().ifBlank { "application/octet-stream" }.take(100)
        val id = "stg-${UUID.randomUUID()}"
        val spaceFolder = File(rootDir, spaceId).apply { mkdirs() }
        val encoded = Base64.getEncoder().encodeToString(bytes)
        val sealed = cipher.seal("att:$spaceId:$id", encoded)
        File(spaceFolder, "$id.enc").writeBytes(sealed)
        return StagedAttachmentRef(
            id = id,
            fileName = cleanName,
            mimeType = cleanMime,
            sizeBytes = bytes.size.toLong(),
            sizeLabel = AttachmentBlobStorage.formatBytes(bytes.size.toLong())
        )
    }

    override fun load(spaceId: String, ref: StagedAttachmentRef): OutboundAttachmentPayload? {
        if (!ref.id.matches(SAFE_ID)) return null
        val target = File(File(rootDir, spaceId), "${ref.id}.enc")
        if (!target.isFile) return null
        return runCatching {
            val decoded = Base64.getDecoder().decode(cipher.open("att:$spaceId:${ref.id}", target.readBytes()))
            OutboundAttachmentPayload(ref.fileName, ref.mimeType, decoded)
        }.getOrNull()
    }

    override fun saveInbound(spaceId: String, attachmentId: String, bytes: ByteArray) {
        require(spaceId.matches(SAFE_ID) && attachmentId.matches(SAFE_ID)) { "附件缓存标识无效" }
        require(bytes.isNotEmpty() && bytes.size <= AttachmentBlobStorage.MAX_ATTACHMENT_BYTES) { "附件大小超限" }
        val spaceFolder = File(rootDir, spaceId).apply { mkdirs() }
        val sealed = cipher.seal("inb:$spaceId:$attachmentId", Base64.getEncoder().encodeToString(bytes))
        File(spaceFolder, "inb-$attachmentId.enc").writeBytes(sealed)
    }

    override fun readInbound(spaceId: String, attachmentId: String): ByteArray? {
        if (!spaceId.matches(SAFE_ID) || !attachmentId.matches(SAFE_ID)) return null
        val target = File(File(rootDir, spaceId), "inb-$attachmentId.enc")
        if (!target.isFile) return null
        return runCatching {
            Base64.getDecoder().decode(cipher.open("inb:$spaceId:$attachmentId", target.readBytes()))
        }.getOrNull()
    }

    override fun clearSpace(spaceId: String) {
        val dir = File(rootDir, spaceId)
        if (dir.exists()) dir.deleteRecursively()
    }

    private companion object {
        val SAFE_ID = Regex("[A-Za-z0-9._-]{1,96}")
    }
}

internal class InMemoryAttachmentStore : AttachmentBlobStorage {
    private val map = ConcurrentHashMap<String, OutboundAttachmentPayload>()

    override fun stage(spaceId: String, fileName: String, mimeType: String, bytes: ByteArray): StagedAttachmentRef {
        require(bytes.isNotEmpty() && bytes.size <= AttachmentBlobStorage.MAX_ATTACHMENT_BYTES) { "附件大小超限" }
        val id = "mem-${UUID.randomUUID()}"
        val cleanName = AttachmentBlobStorage.sanitizeName(fileName)
        val cleanMime = mimeType.ifBlank { "application/octet-stream" }
        map["$spaceId:$id"] = OutboundAttachmentPayload(cleanName, cleanMime, bytes.copyOf())
        return StagedAttachmentRef(id, cleanName, cleanMime, bytes.size.toLong(), AttachmentBlobStorage.formatBytes(bytes.size.toLong()))
    }

    override fun load(spaceId: String, ref: StagedAttachmentRef): OutboundAttachmentPayload? = map["$spaceId:${ref.id}"]

    override fun saveInbound(spaceId: String, attachmentId: String, bytes: ByteArray) {
        require(bytes.isNotEmpty() && bytes.size <= AttachmentBlobStorage.MAX_ATTACHMENT_BYTES) { "附件大小超限" }
        map["inb:$spaceId:$attachmentId"] = OutboundAttachmentPayload(attachmentId, "application/octet-stream", bytes.copyOf())
    }

    override fun readInbound(spaceId: String, attachmentId: String): ByteArray? =
        map["inb:$spaceId:$attachmentId"]?.bytes?.copyOf()

    override fun clearSpace(spaceId: String) {
        map.keys.removeIf { it.startsWith("$spaceId:") || it.startsWith("inb:$spaceId:") }
    }
}

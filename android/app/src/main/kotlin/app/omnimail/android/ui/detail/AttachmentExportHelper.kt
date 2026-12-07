package app.omnimail.android.ui.detail

import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.net.Uri
import androidx.core.content.FileProvider
import app.omnimail.core.contract.model.DecryptedAttachmentPayload
import java.io.File
import java.nio.charset.StandardCharsets
import java.util.Locale
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * 受控附件安全解码预览与临时 `FileProvider` / SAF 导出辅助器：
 * 临时导出目录位于私有 `cacheDir/shared_attachments/`，每次操作自动回收 15 分钟前残留副本。
 */
internal object AttachmentExportHelper {
    private const val AUTHORITY_SUFFIX = ".attachmentprovider"
    private const val STALE_MS = 15 * 60 * 1000L

    suspend fun writeToDocumentUri(context: Context, targetUri: Uri, payload: DecryptedAttachmentPayload): Boolean =
        withContext(Dispatchers.IO) {
            runCatching {
                context.contentResolver.openOutputStream(targetUri)?.use { out ->
                    out.write(payload.bytes)
                    out.flush()
                } != null
            }.getOrDefault(false)
        }

    suspend fun shareOrOpen(context: Context, payload: DecryptedAttachmentPayload, preferOpen: Boolean): Boolean =
        withContext(Dispatchers.IO) {
            runCatching {
                val shareDir = File(context.cacheDir, "shared_attachments").apply { mkdirs() }
                val cutoff = System.currentTimeMillis() - STALE_MS
                shareDir.listFiles()?.forEach { if (it.lastModified() < cutoff) it.delete() }
                val cleanName = payload.fileName
                    .filterNot { it.isISOControl() || it in "/\\:*?\"<>|" }
                    .trim().take(120).ifBlank { "attachment.bin" }
                val tempFile = File(shareDir, cleanName)
                tempFile.writeBytes(payload.bytes)
                val uri = FileProvider.getUriForFile(context, context.packageName + AUTHORITY_SUFFIX, tempFile)
                val mime = payload.mimeType.ifBlank { "application/octet-stream" }
                val viewIntent = Intent(Intent.ACTION_VIEW).apply {
                    setDataAndType(uri, mime)
                    addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
                }
                if (preferOpen && viewIntent.resolveActivity(context.packageManager) != null) {
                    context.startActivity(viewIntent)
                } else {
                    val sendIntent = Intent(Intent.ACTION_SEND).apply {
                        type = mime
                        putExtra(Intent.EXTRA_STREAM, uri)
                        addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                    }
                    val chooser = Intent.createChooser(sendIntent, "分享或使用其他应用打开").apply {
                        addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                    }
                    context.startActivity(chooser)
                }
                true
            }.getOrDefault(false)
        }

    suspend fun decodeSafeBitmap(bytes: ByteArray): Bitmap? = withContext(Dispatchers.IO) {
        runCatching {
            val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
            BitmapFactory.decodeByteArray(bytes, 0, bytes.size, bounds)
            if (bounds.outWidth <= 0 || bounds.outHeight <= 0) return@runCatching null
            var sample = 1
            while (bounds.outWidth / sample > 1080 || bounds.outHeight / sample > 1080) sample *= 2
            val decodeOpts = BitmapFactory.Options().apply { inSampleSize = sample }
            BitmapFactory.decodeByteArray(bytes, 0, bytes.size, decodeOpts)
        }.getOrNull()
    }

    fun extractReadableText(payload: DecryptedAttachmentPayload): String? {
        val lowerMime = payload.mimeType.lowercase(Locale.ROOT)
        val lowerName = payload.fileName.lowercase(Locale.ROOT)
        val isTextLike = lowerMime.startsWith("text/") ||
            lowerMime.contains("json") || lowerMime.contains("xml") || lowerMime.contains("csv") ||
            lowerName.endsWith(".md") || lowerName.endsWith(".txt") || lowerName.endsWith(".json") || lowerName.endsWith(".ics")
        if (!isTextLike) return null
        return payload.bytes.toString(StandardCharsets.UTF_8).replace("\u0000", "").trim().take(3_600)
    }
}

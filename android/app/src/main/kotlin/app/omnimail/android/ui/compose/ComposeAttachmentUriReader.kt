package app.omnimail.android.ui.compose

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import java.io.ByteArrayOutputStream
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal data class PickedAttachmentBytes(
    val fileName: String,
    val mimeType: String,
    val bytes: ByteArray
)

/**
 * 通过系统 `ContentResolver` 在 IO 线程安全流式读取 SAF 文档 URI（强制 15 MB 上限）。
 */
internal suspend fun readUriPayload(context: Context, uri: Uri): PickedAttachmentBytes = withContext(Dispatchers.IO) {
    val resolver = context.contentResolver
    val mime = resolver.getType(uri) ?: "application/octet-stream"
    var displayName = "attachment.bin"
    resolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use { cursor ->
        if (cursor.moveToFirst()) {
            val nameIdx = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (nameIdx >= 0) displayName = cursor.getString(nameIdx) ?: displayName
            val sizeIdx = cursor.getColumnIndex(OpenableColumns.SIZE)
            if (sizeIdx >= 0 && !cursor.isNull(sizeIdx)) {
                require(cursor.getLong(sizeIdx) <= 15L * 1024 * 1024) { "单个附件不能超过 15 MB" }
            }
        }
    }
    val bytes = resolver.openInputStream(uri)?.use { stream ->
        val out = ByteArrayOutputStream()
        val buf = ByteArray(8192)
        var total = 0
        while (true) {
            val n = stream.read(buf)
            if (n < 0) break
            total += n
            require(total <= 15 * 1024 * 1024) { "单个附件不能超过 15 MB" }
            out.write(buf, 0, n)
        }
        out.toByteArray()
    } ?: error("无法读取所选文件")
    PickedAttachmentBytes(displayName, mime, bytes)
}

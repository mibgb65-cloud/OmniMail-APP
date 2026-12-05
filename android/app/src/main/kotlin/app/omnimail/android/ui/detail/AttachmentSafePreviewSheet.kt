package app.omnimail.android.ui.detail

import android.graphics.Bitmap
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.DecryptedAttachmentPayload
import app.omnimail.core.contract.model.MailAttachment
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.icon.Description
import app.omnimail.core.designsystem.icon.VerifiedUser
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 04.03 & 06.04：本地加密附件按需拉取、图文沙箱预览、FileProvider 打开与 SAF 另存浮层。
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun AttachmentSafePreviewSheet(
    attachment: MailAttachment,
    bundle: OmniMailRepositoryBundle,
    onNotify: (String) -> Unit = {},
    onDismiss: () -> Unit
) {
    val colors = OmniTheme.colors
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var payload by remember(attachment.id) { mutableStateOf<DecryptedAttachmentPayload?>(null) }
    var bitmap by remember(attachment.id) { mutableStateOf<Bitmap?>(null) }
    var isFetching by remember(attachment.id) { mutableStateOf(false) }
    var errorMsg by remember(attachment.id) { mutableStateOf<String?>(null) }

    val saveDocLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.CreateDocument(attachment.mimeType.ifBlank { "application/octet-stream" })
    ) { uri ->
        val ready = payload ?: return@rememberLauncherForActivityResult
        if (uri != null) {
            scope.launch {
                val ok = AttachmentExportHelper.writeToDocumentUri(context, uri, ready)
                onNotify(if (ok) "附件已安全另存至指定目录" else "写入目标文件失败")
            }
        }
    }

    suspend fun triggerFetchAndDecrypt(notifyCached: Boolean) {
        isFetching = true
        errorMsg = null
        runCatching { bundle.mail.loadCachedAttachment(attachment.messageId, attachment.id) }
            .onSuccess { loaded ->
                payload = loaded
                if (loaded != null && loaded.mimeType.startsWith("image/", ignoreCase = true)) {
                    bitmap = AttachmentExportHelper.decodeSafeBitmap(loaded.bytes)
                }
                if (loaded == null) errorMsg = "未能获取附件载荷，请检查网络或账户状态"
                else if (notifyCached) onNotify("已按需拉取并经 AES-256-GCM 缓存至本地空间")
            }
            .onFailure { errorMsg = it.message ?: "附件拉取失败" }
        isFetching = false
    }

    LaunchedEffect(attachment.id) {
        if (attachment.isCachedLocally) triggerFetchAndDecrypt(notifyCached = false)
    }

    ModalBottomSheet(
        onDismissRequest = onDismiss,
        containerColor = colors.bgCard,
        shape = RoundedCornerShape(topStart = OmniTheme.radius.sheet, topEnd = OmniTheme.radius.sheet)
    ) {
        Column(
            modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    imageVector = if (payload != null || attachment.isCachedLocally) Icons.Rounded.VerifiedUser else Icons.Rounded.Description,
                    contentDescription = null,
                    tint = if (payload != null || attachment.isCachedLocally) colors.statusSuccess else colors.brandAccent
                )
                Spacer(Modifier.width(8.dp))
                Column(Modifier.weight(1f)) {
                    Text(attachment.fileName, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
                    val statusTag = if (payload != null || attachment.isCachedLocally) "AES-256-GCM 本地已缓存" else "远端待按需拉取"
                    Text("${attachment.mimeType} · ${attachment.sizeLabel} · $statusTag", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
                }
            }

            if (isFetching) {
                Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface).padding(16.dp), verticalAlignment = Alignment.CenterVertically) {
                    CircularProgressIndicator(modifier = Modifier.size(20.dp), strokeWidth = 2.dp, color = colors.brandAccent)
                    Spacer(Modifier.width(10.dp))
                    Text("正在安全拉取并解密本地沙箱副本…", style = OmniTheme.typography.bodyReading, color = colors.textBody)
                }
            } else if (payload == null) {
                Column(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Text(errorMsg ?: "该附件当前仅同步元数据，点击下方按钮可从服务器按需拉取并密封缓存至当前隔离空间。", style = OmniTheme.typography.bodyReading, color = if (errorMsg != null) colors.statusDanger else colors.textBody)
                    Box(
                        modifier = Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill))
                            .background(colors.brandAccent).clickable { scope.launch { triggerFetchAndDecrypt(notifyCached = true) } },
                        contentAlignment = Alignment.Center
                    ) {
                        Text("按需下载并加密缓存（上限 15 MB）", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk)
                    }
                }
            } else {
                val ready = payload!!
                val readableText = remember(ready.attachmentId) { AttachmentExportHelper.extractReadableText(ready) }
                Column(
                    modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(colors.bgSurface)
                        .border(1.dp, colors.borderDefault, RoundedCornerShape(14.dp)).padding(14.dp),
                    verticalArrangement = Arrangement.spacedBy(6.dp)
                ) {
                    if (bitmap != null) {
                        Image(
                            bitmap = bitmap!!.asImageBitmap(),
                            contentDescription = attachment.fileName,
                            contentScale = ContentScale.Fit,
                            modifier = Modifier.fillMaxWidth().heightIn(max = 220.dp).clip(RoundedCornerShape(10.dp))
                        )
                    } else if (!readableText.isNullOrBlank()) {
                        Text("端侧只读文本预览", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                        Box(Modifier.fillMaxWidth().heightIn(max = 180.dp).verticalScroll(rememberScrollState())) {
                            Text(readableText, style = OmniTheme.typography.captionSummary, color = colors.textInk)
                        }
                    } else {
                        Text("本地安全缓存摘要", style = OmniTheme.typography.subjectEmphasis, color = colors.textInk)
                        Text(attachment.safePreviewSummary.ifBlank { "二进制载荷已通过信封加密校验（${ready.bytes.size} 字节），可通过系统查看器安全打开或另存。" }, style = OmniTheme.typography.bodyReading, color = colors.textBody)
                    }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    val pill = RoundedCornerShape(OmniTheme.radius.pill)
                    Box(Modifier.weight(1f).height(44.dp).clip(pill).background(colors.bgSelected).border(1.dp, colors.borderSelected, pill)
                        .clickable { scope.launch { if (!AttachmentExportHelper.shareOrOpen(context, ready, true)) onNotify("未找到可用系统查看器") } },
                        contentAlignment = Alignment.Center) { Text("系统打开 / 分享", style = OmniTheme.typography.microTabular, color = colors.brandAccent) }
                    Box(Modifier.weight(1f).height(44.dp).clip(pill).background(colors.bgSurface).border(1.dp, colors.borderDefault, pill)
                        .clickable { saveDocLauncher.launch(ready.fileName) },
                        contentAlignment = Alignment.Center) { Text("另存到设备", style = OmniTheme.typography.microTabular, color = colors.textInk) }
                }
            }
            Box(Modifier.fillMaxWidth().height(44.dp).clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary).clickable(onClick = onDismiss),
                contentAlignment = Alignment.Center) { Text("关闭安全预览", style = OmniTheme.typography.subjectEmphasis, color = colors.brandPrimaryInk) }
            Spacer(Modifier.height(6.dp))
        }
    }
}

package app.omnimail.android.ui.compose

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.icon.ErrorOutline
import app.omnimail.core.designsystem.icon.Schedule
import app.omnimail.core.designsystem.icon.Undo
import app.omnimail.core.designsystem.icon.VerifiedUser
import app.omnimail.core.designsystem.theme.OmniTheme
import app.omnimail.core.designsystem.theme.omniClickableScale
import kotlinx.coroutines.launch

/**
 * 画板 05.05：待发送队列与发信异常诊断（iOS/跨端居中标题顶栏 + 本地可靠队列胶囊 + 独立圆角白卡任务流）。
 */
@Composable
fun OutboxQueueScreen(
    spaceId: String,
    bundle: OmniMailRepositoryBundle,
    onBack: () -> Unit,
    onNotify: (String) -> Unit
) {
    val colors = OmniTheme.colors
    val scope = rememberCoroutineScope()
    val jobs by bundle.composeOutbox.observeOutboxJobs(spaceId).collectAsState(initial = emptyList())
    val failedJobs = jobs.filter { it.state == OutboxJobState.FAILED_RETRYABLE }

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "待发送队列 (${jobs.size})",
            onBack = onBack,
            backLabel = "返回",
            centerTitle = true,
            pillBackStyle = false,
            actions = {
                if (failedJobs.isNotEmpty()) {
                    val pill = RoundedCornerShape(999.dp)
                    Row(
                        modifier = Modifier.clip(pill).background(colors.bgCard).border(1.dp, colors.borderDefault, pill)
                            .omniClickableScale(0.93f) {
                                scope.launch {
                                    failedJobs.forEach { runCatching { bundle.composeOutbox.retryFailedOutboxJob(it.id) } }
                                    onNotify("已批量触发 ${failedJobs.size} 项失败任务重试")
                                }
                            }
                            .padding(horizontal = 10.dp, vertical = 5.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        Icon(Icons.Rounded.Refresh, contentDescription = null, tint = colors.brandAccent, modifier = Modifier.size(13.dp))
                        Spacer(Modifier.width(3.dp))
                        Text("全重试", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                    }
                }
            }
        )
        Column(
            modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 14.dp, vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(999.dp)).background(colors.bgCard)
                    .border(1.dp, colors.borderDefault, RoundedCornerShape(999.dp)).padding(horizontal = 14.dp, vertical = 9.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                Icon(Icons.Rounded.VerifiedUser, contentDescription = null, tint = colors.statusSuccess, modifier = Modifier.size(16.dp))
                Spacer(Modifier.width(8.dp))
                Text("本地可靠队列：断网锁死不丢信，网络恢复自动断点投递", style = OmniTheme.typography.captionSummary, color = colors.textBody)
            }

            if (jobs.isEmpty()) {
                ElevatedSheetSurface(horizontalMargin = 0.dp) {
                    EmptyInboxZeroCard(title = "待发送队列已清空", subtitle = "所有发信任务均已安全投递至对应邮件服务器。", primaryActionLabel = null)
                }
            } else {
                jobs.forEach { job ->
                    OutboxJobCard(
                        job = job,
                        onCancelUndo = {
                            scope.launch {
                                runCatching { bundle.composeOutbox.cancelUndoableOutboxJob(job.id) }
                                    .onSuccess { if (it) onNotify("已撤回发信并退回草稿箱") }
                                    .onFailure { onNotify(it.message ?: "撤回未通过校验") }
                            }
                        },
                        onRetry = {
                            scope.launch {
                                runCatching { bundle.composeOutbox.retryFailedOutboxJob(job.id) }
                                    .onSuccess { retried ->
                                        when {
                                            retried == null -> onNotify("当前任务需先核对服务端状态")
                                            retried.state == OutboxJobState.FAILED_RETRYABLE -> onNotify("请先在设置中修复账户授权或检查专用代理")
                                            else -> onNotify("已重新加入待发送队列")
                                        }
                                    }
                                    .onFailure { onNotify(it.message ?: "重发未通过校验") }
                            }
                        }
                    )
                }
            }
            Spacer(Modifier.height(16.dp))
        }
    }
}

@Composable
private fun OutboxJobCard(job: OutboxJob, onCancelUndo: () -> Unit, onRetry: () -> Unit) {
    val colors = OmniTheme.colors
    val isFailed = job.state == OutboxJobState.FAILED_RETRYABLE
    val isUndoable = job.state == OutboxJobState.QUEUED_UNDOABLE
    val isScheduled = job.state == OutboxJobState.SCHEDULED
    val cardShape = RoundedCornerShape(18.dp)
    val borderColor = if (isFailed) colors.statusDanger.copy(alpha = 0.45f) else colors.borderDefault
    val (badgeBg, badgeFg, badgeIcon, badgeText) = when {
        isFailed -> QuadBadge(colors.statusDangerBg, colors.statusDanger, Icons.Rounded.ErrorOutline, "投递受阻 · 待处理")
        isScheduled -> QuadBadge(colors.bgSelected, colors.brandAccent, Icons.Rounded.Schedule, job.scheduledLabel.ifBlank { "定时待发" })
        isUndoable && job.undoRemainingSeconds > 0 -> QuadBadge(colors.statusWarningBg, colors.statusWarning, Icons.Rounded.Schedule, "${job.undoRemainingSeconds}s 内可撤回")
        job.state == OutboxJobState.SENDING || isUndoable -> QuadBadge(colors.bgSelected, colors.brandAccent, Icons.Rounded.Schedule, "正在加密投递")
        else -> QuadBadge(colors.statusSuccessBg, colors.statusSuccess, Icons.Rounded.CheckCircle, "已投递归档")
    }

    Column(
        modifier = Modifier.fillMaxWidth().shadow(3.dp, cardShape, ambientColor = Color.Black.copy(alpha = 0.05f))
            .clip(cardShape).background(colors.bgCard).border(1.dp, borderColor, cardShape).padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp)
    ) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Row(Modifier.clip(RoundedCornerShape(999.dp)).background(badgeBg).padding(horizontal = 9.dp, vertical = 3.5.dp), verticalAlignment = Alignment.CenterVertically) {
                Icon(badgeIcon, contentDescription = null, tint = badgeFg, modifier = Modifier.size(13.dp))
                Spacer(Modifier.width(4.dp))
                Text(badgeText, style = OmniTheme.typography.microTabular, color = badgeFg)
            }
            Text(job.createdTimeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
        }
        Text(job.subject.ifBlank { "(无主题邮件)" }, style = OmniTheme.typography.sectionTitle, color = colors.textInk)
        Text("至：${job.recipientSummary}", style = OmniTheme.typography.captionSummary, color = colors.textSecondary)
        if (job.diagnosticMessage.isNotBlank()) {
            Text(job.diagnosticMessage, style = OmniTheme.typography.captionSummary, color = if (isFailed) colors.statusDanger else colors.textSecondary)
        }
        if ((isUndoable && job.undoRemainingSeconds > 0) || isScheduled || isFailed) {
            HorizontalDivider(color = colors.borderDefault)
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End, verticalAlignment = Alignment.CenterVertically) {
                if ((isUndoable && job.undoRemainingSeconds > 0) || isScheduled) {
                    Row(Modifier.clip(RoundedCornerShape(10.dp)).background(colors.bgSelected).clickable(onClick = onCancelUndo).padding(horizontal = 12.dp, vertical = 6.5.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.AutoMirrored.Rounded.Undo, null, tint = colors.brandAccent, modifier = Modifier.size(14.dp))
                        Spacer(Modifier.width(4.dp))
                        Text(if (isUndoable) "撤回退草稿" else "取消定时", style = OmniTheme.typography.microTabular, color = colors.brandAccent)
                    }
                }
                if (isFailed) {
                    Row(Modifier.clip(RoundedCornerShape(10.dp)).background(colors.statusDanger).clickable(onClick = onRetry).padding(horizontal = 13.dp, vertical = 6.5.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.Refresh, null, tint = Color.White, modifier = Modifier.size(14.dp))
                        Spacer(Modifier.width(4.dp))
                        Text("立即重试", style = OmniTheme.typography.microTabular, color = Color.White)
                    }
                }
            }
        }
    }
}

private data class QuadBadge<A, B, C, D>(val a: A, val b: B, val c: C, val d: D)

@Composable
internal fun MissingAttachmentGuardDialog(onAddAttachment: () -> Unit, onSendAnyway: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("漏添附件防呆守卫提醒") },
        text = { Text("检测到邮件正文提及了「附件」，但当前尚未挂载任何本地文件。是否先补充附件再发送？") },
        confirmButton = { TextButton(onClick = onAddAttachment) { Text("选择本地附件") } },
        dismissButton = { TextButton(onClick = onSendAnyway) { Text("仍直接发送") } }
    )
}

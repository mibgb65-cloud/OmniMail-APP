package app.omnimail.android.ui.compose

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import app.omnimail.core.designsystem.icon.Undo
import androidx.compose.material.icons.rounded.CheckCircle
import app.omnimail.core.designsystem.icon.ErrorOutline
import androidx.compose.material.icons.rounded.Refresh
import app.omnimail.core.designsystem.icon.Schedule
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.omnimail.core.contract.model.OutboxJob
import app.omnimail.core.contract.model.OutboxJobState
import app.omnimail.core.contract.repository.OmniMailRepositoryBundle
import app.omnimail.core.designsystem.component.ElevatedSheetSurface
import app.omnimail.core.designsystem.component.EmptyInboxZeroCard
import app.omnimail.core.designsystem.component.SecondaryTopBar
import app.omnimail.core.designsystem.theme.OmniTheme
import kotlinx.coroutines.launch

/**
 * 画板 05.05：待发送队列（Outbox：10 秒可撤回队列、定时任务、SMTP 异常诊断修复重发）。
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

    Column(Modifier.fillMaxSize().background(colors.bgCanvas).statusBarsPadding()) {
        SecondaryTopBar(
            title = "待发送队列（Outbox）",
            subtitle = "本地持久化缓冲 · 支持撤回与断网重发",
            onBack = onBack
        )
        Column(
            modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(bottom = 24.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            if (jobs.isEmpty()) {
                ElevatedSheetSurface {
                    EmptyInboxZeroCard(
                        title = "待发送队列已清空",
                        subtitle = "所有发信任务均已安全投递至对应邮件服务器。",
                        primaryActionLabel = null
                    )
                }
            } else {
                ElevatedSheetSurface {
                    Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        jobs.forEach { job ->
                            OutboxJobCard(
                                job = job,
                                onCancelUndo = {
                                    scope.launch {
                                        runCatching { bundle.composeOutbox.cancelUndoableOutboxJob(job.id) }
                                            .onSuccess { if (it) onNotify("已撤回发信并退回草稿") }
                                            .onFailure { onNotify(it.message ?: "撤回未通过校验") }
                                    }
                                },
                                onRetry = {
                                    scope.launch {
                                        runCatching { bundle.composeOutbox.retryFailedOutboxJob(job.id) }
                                            .onSuccess { retried ->
                                                when {
                                                    retried == null -> onNotify("当前任务需先核对服务端状态，暂不可直接重投")
                                                    retried.state == OutboxJobState.FAILED_RETRYABLE -> onNotify("请先在顶部横幅或设置中更新账户授权码后再重发")
                                                    else -> onNotify("已重新加入待发送队列")
                                                }
                                            }
                                            .onFailure { onNotify(it.message ?: "重发未通过校验") }
                                    }
                                }
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun OutboxJobCard(
    job: OutboxJob,
    onCancelUndo: () -> Unit,
    onRetry: () -> Unit
) {
    val colors = OmniTheme.colors
    val isFailed = job.state == OutboxJobState.FAILED_RETRYABLE
    val isUndoable = job.state == OutboxJobState.QUEUED_UNDOABLE
    val isScheduled = job.state == OutboxJobState.SCHEDULED
    val bg = when {
        isFailed -> colors.statusDangerBg
        isUndoable -> colors.bgSelected
        else -> colors.bgSurface
    }

    Column(
        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(bg)
            .border(1.dp, if (isFailed) colors.statusDanger.copy(alpha = 0.4f) else colors.borderDefault, RoundedCornerShape(14.dp))
            .padding(12.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp)
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            val icon = when {
                isFailed -> Icons.Rounded.ErrorOutline
                isScheduled -> Icons.Rounded.Schedule
                else -> Icons.Rounded.CheckCircle
            }
            val tint = when {
                isFailed -> colors.statusDanger
                isUndoable || isScheduled -> colors.brandAccent
                else -> colors.statusSuccess
            }
            Icon(icon, contentDescription = null, tint = tint, modifier = Modifier.size(18.dp))
            Spacer(Modifier.width(8.dp))
            Text(job.subject, style = OmniTheme.typography.subjectEmphasis, color = colors.textInk, modifier = Modifier.weight(1f))
            Text(job.createdTimeLabel, style = OmniTheme.typography.microTabular, color = colors.textMuted)
        }
        Text("收件人：${job.recipientSummary}", style = OmniTheme.typography.captionSummary, color = colors.textBody)
        if (job.scheduledLabel.isNotBlank()) {
            Text(job.scheduledLabel, style = OmniTheme.typography.microTabular, color = colors.brandAccent)
        }
        val sendingNow = job.state == OutboxJobState.SENDING || (isUndoable && job.undoRemainingSeconds <= 0)
        val statusHint = when {
            sendingNow -> "正在通过加密通道投递至发件服务器..."
            job.state == OutboxJobState.SENT && job.diagnosticMessage.isBlank() -> "已安全投递至邮件服务器 · 已归档至已发送"
            else -> job.diagnosticMessage
        }
        if (statusHint.isNotBlank()) {
            Text(statusHint, style = OmniTheme.typography.captionSummary, color = if (isFailed) colors.statusDanger else if (sendingNow) colors.brandAccent else colors.statusSuccess)
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if ((isUndoable && job.undoRemainingSeconds > 0) || isScheduled) {
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.brandPrimary)
                        .clickable(onClick = onCancelUndo).padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.AutoMirrored.Rounded.Undo, contentDescription = null, tint = colors.brandPrimaryInk, modifier = Modifier.size(14.dp))
                    Spacer(Modifier.width(4.dp))
                    Text(if (isUndoable) "撤回发送 (${job.undoRemainingSeconds}s)" else "取消排程", style = OmniTheme.typography.microTabular, color = colors.brandPrimaryInk)
                }
            }
            if (isFailed) {
                Row(
                    modifier = Modifier.clip(RoundedCornerShape(OmniTheme.radius.pill)).background(colors.statusDanger)
                        .clickable(onClick = onRetry).padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Icon(Icons.Rounded.Refresh, contentDescription = null, tint = colors.bgCard, modifier = Modifier.size(14.dp))
                    Spacer(Modifier.width(4.dp))
                    Text("重新发送", style = OmniTheme.typography.microTabular, color = colors.bgCard)
                }
            }
        }
    }
}

/**
 * 画板 05.04：漏添附件防呆确认弹层。
 */
@Composable
internal fun MissingAttachmentGuardDialog(
    onAddAttachment: () -> Unit,
    onSendAnyway: () -> Unit,
    onDismiss: () -> Unit
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text("漏添附件防呆守卫提醒") },
        text = { Text("检测到邮件正文提及了「附件」，但当前尚未挂载任何本地文件。是否先补充附件再发送？") },
        confirmButton = { TextButton(onClick = onAddAttachment) { Text("选择本地附件") } },
        dismissButton = { TextButton(onClick = onSendAnyway) { Text("仍直接发送") } }
    )
}
